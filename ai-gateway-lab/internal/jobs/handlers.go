package jobs

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type errorResponse struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
}

type versionResponse struct {
	Version string `json:"version"`
}

func healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func readyz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func version(version string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, versionResponse{Version: version})
	}
}

func submitJob(w http.ResponseWriter, r *http.Request) {
	writeError(r.Context(), w, http.StatusNotImplemented, "not_implemented", "job submission is not implemented yet")
}

func getJob(w http.ResponseWriter, r *http.Request) {
	jobID := chi.URLParam(r, "jobID")
	message := "job status lookup is not implemented yet"
	if jobID != "" {
		message = fmt.Sprintf("job status lookup is not implemented yet for job_id %s", jobID)
	}

	writeError(r.Context(), w, http.StatusNotImplemented, "not_implemented", message)
}
