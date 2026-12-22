package scheduler

import (
	"context"
	"time"
)

// ITask defines the scheduling metadata and callbacks for a unit of work.
type ITask interface {
	GetID() string
	GetPriority() int
	GetScheduledAt() time.Time
	GetInterval() time.Duration
	Execute(ctx context.Context) error
	OnFailure(err error)
	OnSuccess()
}

// TaskQueue stores tasks in execution order.
type TaskQueue interface {
	Push(task ITask)
	Pop() ITask
	Peak() ITask
	Len() int
}

// WorkerStats describes the current assignment of one worker.
type WorkerStats struct {
	ID            int
	Status        string
	CurrentTaskID string
}

// Stats reports activity across the queue and worker pool.
type Stats struct {
	QueueSize      int
	WorkerCount    int
	Workers        []WorkerStats
	TasksCompleted int64
	TasksFailed    int64
}

// WorkerPool executes submitted tasks and reports their outcomes.
type WorkerPool interface {
	Start(ctx context.Context)
	Stop()
	Submit(task ITask)
	SetOnComplete(onComplete func(ITask))
	GetStats() []WorkerStats
	GetCounters() (completed, failed int64)
}

// Dispatcher forwards ready tasks from the queue to workers.
type Dispatcher interface {
	Start()
	Stop()
}
