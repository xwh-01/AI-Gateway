package jobs

import "time"

type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusRunning   JobStatus = "running"
	JobStatusSucceeded JobStatus = "succeeded"
	JobStatusFailed    JobStatus = "failed"
)

type Job struct {
	ID          string
	Type        string
	Status      JobStatus
	Payload     map[string]any
	Attempts    int
	MaxAttempts int
	Result      *JobResult
	Error       *JobError
	CreatedAt   time.Time
	UpdatedAt   time.Time
	StartedAt   *time.Time
	CompletedAt *time.Time
}

type JobResult struct {
	Data map[string]any
}

type JobError struct {
	Code    string
	Message string
}

func NewJob(id, jobType string, payload map[string]any, now time.Time) Job {
	return Job{
		ID:          id,
		Type:        jobType,
		Status:      JobStatusPending,
		Payload:     payload,
		MaxAttempts: 1,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func (s JobStatus) Valid() bool {
	switch s {
	case JobStatusPending, JobStatusRunning, JobStatusSucceeded, JobStatusFailed:
		return true
	default:
		return false
	}
}

func (j *Job) MarkRunning(now time.Time) {
	j.Status = JobStatusRunning
	j.Attempts++
	j.UpdatedAt = now
	j.StartedAt = &now
	j.CompletedAt = nil
	j.Result = nil
	j.Error = nil
}

func (j *Job) MarkSucceeded(result JobResult, now time.Time) {
	j.Status = JobStatusSucceeded
	j.Result = &result
	j.Error = nil
	j.UpdatedAt = now
	j.CompletedAt = &now
}

func (j *Job) MarkFailed(jobErr JobError, now time.Time) {
	j.Status = JobStatusFailed
	j.Error = &jobErr
	j.Result = nil
	j.UpdatedAt = now
	j.CompletedAt = &now
}
