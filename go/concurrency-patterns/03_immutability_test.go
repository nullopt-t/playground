package main

import (
	"sync"
	"testing"
)

// USE CASE: Immutability / Read-Only sharing. The simplest way to avoid a
// data race is to never write to the variable once it is shared.
// If state is written once during setup and thereafter only read, any number of
// goroutines can access it concurrently without mutexes or channels.
//
// WHAT BREAKS WITHOUT IT:
//   If a shared data structure (e.g. configuration map, lookup table) is modified
//   in-place while other goroutines read it, a data race occurs.
//   Concurrent map reads and writes panic at runtime.
//
// SIDE EFFECTS / GOTCHAS:
//   - Go does not have immutable structs or slices natively; immutability is
//     enforced by convention or unexported fields with read-only accessors.
//   - Initialization must happen-before concurrent goroutines start (e.g. before
//     launching goroutines, or via sync.Once).
//   - Defensive copies: when returning slices or maps from an immutable object,
//     copy them so callers cannot mutate the underlying memory.

type AppConfig struct {
	env       string
	timeoutMs int
	features  map[string]bool // unexported to prevent external mutation
}

func NewAppConfig(env string, timeoutMs int, features map[string]bool) *AppConfig {
	// Defensive copy of mutable inputs during initialization
	featCopy := make(map[string]bool, len(features))
	for k, v := range features {
		featCopy[k] = v
	}
	return &AppConfig{
		env:       env,
		timeoutMs: timeoutMs,
		features:  featCopy,
	}
}

func (c *AppConfig) Env() string {
	return c.env
}

func (c *AppConfig) TimeoutMs() int {
	return c.timeoutMs
}

func (c *AppConfig) FeatureEnabled(name string) bool {
	// Safe: c.features is never mutated after NewAppConfig returns
	return c.features[name]
}

func TestImmutableConfigConcurrent(t *testing.T) {
	config := NewAppConfig("production", 5000, map[string]bool{
		"darkMode":      true,
		"betaDashboard": false,
		"analytics":     true,
	})

	const readers = 30
	const queriesPerReader = 200

	var wg sync.WaitGroup
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < queriesPerReader; j++ {
				if config.Env() != "production" {
					t.Errorf("unexpected env: %s", config.Env())
				}
				if config.TimeoutMs() != 5000 {
					t.Errorf("unexpected timeout: %d", config.TimeoutMs())
				}
				if !config.FeatureEnabled("darkMode") {
					t.Errorf("expected darkMode to be enabled")
				}
				if config.FeatureEnabled("betaDashboard") {
					t.Errorf("expected betaDashboard to be disabled")
				}
			}
		}()
	}
	wg.Wait()
}
