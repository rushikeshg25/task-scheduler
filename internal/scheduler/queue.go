package scheduler

import (
	"container/heap"
	"sync"
	"time"
)

type queuedTask struct {
	ITask
	sequence uint64
}

// TaskHeap orders by due time, then priority, then insertion sequence.
type TaskHeap []*queuedTask

func (h TaskHeap) Len() int { return len(h) }

func (h TaskHeap) Less(i, j int) bool {
	if h[i].GetScheduledAt().Equal(h[j].GetScheduledAt()) {
		if h[i].GetPriority() == h[j].GetPriority() {
			return h[i].sequence < h[j].sequence
		}
		return h[i].GetPriority() > h[j].GetPriority()
	}
	return h[i].GetScheduledAt().Before(h[j].GetScheduledAt())
}

func (h TaskHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

// Push appends the entry supplied by container/heap.
func (h *TaskHeap) Push(x interface{}) {
	item := x.(*queuedTask)
	*h = append(*h, item)
}

// Pop removes the last entry after container/heap reorders it.
func (h *TaskHeap) Pop() interface{} {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[0 : n-1]
	return item
}

// PriorityQueue serializes access to the task heap.
type PriorityQueue struct {
	next uint64
	mu   sync.Mutex
	heap TaskHeap
}

// NewPriorityQueue creates an empty queue.
func NewPriorityQueue() *PriorityQueue {
	pq := &PriorityQueue{
		heap: make(TaskHeap, 0),
	}
	heap.Init(&pq.heap)
	return pq
}

// Push schedules a non-nil task and records its insertion order.
func (pq *PriorityQueue) Push(task ITask) {
	pq.mu.Lock()
	defer pq.mu.Unlock()
	if task == nil {
		return
	}
	pq.next++
	heap.Push(&pq.heap, &queuedTask{task, pq.next})
}

// Pop removes the first task, even if it is not due yet.
func (pq *PriorityQueue) Pop() ITask {
	pq.mu.Lock()
	defer pq.mu.Unlock()
	if len(pq.heap) == 0 {
		return nil
	}
	return heap.Pop(&pq.heap).(*queuedTask).ITask
}

// Peak returns the next task without consuming it.
func (pq *PriorityQueue) Peak() ITask {
	pq.mu.Lock()
	defer pq.mu.Unlock()
	if len(pq.heap) == 0 {
		return nil
	}
	return pq.heap[0]
}

// Len reports the number of queued tasks.
func (pq *PriorityQueue) Len() int {
	pq.mu.Lock()
	defer pq.mu.Unlock()
	return pq.heap.Len()
}

// PopReady removes the next task only when due by now.
func (pq *PriorityQueue) PopReady(now time.Time) ITask {
	pq.mu.Lock()
	defer pq.mu.Unlock()
	if len(pq.heap) == 0 || pq.heap[0].GetScheduledAt().After(now) {
		return nil
	}
	return heap.Pop(&pq.heap).(*queuedTask).ITask
}
