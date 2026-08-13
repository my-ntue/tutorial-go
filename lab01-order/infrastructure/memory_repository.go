package infrastructure

import (
	"context"
	"errors"
	"sync"
)

type OrderRecord struct {
	ID           string
	CustomerID   string
	CustomerType string
	Subtotal     int
	Discount     int
	ShippingFee  int
	Total        int
	Status       string
}

type MemoryOrderRepository struct {
	mu sync.RWMutex
	db map[string]*OrderRecord
}

func NewMemoryOrderRepository() *MemoryOrderRepository {
	return &MemoryOrderRepository{
		db: make(map[string]*OrderRecord),
	}
}

// Save stores order data mapping from order domain struct (Decoupled via adapters or simple type conversion)
func (r *MemoryOrderRepository) Save(ctx context.Context, id string, customerID string, customerType string, subtotal, discount, shipping, total int, status string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.db[id]; ok {
		return errors.New("order already exists")
	}
	r.db[id] = &OrderRecord{
		ID:           id,
		CustomerID:   customerID,
		CustomerType: customerType,
		Subtotal:     subtotal,
		Discount:     discount,
		ShippingFee:  shipping,
		Total:        total,
		Status:       status,
	}
	return nil
}

func (r *MemoryOrderRepository) FindByID(ctx context.Context, id string) (*OrderRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o, ok := r.db[id]
	if !ok {
		return nil, errors.New("order not found")
	}
	return o, nil
}
