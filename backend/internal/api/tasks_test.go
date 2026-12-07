package api

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/acme-tasks/internal/task"
)

func newTestRouter(t *testing.T) (http.Handler, *task.MemoryStore) {
	t.Helper()
	store := task.NewMemoryStore()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewRouter(store, logger), store
}

func send(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.NewDecoder(rec.Body).Decode(&v); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	return v
}

func TestListTasks(t *testing.T) {
	t.Run("returns an empty array when there are no tasks", func(t *testing.T) {
		h, _ := newTestRouter(t)

		rec := send(t, h, http.MethodGet, "/api/tasks", "")

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
			t.Errorf("body = %s, want []", got)
		}
	})

	t.Run("returns tasks in creation order", func(t *testing.T) {
		h, store := newTestRouter(t)
		_, _ = store.Create(t.Context(), "first")
		_, _ = store.Create(t.Context(), "second")

		rec := send(t, h, http.MethodGet, "/api/tasks", "")

		got := decode[[]task.Task](t, rec)
		if len(got) != 2 || got[0].Title != "first" || got[1].Title != "second" {
			t.Errorf("tasks = %+v, want [first second]", got)
		}
	})
}

func TestCreateTask(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantTitle  string
	}{
		{name: "creates a task", body: `{"title":"Buy milk"}`, wantStatus: http.StatusCreated, wantTitle: "Buy milk"},
		{name: "trims the title", body: `{"title":"  Buy milk  "}`, wantStatus: http.StatusCreated, wantTitle: "Buy milk"},
		{name: "rejects a blank title", body: `{"title":"   "}`, wantStatus: http.StatusBadRequest},
		{name: "rejects unknown fields", body: `{"title":"x","priority":1}`, wantStatus: http.StatusBadRequest},
		{name: "rejects invalid JSON", body: `{`, wantStatus: http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, _ := newTestRouter(t)

			rec := send(t, h, http.MethodPost, "/api/tasks", tt.body)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tt.wantStatus, rec.Body)
			}
			if tt.wantStatus != http.StatusCreated {
				return
			}
			got := decode[task.Task](t, rec)
			if got.Title != tt.wantTitle || got.Done || got.ID == 0 {
				t.Errorf("task = %+v, want title %q, not done, with an id", got, tt.wantTitle)
			}
		})
	}
}

func TestUpdateTask(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       string
		wantStatus int
	}{
		{name: "marks a task done", path: "/api/tasks/1", body: `{"done":true}`, wantStatus: http.StatusOK},
		{name: "renames a task", path: "/api/tasks/1", body: `{"title":"Buy oat milk"}`, wantStatus: http.StatusOK},
		{name: "rejects an empty patch", path: "/api/tasks/1", body: `{}`, wantStatus: http.StatusBadRequest},
		{name: "rejects a blank title", path: "/api/tasks/1", body: `{"title":""}`, wantStatus: http.StatusBadRequest},
		{name: "rejects a non-numeric id", path: "/api/tasks/abc", body: `{"done":true}`, wantStatus: http.StatusBadRequest},
		{name: "returns 404 for a missing task", path: "/api/tasks/99", body: `{"done":true}`, wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, store := newTestRouter(t)
			_, _ = store.Create(t.Context(), "Buy milk")

			rec := send(t, h, http.MethodPatch, tt.path, tt.body)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d (body: %s)", rec.Code, tt.wantStatus, rec.Body)
			}
		})
	}
}

func TestDeleteTask(t *testing.T) {
	h, store := newTestRouter(t)
	_, _ = store.Create(t.Context(), "Buy milk")

	first := send(t, h, http.MethodDelete, "/api/tasks/1", "")
	second := send(t, h, http.MethodDelete, "/api/tasks/1", "")

	if first.Code != http.StatusNoContent {
		t.Errorf("first delete status = %d, want %d", first.Code, http.StatusNoContent)
	}
	if second.Code != http.StatusNotFound {
		t.Errorf("second delete status = %d, want %d", second.Code, http.StatusNotFound)
	}
}
