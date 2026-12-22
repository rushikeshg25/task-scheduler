package scheduler

import (
	"context"
	"time"
)

// TaskStatus describes the execution state of a task.
type TaskStatus string

// Task states distinguish initial execution, completion and retries.
const (
	StatusPending   TaskStatus = "pending"
	StatusRunning   TaskStatus = "running"
	StatusCompleted TaskStatus = "completed"
	StatusFailed    TaskStatus = "failed"
	StatusRetrying  TaskStatus = "retrying"
)

// TaskFunc performs one attempt and can observe cancellation.
type TaskFunc func(ctx context.Context) error

// BaseTask implements ITask with optional retries and periodic scheduling.
type BaseTask struct {
	ID          string
	Priority    int
	Fn          TaskFunc
	Status      TaskStatus
	ScheduledAt time.Time
	Interval    time.Duration
	RetryLimit  int
	RetryCount  int
	LastError   error
}

// NewBaseTask creates an immediately eligible task with three retries.
func NewBaseTask(id string, priority int, fn TaskFunc) *BaseTask {
	return &BaseTask{
		ID:          id,
		Priority:    priority,
		Fn:          fn,
		Status:      StatusPending,
		ScheduledAt: time.Now(),
		RetryLimit:  3,
	}
}

// GetID returns the unique scheduling key.
func (t *BaseTask) GetID() string { return t.ID }

// GetPriority breaks ties between tasks with equal due times.
func (t *BaseTask) GetPriority() int { return t.Priority }

// GetScheduledAt reports the earliest allowed execution time.
func (t *BaseTask) GetScheduledAt() time.Time { return t.ScheduledAt }

// GetInterval returns the delay between successful periodic runs.
func (t *BaseTask) GetInterval() time.Duration { return t.Interval }

// Execute starts an attempt and records any error.
func (t *BaseTask) Execute(ctx context.Context) error {
	t.Status = StatusRunning
	err := t.Fn(ctx)
	if err != nil {
		t.LastError = err
		return err
	}
	return nil
}

// OnSuccess marks the attempt complete.
func (t *BaseTask) OnSuccess() {
	t.Status = StatusCompleted
}

// OnFailure stores the error for retry handling.
func (t *BaseTask) OnFailure(err error) {
	t.Status = StatusFailed
	t.LastError = err
}

// WithDelay schedules the first attempt relative to the current time.
func (t *BaseTask) WithDelay(delay time.Duration) *BaseTask {
	t.ScheduledAt = time.Now().Add(delay)
	return t
}

// WithPeriodic sets the interval after each successful run.
func (t *BaseTask) WithPeriodic(interval time.Duration) *BaseTask {
	t.Interval = interval
	return t
}

// WithRetry sets the maximum number of additional attempts.
func (t *BaseTask) WithRetry(limit int) *BaseTask {
	t.RetryLimit = limit
	return t
}
