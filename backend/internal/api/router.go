// Package api implements the HTTP API. Handlers validate input and call a
// task.Store; they never talk to the database directly.
package api

import (
	"log/slog"
	"net/http"
	"time"

	"example.com/acme-tasks/internal/task"
)

// NewRouter returns the HTTP handler for the whole API.
func NewRouter(store task.Store, logger *slog.Logger) http.Handler {
	tasks := &taskHandler{store: store, logger: logger}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", health)
	mux.HandleFunc("GET /api/tasks", tasks.list)
	mux.HandleFunc("POST /api/tasks", tasks.create)
	mux.HandleFunc("PATCH /api/tasks/{id}", tasks.update)
	mux.HandleFunc("DELETE /api/tasks/{id}", tasks.delete)

	return logRequests(logger, mux)
}

func health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// logRequests logs one line per request with its status and duration.
func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start),
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}
