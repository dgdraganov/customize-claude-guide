package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"example.com/acme-tasks/internal/task"
)

type taskHandler struct {
	store  task.Store
	logger *slog.Logger
}

type createTaskRequest struct {
	Title string `json:"title"`
}

// list handles GET /api/tasks.
func (h *taskHandler) list(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.store.List(r.Context())
	if err != nil {
		serverError(w, r, h.logger, err)
		return
	}
	if tasks == nil {
		tasks = []task.Task{} // encode as [] rather than null
	}
	writeJSON(w, http.StatusOK, tasks)
}

// create handles POST /api/tasks.
func (h *taskHandler) create(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	title, err := task.NormalizeTitle(req.Title)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	t, err := h.store.Create(r.Context(), title)
	if err != nil {
		serverError(w, r, h.logger, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

// update handles PATCH /api/tasks/{id}.
func (h *taskHandler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var patch task.Patch
	if !decodeJSON(w, r, &patch) {
		return
	}
	if patch.Title == nil && patch.Done == nil {
		writeError(w, http.StatusBadRequest, "nothing to update: send title and/or done")
		return
	}
	if patch.Title != nil {
		title, err := task.NormalizeTitle(*patch.Title)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		patch.Title = &title
	}

	t, err := h.store.Update(r.Context(), id, patch)
	if errors.Is(err, task.ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		serverError(w, r, h.logger, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// delete handles DELETE /api/tasks/{id}.
func (h *taskHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	err := h.store.Delete(r.Context(), id)
	if errors.Is(err, task.ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		serverError(w, r, h.logger, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "invalid task id")
		return 0, false
	}
	return id, true
}
