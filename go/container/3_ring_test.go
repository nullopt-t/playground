package main

import (
	"container/ring"
	"testing"
)

type Queue struct {
	tail *ring.Ring
	head *ring.Ring
}

func NewQueue(size int) *Queue {
	if size <= 0 {
		return nil
	}

	q := &Queue{}
	q.tail = ring.New(size)
	q.head = nil
	return q
}

func (q *Queue) isFull() bool {
	return q.head == q.tail && q.head != nil 
}

func (q *Queue) isEmpty() bool {
	return q.head == nil
}

func (q *Queue) Enqueue(value any) {
	if q.isFull() {
		q.head = q.head.Next()
	}
	if q.isEmpty() {
		q.head = q.tail
	}
	q.tail.Value = value
	q.tail = q.tail.Next()
}

func (q *Queue) Dequeue() any {
	if q.isEmpty() {
		return nil
	}

	value := q.head.Value
	q.head.Value = nil
	q.head = q.head.Next()
	return value
}

func TestQueue(t *testing.T) {
	q := NewQueue(2)

	t.Run("enqueue 3 elements", func(t *testing.T) {
		q.Enqueue(1)
		q.Enqueue(2)
		q.Enqueue(3)

		num := q.Dequeue().(int)
		if num != 2 {
			t.Fatalf("expected 2 got %d", num)
		}
	})
}



func TestFIFO(t *testing.T) {
	q := NewQueue(3)

	q.Enqueue("A")
	q.Enqueue("B")
	q.Enqueue("C")

	for _, want := range []string{"A", "B", "C"} {
		got := q.Dequeue()
		if got != want {
			t.Fatalf("Dequeue() = %v, want %v", got, want)
		}
	}
}

func TestDequeueEmpty(t *testing.T) {
	q := NewQueue(3)

	if got := q.Dequeue(); got != nil {
		t.Fatalf("Dequeue() = %v, want nil", got)
	}
}

func TestOverwriteOldest(t *testing.T) {
	q := NewQueue(3)

	q.Enqueue("A")
	q.Enqueue("B")
	q.Enqueue("C")
	q.Enqueue("D")

	for _, want := range []string{"B", "C", "D"} {
		got := q.Dequeue()
		if got != want {
			t.Fatalf("Dequeue() = %v, want %v", got, want)
		}
	}
}

func TestDequeueUntilEmpty(t *testing.T) {
	q := NewQueue(3)

	q.Enqueue("A")
	q.Enqueue("B")

	q.Dequeue()
	q.Dequeue()

	if got := q.Dequeue(); got != nil {
		t.Fatalf("Dequeue() = %v, want nil", got)
	}
}


func TestCapacityOne(t *testing.T) {
	q := NewQueue(1)

	q.Enqueue("A")
	q.Enqueue("B")

	if got := q.Dequeue(); got != "B" {
		t.Fatalf("Dequeue() = %v, want B", got)
	}

	if got := q.Dequeue(); got != nil {
		t.Fatalf("Dequeue() = %v, want nil", got)
	}
}

func TestInvalidCapacity(t *testing.T) {
	if q := NewQueue(0); q != nil {
		t.Fatal("NewQueue(0) should return nil")
	}

	if q := NewQueue(-1); q != nil {
		t.Fatal("NewQueue(-1) should return nil")
	}
}



func TestRingContainer(t *testing.T) {
	// Ring is a circular list that can be used to implement queues, buffers, and other data structures.
	// It has a fixed size and can be traversed in both directions.
	//
	ring := ring.New(5) // Create a new ring with 5 elements
	// Fill the ring with values
	for i := 0; i < 5; i++ {
		ring.Value = i
		ring = ring.Next()
	}

	// Iterate over the ring and check values
	expected := 0
	ring.Do(func(p interface{}) {
		if p.(int) != expected {
			t.Errorf("Expected %d, got %d", expected, p.(int))
		}
		expected++
	})
}
