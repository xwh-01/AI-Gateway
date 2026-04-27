package jobs

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRequestIDSetsHeaderAndContext(t *testing.T) {
	var got string
	handler := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = RequestIDFromContext(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if got == "" {
		t.Fatal("expected request id in context")
	}

	if rec.Header().Get(requestIDHeader) == "" {
		t.Fatal("expected request id header")
	}
}

func TestStructuredLoggingIncludesRequestID(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))

	handler := StructuredLogging(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req = req.WithContext(context.WithValue(req.Context(), requestIDContextKey, "job-log-1"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !strings.Contains(logs.String(), `"request_id":"job-log-1"`) {
		t.Fatalf("expected request_id in logs, got %s", logs.String())
	}
}

func TestRecoveryReturnsConsistentError(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))

	handler := Recovery(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	req = req.WithContext(context.WithValue(req.Context(), requestIDContextKey, "job-panic-1"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}

	var body errorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}

	if body.Error.RequestID != "job-panic-1" {
		t.Fatalf("expected request id in error, got %q", body.Error.RequestID)
	}
}

func TestTimeoutPassesDeadlineToDownstream(t *testing.T) {
	handler := Timeout(50 * time.Millisecond)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		deadline, ok := r.Context().Deadline()
		if !ok {
			t.Fatal("expected deadline in context")
		}

		if time.Until(deadline) <= 0 {
			t.Fatal("expected future deadline")
		}

		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}
}

func TestTimeoutReturnsTimeoutResponseWhenHandlerRespectsContext(t *testing.T) {
	handler := Timeout(10 * time.Millisecond)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))

	req := httptest.NewRequest(http.MethodGet, "/slow", nil)
	req = req.WithContext(context.WithValue(req.Context(), requestIDContextKey, "job-timeout-1"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rec.Code)
	}

	var body errorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}

	if body.Error.Code != "timeout" {
		t.Fatalf("expected timeout code, got %q", body.Error.Code)
	}

	if body.Error.RequestID != "job-timeout-1" {
		t.Fatalf("expected request id job-timeout-1, got %q", body.Error.RequestID)
	}
}

func TestTimeoutDoesNotOverrideResponseThatAlreadyStarted(t *testing.T) {
	handler := Timeout(10 * time.Millisecond)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		<-r.Context().Done()
	}))

	req := httptest.NewRequest(http.MethodGet, "/accepted", nil)
	req = req.WithContext(context.WithValue(req.Context(), requestIDContextKey, "job-timeout-2"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d", rec.Code)
	}

	if strings.Contains(rec.Body.String(), `"code":"timeout"`) {
		t.Fatalf("did not expect timeout body, got %s", rec.Body.String())
	}
}

func TestTimeoutDoesNotWriteTimeoutResponseOnContextCanceled(t *testing.T) {
	parentCtx, cancel := context.WithCancel(context.Background())
	cancel()

	handler := Timeout(50 * time.Millisecond)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))

	req := httptest.NewRequest(http.MethodGet, "/canceled", nil).WithContext(context.WithValue(parentCtx, requestIDContextKey, "job-cancel-1"))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if strings.Contains(rec.Body.String(), `"code":"timeout"`) {
		t.Fatalf("did not expect timeout response on canceled context, got %s", rec.Body.String())
	}

	if got := rec.Header().Get("Content-Type"); got != "" {
		t.Fatalf("expected no content type when nothing is written, got %q", got)
	}
}

func discardLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(io.Discard, nil))
}
