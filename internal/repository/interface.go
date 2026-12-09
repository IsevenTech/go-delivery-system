package repository

import "go-delivery-system/internal/model"

// Orders defines the storage operations used by the HTTP handlers.
type Orders interface {
	List() ([]model.Order, error)
	Create(model.Order) (model.Order, error)
	UpdateStatus(int, string) (model.Order, error)
	UpdatePayment(int, string) (model.Order, error)
}
