package main

import (
	"sync"
	"testing"
)

// USE CASE: A monitor goroutine confines mutable state (here, bank balance)
// to a single goroutine. Instead of protecting shared variables with locks,
// other goroutines communicate with the monitor exclusively via channels.
// This is the Go philosophy: "Do not communicate by sharing memory; instead,
// share memory by communicating."
//
// WHAT BREAKS WITHOUT IT:
//   If multiple goroutines read and write balance concurrently without
//   synchronization or confinement, Go's race detector flags a data race.
//   Concurrent updates cause lost deposits, torn reads, and corrupted balances.
//
// SIDE EFFECTS / GOTCHAS:
//   - All operations on the confined variable are serialized by the monitor.
//     Do not perform slow I/O or blocking network calls inside the monitor loop.
//   - Goroutine leaks: always provide a shutdown signal (e.g. a quit channel)
//     so the monitor goroutine terminates cleanly when done.
//   - Request/reply synchronization: operations requiring a return value (like
//     Withdraw or Balance) send a private response channel to the monitor.

type withdrawReq struct {
	amount int
	ok     chan bool
}

type Teller struct {
	deposits  chan int
	balances  chan int
	withdraws chan withdrawReq
	quit      chan struct{}
}

func NewTeller(initialBalance int) *Teller {
	t := &Teller{
		deposits:  make(chan int),
		balances:  make(chan int),
		withdraws: make(chan withdrawReq),
		quit:      make(chan struct{}),
	}
	go t.monitor(initialBalance)
	return t
}

func (t *Teller) monitor(balance int) {
	for {
		select {
		case amount := <-t.deposits:
			balance += amount // safe: balance is confined exclusively to this goroutine
		case t.balances <- balance:
			// safe: sends current balance only when a reader is waiting
		case req := <-t.withdraws:
			if balance >= req.amount {
				balance -= req.amount
				req.ok <- true
			} else {
				req.ok <- false
			}
		case <-t.quit:
			return // exit cleanly to prevent goroutine leaks
		}
	}
}

func (t *Teller) Deposit(amount int) {
	t.deposits <- amount
}

func (t *Teller) Balance() int {
	return <-t.balances
}

func (t *Teller) Withdraw(amount int) bool {
	reply := make(chan bool)
	t.withdraws <- withdrawReq{amount: amount, ok: reply}
	return <-reply
}

func (t *Teller) Close() {
	close(t.quit)
}

func TestMonitorTellerConcurrent(t *testing.T) {
	teller := NewTeller(1000)
	defer teller.Close()

	const workers = 20
	const perWorker = 100

	var wg sync.WaitGroup

	// Concurrent depositors
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < perWorker; j++ {
				teller.Deposit(10)
			}
		}()
	}

	// Concurrent withdrawers
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < perWorker; j++ {
				if !teller.Withdraw(10) {
					t.Errorf("expected withdrawal to succeed")
				}
			}
		}()
	}

	// Concurrent balance inquiries
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-done:
				return
			default:
				b := teller.Balance()
				if b < 0 {
					t.Errorf("balance went negative: %d", b)
				}
			}
		}
	}()

	wg.Wait()
	close(done)

	// Since workers*perWorker deposits of 10 and withdrawals of 10 match,
	// final balance must equal the initial 1000.
	if got := teller.Balance(); got != 1000 {
		t.Fatalf("balance = %d, want 1000", got)
	}
}

func TestMonitorTellerWithdrawLimit(t *testing.T) {
	teller := NewTeller(50)
	defer teller.Close()

	if ok := teller.Withdraw(100); ok {
		t.Fatalf("expected withdraw to fail due to insufficient funds")
	}

	if got := teller.Balance(); got != 50 {
		t.Fatalf("balance = %d, want 50", got)
	}
}
