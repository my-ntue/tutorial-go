package repository

import (
	"context"
	"errors"
	"sync"
)

type PaymentRecord struct {
	ID         string
	CustomerID string
	Amount     int
	Method     string
	Status     string
	ProviderID string
}

type MemoryPaymentRepository struct {
	mu sync.RWMutex
	db map[string]*PaymentRecord
}

func NewMemoryPaymentRepository() *MemoryPaymentRepository {
	return &MemoryPaymentRepository{
		db: make(map[string]*PaymentRecord),
	}
}

func (r *MemoryPaymentRepository) Save(ctx context.Context, p *PaymentRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.db[p.ID] = p
	return nil
}

func (r *MemoryPaymentRepository) Get(ctx context.Context, id string) (*PaymentRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.db[id]
	if !ok {
		return nil, errors.New("payment not found")
	}
	return p, nil
}
