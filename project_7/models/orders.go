package models

import (
	"fmt"
	"sync"
	"project_7/order_error"
)

type Pricer interface {
	CalculateTotal(order Order) (int, error)
}

type Order struct {
	ID    int      `json:"id"`
	Table int      `json:"table"`
	Items []string `json:"items"`
	Price float64  `json:"price"`
}

type OrderStatus struct {
	mu            sync.Mutex
	TotalRevenue  float64
	RejectedCount int
}

func (s *OrderStatus) UpdateTotalRevenue(price float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.TotalRevenue += price
}

func (s *OrderStatus) UpdateRejectedCount() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.RejectedCount++
}

type StandardPricer struct{}

func (s StandardPricer) CalculateTotal(order Order) (int, error) {
	if len(order.Items) == 0 {
		return 0, fmt.Errorf("order %d has no items: %w", order.ID, order_error.ErrEmptyItems)
	}
	if order.Price < 0 {
		return 0, fmt.Errorf("order %d has negative price: %w", order.ID, order_error.ErrNegativePrice)
	}
	return int(order.Price), nil
}

type VIPPricer struct {
	Discount float64
}

func (v VIPPricer) CalculateTotal(order Order) (int, error) {
	if len(order.Items) == 0 {
		return 0, fmt.Errorf("vip order %d has no items: %w", order.ID, order_error.ErrEmptyItems)
	}
	if order.Price < 0 {
		return 0, fmt.Errorf("vip order %d has negative price: %w", order.ID, order_error.ErrNegativePrice)
	}
	finalPrice := order.Price * (1 - v.Discount)
	return int(finalPrice), nil
}