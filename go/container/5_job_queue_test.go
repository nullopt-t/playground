package main

import (
	"container/list"
	"slices"
	"testing"
)

// Use case: workers pull tasks off a queue. Most jobs should run in arrival
// order (FIFO), but an urgent job must jump ahead without re-sorting anything.
// Pushing urgent work to the front and normal work to the back does that in O(1).
//
// Gotcha: front/back insertion gives you only two tiers. For many priority
// levels use container/heap (see 2_heap_test.go). Not thread-safe: one mutex
// around Submit/Process if several goroutines share the queue.

type Job struct {
	ID     string
	Urgent bool
}

type JobQueue struct {
	jobs *list.List // front = next to process, back = newest normal job
}

func NewJobQueue() *JobQueue {
	return &JobQueue{jobs: list.New()}
}

// Submit enqueues normal jobs at the back (FIFO) and urgent jobs at the front,
// so Process picks urgent work first.
func (q *JobQueue) Submit(job Job) {
	if job.Urgent {
		q.jobs.PushFront(job)
		return
	}
	q.jobs.PushBack(job)
}

// Process removes and returns the job at the front of the queue.
func (q *JobQueue) Process() (Job, bool) {
	front := q.jobs.Front()
	if front == nil {
		return Job{}, false
	}
	q.jobs.Remove(front)
	return front.Value.(Job), true
}

func (q *JobQueue) Len() int {
	return q.jobs.Len()
}

// drain processes every job and returns their IDs in processing order.
func drain(q *JobQueue) []string {
	var ids []string
	for {
		job, ok := q.Process()
		if !ok {
			return ids
		}
		ids = append(ids, job.ID)
	}
}

func TestJobQueueFIFO(t *testing.T) {
	q := NewJobQueue()
	q.Submit(Job{ID: "a"})
	q.Submit(Job{ID: "b"})
	q.Submit(Job{ID: "c"})

	if got := drain(q); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("processing order = %v, want [a b c]", got)
	}
	if q.Len() != 0 {
		t.Fatalf("queue length = %d, want 0", q.Len())
	}
}

func TestJobQueueUrgentJumpsAhead(t *testing.T) {
	q := NewJobQueue()
	q.Submit(Job{ID: "normal-1"})
	q.Submit(Job{ID: "urgent-1", Urgent: true})
	q.Submit(Job{ID: "normal-2"})
	q.Submit(Job{ID: "urgent-2", Urgent: true})

	// Urgent jobs come out newest-first (LIFO at the front), then normal jobs
	// keep their arrival order (FIFO at the back).
	want := []string{"urgent-2", "urgent-1", "normal-1", "normal-2"}
	if got := drain(q); !slices.Equal(got, want) {
		t.Fatalf("processing order = %v, want %v", got, want)
	}
}

func TestJobQueueEmpty(t *testing.T) {
	q := NewJobQueue()
	if _, ok := q.Process(); ok {
		t.Fatal("Process on an empty queue should return false")
	}
	if q.Len() != 0 {
		t.Fatalf("queue length = %d, want 0", q.Len())
	}
}
