package repository

import (
	"path/filepath"
	"testing"

	"go-delivery-system/internal/model"
)

func TestOrdersPersistAcrossStoreRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", "orders.json")
	store, err := NewOrderStore(path)
	if err != nil {
		t.Fatal(err)
	}
	created, err := store.Create(model.Order{Customer: "Maria", Address: "Dublin 1"})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != 1 || created.Status != "pending" {
		t.Fatalf("unexpected created order: %#v", created)
	}

	reopened, err := NewOrderStore(path)
	if err != nil {
		t.Fatal(err)
	}
	orders, err := reopened.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(orders) != 1 || orders[0].Customer != "Maria" {
		t.Fatalf("order was not persisted: %#v", orders)
	}
	updated, err := reopened.UpdateStatus(1, "delivered")
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != "delivered" {
		t.Fatalf("status was not updated: %#v", updated)
	}
	paid, err := reopened.UpdatePayment(1, "paid")
	if err != nil {
		t.Fatal(err)
	}
	if paid.PaymentStatus != "paid" {
		t.Fatalf("payment status was not updated: %#v", paid)
	}
	finalStore, err := NewOrderStore(path)
	if err != nil {
		t.Fatal(err)
	}
	finalOrders, err := finalStore.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(finalOrders) != 1 || finalOrders[0].PaymentStatus != "paid" {
		t.Fatalf("payment status was not persisted: %#v", finalOrders)
	}
}
