package domain

import (
	"testing"

	"github.com/google/uuid"
	events "github.com/thangchung/go-coffeeshop/internal/pkg/event"
	shared "github.com/thangchung/go-coffeeshop/internal/pkg/shared_kernel"
)

func newTestOrder(status shared.Status) *Order {
	order := NewOrder(shared.OrderSourceCounter, uuid.New(), status, shared.LocationAtlanta)
	order.LineItems = []*LineItem{
		NewLineItem(shared.ItemTypeLatte, "LATTE", 3, status, true),
		NewLineItem(shared.ItemTypeMuffin, "MUFFIN", 2, status, false),
	}

	return order
}

func TestOrderCancel(t *testing.T) {
	t.Run("in process order is cancelled with its items", func(t *testing.T) {
		order := newTestOrder(shared.StatusInProcess)

		if err := order.Cancel(); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if order.OrderStatus != shared.StatusCancelled {
			t.Errorf("order status = %v, want cancelled", order.OrderStatus)
		}

		for _, item := range order.LineItems {
			if item.ItemStatus != shared.StatusCancelled {
				t.Errorf("item status = %v, want cancelled", item.ItemStatus)
			}
		}
	})

	for _, status := range []shared.Status{shared.StatusPlaced, shared.StatusFulfilled, shared.StatusCancelled} {
		order := newTestOrder(status)

		if err := order.Cancel(); err != ErrOrderNotCancellable {
			t.Errorf("status %v: err = %v, want ErrOrderNotCancellable", status, err)
		}

		if order.OrderStatus != status {
			t.Errorf("status %v: order status changed to %v", status, order.OrderStatus)
		}
	}
}

func TestOrderApplyOnCancelledOrder(t *testing.T) {
	order := newTestOrder(shared.StatusInProcess)
	if err := order.Cancel(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := order.Apply(&events.OrderUp{ItemType: shared.ItemTypeLatte}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if order.OrderStatus != shared.StatusCancelled {
		t.Errorf("order status = %v, want cancelled", order.OrderStatus)
	}

	for _, item := range order.LineItems {
		if item.ItemStatus != shared.StatusCancelled {
			t.Errorf("item status = %v, want cancelled", item.ItemStatus)
		}
	}
}
