package http

import (
	"net/http"
)

func (h *Handler) healthcheckHandler(w http.ResponseWriter, r *http.Request) {
	env := envelope{
		"status": "available",
		"system_info": map[string]string{
			"environment": h.config.Env,
			"version":     h.config.Version,
		},
	}

	h.log.Info("Request received", "method", r.Method, "path", r.URL.Path)

	err := h.writeJSON(w, http.StatusOK, env, nil)
	if err != nil {
		h.serverErrorResponse(w, r, err)
	}
}
