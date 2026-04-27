package jobs

import (
	"testing"
	"time"
)

func TestJobStatusValid(t *testing.T) {
	validStatuses := []JobStatus{
		JobStatusPending,
		JobStatusRunning,
		JobStatusSucceeded,
		JobStatusFailed,
	}

	for _, status := range validStatuses {
		if !status.Valid() {
			t.Fatalf("expected %q to be valid", status)
		}
	}

	if JobStatus("unknown").Valid() {
		t.Fatal("expected unknown status to be invalid")
	}
}

func TestNewJobInitializesPendingLifecycle(t *testing.T) {
	now := time.Date(2026, 4, 16, 10, 0, 0, 0, time.UTC)

	job := NewJob("job-1", "embedding", map[string]any{"text": "hello"}, now)

	if job.Status != JobStatusPending {
		t.Fatalf("expected pending, got %q", job.Status)
	}

	if job.Attempts != 0 {
		t.Fatalf("expected zero attempts, got %d", job.Attempts)
	}

	if job.MaxAttempts != 1 {
		t.Fatalf("expected default max attempts 1, got %d", job.MaxAttempts)
	}

	if !job.CreatedAt.Equal(now) || !job.UpdatedAt.Equal(now) {
		t.Fatal("expected timestamps to be initialized")
	}
}

func TestJobLifecycleTransitions(t *testing.T) {
	createdAt := time.Date(2026, 4, 16, 10, 0, 0, 0, time.UTC)
	startedAt := createdAt.Add(time.Minute)
	completedAt := startedAt.Add(time.Minute)

	job := NewJob("job-1", "eval", nil, createdAt)
	job.MarkRunning(startedAt)

	if job.Status != JobStatusRunning {
		t.Fatalf("expected running, got %q", job.Status)
	}

	if job.Attempts != 1 {
		t.Fatalf("expected one attempt, got %d", job.Attempts)
	}

	if job.StartedAt == nil || !job.StartedAt.Equal(startedAt) {
		t.Fatal("expected started timestamp")
	}

	job.MarkSucceeded(JobResult{Data: map[string]any{"score": 0.9}}, completedAt)

	if job.Status != JobStatusSucceeded {
		t.Fatalf("expected succeeded, got %q", job.Status)
	}

	if job.Result == nil {
		t.Fatal("expected result")
	}

	if job.Error != nil {
		t.Fatal("did not expect error on succeeded job")
	}

	if job.CompletedAt == nil || !job.CompletedAt.Equal(completedAt) {
		t.Fatal("expected completed timestamp")
	}
}

func TestJobFailureClearsResult(t *testing.T) {
	now := time.Date(2026, 4, 16, 10, 0, 0, 0, time.UTC)
	failedAt := now.Add(time.Minute)

	job := NewJob("job-1", "embedding", nil, now)
	job.Result = &JobResult{Data: map[string]any{"value": "stale"}}
	job.MarkFailed(JobError{Code: "worker_error", Message: "worker failed"}, failedAt)

	if job.Status != JobStatusFailed {
		t.Fatalf("expected failed, got %q", job.Status)
	}

	if job.Result != nil {
		t.Fatal("did not expect result on failed job")
	}

	if job.Error == nil || job.Error.Code != "worker_error" {
		t.Fatalf("expected worker_error, got %+v", job.Error)
	}
}
