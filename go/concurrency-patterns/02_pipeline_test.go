package main

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

// USE CASE: Serial confinement via pipelines ("pipeline through"). Mutable data
// is passed through a sequence of goroutines (stages) over channels.
// Even though multiple goroutines inspect and mutate the object across its
// lifetime, exactly ONE goroutine holds ownership at any given moment.
// Sending the pointer through a channel transfers ownership to the next stage.
//
// WHAT BREAKS WITHOUT IT:
//   If a stage continues reading or writing an object after sending it onto
//   the channel, both stages access it concurrently, triggering a data race.
//   Serial confinement requires discipline: send = relinquish ownership.
//
// SIDE EFFECTS / GOTCHAS:
//   - Relinquish ownership: never read or write a pointer after sending it to
//     the next pipeline stage.
//   - Channel closure: each stage must close its outbound channel when its inbound
//     channel closes (`for item := range in`), preventing deadlocks.
//   - Backpressure: unbuffered channels apply backpressure directly from consumer
//     to producer, bounding memory consumption.

type Order struct {
	ID        int
	Item      string
	Price     float64
	Discount  float64
	FinalCost float64
	Signature string
}

// Stage 1: Generate orders and hand them off.
func generateOrders(count int) <-chan *Order {
	out := make(chan *Order)
	go func() {
		defer close(out)
		for i := 1; i <= count; i++ {
			order := &Order{
				ID:    i,
				Item:  fmt.Sprintf("Item-%d", i),
				Price: float64(i * 10),
			}
			out <- order // ownership transferred; generator never touches order again
		}
	}()
	return out
}

// Stage 2: Calculate discount and final cost.
func applyDiscount(in <-chan *Order) <-chan *Order {
	out := make(chan *Order)
	go func() {
		defer close(out)
		for order := range in {
			// safe: exclusive access, only this stage holds `order`
			order.Discount = order.Price * 0.10
			order.FinalCost = order.Price - order.Discount
			out <- order // ownership transferred to next stage
		}
	}()
	return out
}

// Stage 3: Sign order with cryptographic checksum.
func signOrder(in <-chan *Order) <-chan *Order {
	out := make(chan *Order)
	go func() {
		defer close(out)
		for order := range in {
			// safe: exclusive access, only this stage holds `order`
			data := fmt.Sprintf("%d:%.2f", order.ID, order.FinalCost)
			hash := sha256.Sum256([]byte(data))
			order.Signature = fmt.Sprintf("%x", hash[:8])
			out <- order // ownership transferred to sink
		}
	}()
	return out
}

func TestPipelineSerialConfinement(t *testing.T) {
	const orderCount = 500

	// Assemble the pipeline stages: generate -> discount -> sign
	orders := generateOrders(orderCount)
	discounted := applyDiscount(orders)
	signed := signOrder(discounted)

	// Sink: consume and verify results
	received := 0
	for order := range signed {
		received++

		expectedPrice := float64(order.ID * 10)
		expectedDiscount := expectedPrice * 0.10
		expectedFinal := expectedPrice - expectedDiscount

		if order.Price != expectedPrice {
			t.Errorf("order %d: price = %.2f, want %.2f", order.ID, order.Price, expectedPrice)
		}
		if order.Discount != expectedDiscount {
			t.Errorf("order %d: discount = %.2f, want %.2f", order.ID, order.Discount, expectedDiscount)
		}
		if order.FinalCost != expectedFinal {
			t.Errorf("order %d: finalCost = %.2f, want %.2f", order.ID, order.FinalCost, expectedFinal)
		}
		if order.Signature == "" {
			t.Errorf("order %d: missing signature", order.ID)
		}
	}

	if received != orderCount {
		t.Fatalf("received %d orders, want %d", received, orderCount)
	}
}
