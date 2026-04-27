package jobs

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMemoryStoreCreateGetUpdate(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()
	now := time.Date(2026, 4, 16, 10, 0, 0, 0, time.UTC)

	job := NewJob("job-1", "embedding", nil, now)
	if err := store.Create(ctx, job); err != nil {
		t.Fatalf("create job: %v", err)
	}

	stored, err := store.Get(ctx, "job-1")
	if err != nil {
		t.Fatalf("get job: %v", err)
	}

	stored.MarkRunning(now.Add(time.Second))
	if err := store.Update(ctx, stored); err != nil {
		t.Fatalf("update job: %v", err)
	}

	updated, err := store.Get(ctx, "job-1")
	if err != nil {
		t.Fatalf("get updated job: %v", err)
	}

	if updated.Status != JobStatusRunning {
		t.Fatalf("expected running, got %q", updated.Status)
	}
}

func TestMemoryStoreRejectsDuplicateJobs(t *testing.T) {
	store := NewMemoryStore()
	ctx := context.Background()
	job := NewJob("job-1", "embedding", nil, time.Now())

	if err := store.Create(ctx, job); err != nil {
		t.Fatalf("create job: %v", err)
	}

	if err := store.Create(ctx, job); !errors.Is(err, ErrJobAlreadyExists) {
		t.Fatalf("expected ErrJobAlreadyExists, got %v", err)
	}
}

func TestMemoryStoreReturnsNotFound(t *testing.T) {
	store := NewMemoryStore()

	if _, err := store.Get(context.Background(), "missing"); !errors.Is(err, ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound, got %v", err)
	}
}

func TestMemoryStoreRespectsCanceledContext(t *testing.T) {
	store := NewMemoryStore()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	job := NewJob("job-1", "embedding", nil, time.Now())
	if err := store.Create(ctx, job); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
