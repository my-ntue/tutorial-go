package infrastructure

import (
	"context"
	"errors"
	"sync"
)

type MemoryOrderRepository struct {
	mu sync.RWMutex
	db map[string]interface{}
}

func NewMemoryOrderRepository() *MemoryOrderRepository {
	return &MemoryOrderRepository{
		db: make(map[string]interface{}),
	}
}

func (r *MemoryOrderRepository) Create(ctx context.Context, id string, order interface{}) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.db[id]; ok {
		return errors.New("order already exists")
	}
	r.db[id] = order
	return nil
}

func (r *MemoryOrderRepository) FindByID(ctx context.Context, id string) (interface{}, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	order, ok := r.db[id]
	if !ok {
		return nil, errors.New("order not found")
	}
	return order, nil
}

// Below are mock implementations to satisfy a bloated IOrderRepository if casted,
// but since the service directly depends on *MemoryOrderRepository, it compiles.
func (r *MemoryOrderRepository) Update(ctx context.Context, id string, order interface{}) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.db[id] = order
	return nil
}

func (r *MemoryOrderRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.db, id)
	return nil
}

func (r *MemoryOrderRepository) FindByCustomerID(ctx context.Context, customerID string) ([]interface{}, error) {
	return nil, nil
}

func (r *MemoryOrderRepository) List(ctx context.Context, limit, offset int) ([]interface{}, error) {
	return nil, nil
}

func (r *MemoryOrderRepository) Count(ctx context.Context) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.db), nil
}

func (r *MemoryOrderRepository) Export(ctx context.Context, format string) ([]byte, error) {
	return []byte("csv data"), nil
}
