package jobs

import (
	"encoding/json"
	"net/http"
)

type requestContext interface {
	Value(key any) any
}

func writeError(ctx requestContext, w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorResponse{
		Error: errorBody{
			Code:      code,
			Message:   message,
			RequestID: RequestIDFromContext(ctx),
		},
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
