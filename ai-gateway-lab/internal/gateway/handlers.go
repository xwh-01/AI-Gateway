package gateway

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
)

const maxRequestBodyBytes = 1 << 20

type chatCompletionRequest struct {
	Model    string             `json:"model"`
	Messages []chatMessageInput `json:"messages"`
}

type chatMessageInput struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionResponse struct {
	ID      string                 `json:"id"`
	Object  string                 `json:"object"`
	Created int64                  `json:"created"`
	Model   string                 `json:"model"`
	Choices []chatCompletionChoice `json:"choices"`
}

type chatCompletionChoice struct {
	Index        int               `json:"index"`
	Message      chatMessageOutput `json:"message"`
	FinishReason string            `json:"finish_reason"`
}

type chatMessageOutput struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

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

func chatCompletions(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)

	var req chatCompletionRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		writeError(r.Context(), w, http.StatusBadRequest, "invalid_request", decodeRequestError(err))
		return
	}

	var trailing json.RawMessage
	if err := decoder.Decode(&trailing); err != nil && !errors.Is(err, io.EOF) {
		writeError(r.Context(), w, http.StatusBadRequest, "invalid_request", "request body must contain a single JSON object")
		return
	}

	model := req.Model
	if model == "" {
		model = "mock-gateway-model"
	}

	response := chatCompletionResponse{
		ID:      "chatcmpl-mock-123",
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   model,
		Choices: []chatCompletionChoice{
			{
				Index: 0,
				Message: chatMessageOutput{
					Role:    "assistant",
					Content: "This is a mock response from the AI Gateway skeleton.",
				},
				FinishReason: "stop",
			},
		},
	}

	writeJSON(w, http.StatusOK, response)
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

type requestContext interface {
	Value(key any) any
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func decodeRequestError(err error) string {
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		return "request body too large"
	}

	return "invalid JSON request body"
}
