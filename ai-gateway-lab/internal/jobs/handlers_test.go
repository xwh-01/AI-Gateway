package jobs

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthz(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	healthz(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestVersion(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/version", nil)
	rec := httptest.NewRecorder()

	version("v0.1.0")(rec, req)

	var body versionResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}

	if body.Version != "v0.1.0" {
		t.Fatalf("expected version v0.1.0, got %q", body.Version)
	}
}

func TestSubmitJobReturnsNotImplementedWithRequestID(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/v1/jobs", nil)
	req = req.WithContext(context.WithValue(req.Context(), requestIDContextKey, "job-req-1"))
	rec := httptest.NewRecorder()

	submitJob(rec, req)

	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", rec.Code)
	}

	var body errorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}

	if body.Error.Code != "not_implemented" {
		t.Fatalf("expected not_implemented, got %q", body.Error.Code)
	}

	if body.Error.RequestID != "job-req-1" {
		t.Fatalf("expected request_id job-req-1, got %q", body.Error.RequestID)
	}
}

func TestGetJobReturnsNotImplemented(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v1/jobs/job-123", nil)
	req = req.WithContext(context.WithValue(req.Context(), requestIDContextKey, "job-req-2"))
	rec := httptest.NewRecorder()

	router := NewRouter(discardLogger(), 50*time.Millisecond, "dev")
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", rec.Code)
	}
}
