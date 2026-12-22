package scheduler

import (
	"context"
	"log"
	"reflect"
	"sync"
)

// Scheduler owns a task queue, dispatcher and worker pool.
type Scheduler struct {
	done             chan struct{}
	mu               sync.Mutex
	started, stopped bool
	ids              map[string]bool
	queue            TaskQueue
	pool             WorkerPool
	dispatcher       Dispatcher
	ctx              context.Context
	cancel           context.CancelFunc
}

// NewScheduler creates a new scheduler with at least one worker.
func NewScheduler(workerCount int) *Scheduler {
	if workerCount < 1 {
		workerCount = 1
	}
	ctx, cancel := context.WithCancel(context.Background())
	q := NewPriorityQueue()
	p := NewWorkerPool(workerCount)

	p.SetOnComplete(func(t ITask) {
		HandleTaskLifecycle(q, t)
	})

	d := NewDispatcher(q, p)

	return &Scheduler{
		queue:      q,
		ids:        make(map[string]bool),
		done:       make(chan struct{}),
		pool:       p,
		dispatcher: d,
		ctx:        ctx,
		cancel:     cancel,
	}
}

// Start begins processing queued tasks once.
func (s *Scheduler) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.started || s.stopped {
		return
	}
	s.started = true
	s.pool.Start(s.ctx)
	s.dispatcher.Start()
	log.Println("Scheduler started (Modular)")
}

// Stop cancels running work and waits for workers to exit.
func (s *Scheduler) Stop() {
	s.mu.Lock()
	if s.stopped {
		done := s.done
		s.mu.Unlock()
		<-done
		return
	}
	s.stopped = true
	s.cancel()
	s.mu.Unlock()
	s.dispatcher.Stop()
	s.pool.Stop()
	close(s.done)
}

// Schedule transfers ownership of task to the scheduler. IDs must be unique.
func (s *Scheduler) Schedule(task ITask) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped || task == nil {
		return false
	}
	value := reflect.ValueOf(task)
	switch value.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Func, reflect.Chan, reflect.Slice:
		if value.IsNil() {
			return false
		}
	}
	id := task.GetID()
	if id == "" || s.ids[id] || task.GetInterval() < 0 {
		return false
	}
	if bt, ok := task.(*BaseTask); ok && (bt.Fn == nil || bt.RetryLimit < 0) {
		return false
	}
	s.ids[id] = true
	s.queue.Push(task)
	return true
}

// GetStats reports queue depth, worker state and task counts.
func (s *Scheduler) GetStats() Stats {
	completed, failed := s.pool.GetCounters()
	return Stats{
		QueueSize:      s.queue.Len(),
		WorkerCount:    len(s.pool.GetStats()),
		Workers:        s.pool.GetStats(),
		TasksCompleted: completed,
		TasksFailed:    failed,
	}
}
