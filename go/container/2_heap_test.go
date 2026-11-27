package main

import (
	// sort.Interface is an interface that defines the methods required for sorting a collection of elements.
	// a container/heap is an interface that implements the sort.Interface and has Push and Pop methods.
	// The heap is a min-heap by default, which means that the smallest element is at the root of the heap.
	// but can be customized to be a max-heap (the largest element is at the root of the heap)
	// by implementing the Less method accordingly.
	// The heap package provides functions to initialize, push, pop, and
	// remove elements from the heap while maintaining the heap property.
	"container/heap"

	"testing"
)

type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IntHeap) Push(x interface{}) {
	*h = append(*h, x.(int))
}

func (h *IntHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func TestPushHeap(t *testing.T) {
	h := &IntHeap{2, 1, 5}
	heap.Init(h)
	heap.Push(h, 3)
	if (*h)[0] != 1 {
		t.Errorf("Expected min value 1, got %d", (*h)[0])
	}
}

func TestPopHeap(t *testing.T) {
	h := &IntHeap{2, 1, 5}
	heap.Init(h)
	min := heap.Pop(h).(int)
	if min != 1 {
		t.Errorf("Expected min value 1, got %d", min)
	}
	if (*h)[0] != 2 {
		t.Errorf("Expected new min value 2, got %d", (*h)[0])
	}
}