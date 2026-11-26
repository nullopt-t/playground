package main

import (
	"container/list"
	"fmt"
	"testing"
)

func ReverseList(l *list.List) *list.List {
	if l.Len() <= 1 {
		return l
	}
	e := l.Front()
	for e != nil {
		tmp := e.Next()  // store the next element
		l.MoveToFront(e) // moves the element e to the front of the list
		e = tmp
	}
	return l
}

func ListToString(l *list.List) string {
	var result string
	for e := l.Front(); e != nil; e = e.Next() {
		result += fmt.Sprintf("%v ", e.Value)
	}
	return result
}

func TestPushList(t *testing.T) {
	// contains two pointers one for the next and one for the previous element,
	// and a value of the current element
	// the list accepts any type of value, including strings, integers, and structs
	// must pay attention to the type of value when retrieving it from the list or things will panic
	// the list is not thread-safe, so it should not be used in concurrent programs without proper synchronization
	// the list is not a slice, so it does not have a capacity or a backing array, and it does not support indexing
	l := list.New()

	t.Run("push back", func(t *testing.T) {
		l.PushBack(5) // inserts a new element at the back of the list
		if l.Len() != 1 {
			t.Errorf("Expected length 1, got %d", l.Len())
		}
	})

	t.Run("push front", func(t *testing.T) {
		l.PushFront(3) // inserts a new element at the front of the list
		if l.Front().Value != 3 {
			t.Errorf("Expected front value 3, got %v", l.Front().Value)
		}
	})

	t.Run("reverse list", func(t *testing.T) {
		ReverseList(l) // reverses the list
		if l.Front().Value != 5 {
			t.Errorf("Expected front value 5 after reverse, got %v", l.Front().Value)
		}
	})

	t.Run("move front", func(t *testing.T) {
		back := l.Back().Value // gets the last element of the list
		t.Log(ListToString(l))
		l.MoveToFront(l.Back())
		t.Log(ListToString(l))
		if l.Front().Value != back {
			t.Errorf("Expected front value %v after moving to front, got %v", back, l.Front().Value)
		}
	})
	t.Run("insert string", func(t *testing.T) {
		l.PushBack("Amr")
		t.Log(ListToString(l))
		if l.Back().Value.(string) != "Amr" {
			t.Errorf("Expected back value 'Amr', got %v", l.Back().Value)
		}
	})
}
