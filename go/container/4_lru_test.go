package main

import (
	"container/list"
	"slices"
	"testing"
)

// Use case: keep only the N most recently used items and drop the rest.
// A plain map never forgets, so it grows forever; an LRU cache bounds memory
// while keeping the entries users touch most often.
//
// Gotcha: this is NOT thread-safe (container/list and map are not), so wrap it
// in a sync.Mutex before sharing it between goroutines.

type lruEntry struct {
	key   string
	value any
}

type LRU struct {
	capacity int
	// order holds the keys: front = most recently used, back = eviction candidate.
	order *list.List
	// items maps a key to its list element so Get can MoveToFront in O(1).
	items map[string]*list.Element
}

func NewLRU(capacity int) *LRU {
	return &LRU{
		capacity: capacity,
		order:    list.New(),
		items:    make(map[string]*list.Element),
	}
}

// Get returns the value and marks the key as most recently used.
func (c *LRU) Get(key string) (any, bool) {
	el, ok := c.items[key]
	if !ok {
		return nil, false
	}
	c.order.MoveToFront(el)
	return el.Value.(*lruEntry).value, true
}

// Put inserts or updates a key, then drops the least recently used key
// (list.Back()) when the cache is over capacity.
func (c *LRU) Put(key string, value any) {
	if c.capacity <= 0 {
		return // capacity 0 disables the cache instead of panicking
	}

	if el, ok := c.items[key]; ok {
		el.Value.(*lruEntry).value = value
		c.order.MoveToFront(el)
		return
	}

	el := c.order.PushFront(&lruEntry{key: key, value: value})
	c.items[key] = el

	if c.order.Len() > c.capacity {
		oldest := c.order.Back()
		c.order.Remove(oldest)
		// The key is stored inside the entry so eviction can clean up the map.
		delete(c.items, oldest.Value.(*lruEntry).key)
	}
}

// Keys returns the keys from most to least recently used.
func (c *LRU) Keys() []string {
	keys := make([]string, 0, c.order.Len())
	for e := c.order.Front(); e != nil; e = e.Next() {
		keys = append(keys, e.Value.(*lruEntry).key)
	}
	return keys
}

func assertLRUKeys(t *testing.T, c *LRU, want ...string) {
	t.Helper()
	if got := c.Keys(); !slices.Equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

func TestLRUEvictsLeastRecentlyUsed(t *testing.T) {
	c := NewLRU(2)
	c.Put("a", 1)
	c.Put("b", 2)

	c.Get("a") // "a" is now most recent, so "b" is the eviction candidate
	c.Put("c", 3)

	assertLRUKeys(t, c, "c", "a")
	if _, ok := c.Get("b"); ok {
		t.Fatal("b should have been evicted")
	}
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("a = %v, %v; want 1, true", v, ok)
	}
}

func TestLRUUpdateRefreshesWithoutEviction(t *testing.T) {
	c := NewLRU(2)
	c.Put("a", 1)
	c.Put("b", 2)

	c.Put("a", 10) // update: value changes and "a" moves to the front
	assertLRUKeys(t, c, "a", "b")
	if v, _ := c.Get("a"); v != 10 {
		t.Fatalf("a = %v, want 10", v)
	}
	if c.order.Len() != 2 {
		t.Fatalf("duplicate key grew the cache to %d", c.order.Len())
	}

	c.Put("c", 3) // "b" is still least recent
	assertLRUKeys(t, c, "c", "a")
}

func TestLRUZeroCapacity(t *testing.T) {
	c := NewLRU(0)
	c.Put("a", 1)
	if _, ok := c.Get("a"); ok {
		t.Fatal("zero-capacity cache should store nothing")
	}
	if len(c.Keys()) != 0 {
		t.Fatalf("expected empty cache, got %v", c.Keys())
	}
}

func TestLRUManyPutsKeepOnlyCapacity(t *testing.T) {
	c := NewLRU(3)
	for _, k := range []string{"a", "b", "c", "d", "e"} {
		c.Put(k, k)
	}
	assertLRUKeys(t, c, "e", "d", "c")
}
