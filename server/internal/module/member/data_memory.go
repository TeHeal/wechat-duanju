package member

import (
	"context"
	"sync"
	"time"
)

// MemoryRepo 进程内存实现（单元测试与 app.store=memory）。
type MemoryRepo struct {
	mu      sync.Mutex
	members map[string]Membership
	orders  map[string]Order
}

// NewMemoryRepo 创建内存实现。
func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{members: map[string]Membership{}, orders: map[string]Order{}}
}

func (r *MemoryRepo) Get(_ context.Context, userID string) (Membership, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.members[userID], nil
}

func (r *MemoryRepo) AddOrder(_ context.Context, o Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.orders[o.ID]; !ok {
		r.orders[o.ID] = o
	}
	return nil
}

func (r *MemoryRepo) GetOrder(_ context.Context, id string) (Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	o, ok := r.orders[id]
	if !ok {
		return Order{}, ErrOrderNotFound
	}
	return o, nil
}

func (r *MemoryRepo) Grant(_ context.Context, orderID string, extend func(old time.Time) time.Time) (Membership, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	o, ok := r.orders[orderID]
	if !ok {
		return Membership{}, false, ErrOrderNotFound
	}
	if o.Status == StatusDone {
		return r.members[o.UserID], false, nil
	}
	m := Membership{ExpireAt: extend(r.members[o.UserID].ExpireAt)}
	r.members[o.UserID] = m
	o.Status = StatusDone
	r.orders[orderID] = o
	return m, true, nil
}
