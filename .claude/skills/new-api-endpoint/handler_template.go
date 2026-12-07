// Reference template used by the /new-api-endpoint skill.
// Claude reads this file only when the skill runs, so it costs no context
// otherwise. It is not compiled: Go ignores folders that start with ".".

package api

// getTask handles GET /api/tasks/{id}.
func (h *taskHandler) getTask(w http.ResponseWriter, r *http.Request) {
	// 1. Parse and validate path parameters and the body.
	id, ok := parseID(w, r)
	if !ok {
		return // parseID already wrote a 400 response
	}

	// 2. Call the store with the request context.
	t, err := h.store.Get(r.Context(), id)

	// 3. Map domain errors to status codes; log everything else as a 500.
	if errors.Is(err, task.ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		serverError(w, r, h.logger, err)
		return
	}

	// 4. Respond with JSON and the right status code.
	writeJSON(w, http.StatusOK, t)
}

// Register the route in NewRouter (router.go):
//
//	mux.HandleFunc("GET /api/tasks/{id}", tasks.getTask)
