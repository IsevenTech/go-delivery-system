package repository

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"go-delivery-system/internal/model"
)

var ErrNotFound = errors.New("order not found")

// OrderStore keeps orders in a JSON file and protects concurrent requests.
type OrderStore struct {
	mu     sync.RWMutex
	orders []model.Order
	nextID int
	path   string
}

func NewOrderStore(path string) (*OrderStore, error) {
	s := &OrderStore{orders: []model.Order{}, nextID: 1, path: path}
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err == nil {
		if err := json.Unmarshal(data, &s.orders); err != nil {
			return nil, err
		}
		for _, order := range s.orders {
			if order.ID >= s.nextID {
				s.nextID = order.ID + 1
			}
		}
	}
	return s, nil
}

func (s *OrderStore) List() ([]model.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.Order, len(s.orders))
	copy(result, s.orders)
	return result, nil
}

func (s *OrderStore) Create(order model.Order) (model.Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	order.ID = s.nextID
	order.Status = "pending"
	s.orders = append(s.orders, order)
	if err := s.saveLocked(); err != nil {
		s.orders = s.orders[:len(s.orders)-1]
		return model.Order{}, err
	}
	s.nextID++
	return order, nil
}

func (s *OrderStore) UpdateStatus(id int, status string) (model.Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.orders {
		if s.orders[i].ID == id {
			previous := s.orders[i].Status
			s.orders[i].Status = status
			if err := s.saveLocked(); err != nil {
				s.orders[i].Status = previous
				return model.Order{}, err
			}
			return s.orders[i], nil
		}
	}
	return model.Order{}, ErrNotFound
}

func (s *OrderStore) UpdatePayment(id int, paymentStatus string) (model.Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.orders {
		if s.orders[i].ID == id {
			previous := s.orders[i].PaymentStatus
			s.orders[i].PaymentStatus = paymentStatus
			if err := s.saveLocked(); err != nil {
				s.orders[i].PaymentStatus = previous
				return model.Order{}, err
			}
			return s.orders[i], nil
		}
	}
	return model.Order{}, ErrNotFound
}

func (s *OrderStore) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.orders, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
