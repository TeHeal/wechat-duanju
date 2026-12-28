package wallet

import (
	"context"
	"sort"
	"sync"
	"time"
)

// MemoryRepo 进程内存实现（单元测试与 app.store=memory）。
type MemoryRepo struct {
	mu  sync.Mutex
	m   map[string]Txn
	seq map[string]int // 写入顺序：时间相同（Windows 时钟精度粗）时后写的排前面
	n   int
}

// NewMemoryRepo 创建内存实现。
func NewMemoryRepo() *MemoryRepo { return &MemoryRepo{m: map[string]Txn{}, seq: map[string]int{}} }

func (r *MemoryRepo) touch(id string) {
	r.n++
	r.seq[id] = r.n
}

func (r *MemoryRepo) Add(_ context.Context, t Txn) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.m[t.ID]; !ok {
		r.m[t.ID] = t
		r.touch(t.ID)
	}
	return nil
}

func (r *MemoryRepo) Get(_ context.Context, id string) (Txn, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.m[id]
	if !ok {
		return Txn{}, ErrTxnNotFound
	}
	return t, nil
}

func (r *MemoryRepo) MarkDone(_ context.Context, id string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.m[id]
	if !ok {
		return ErrTxnNotFound
	}
	t.Status, t.CreatedAt = StatusDone, at
	r.m[id] = t
	r.touch(id)
	return nil
}

func (r *MemoryRepo) ListDone(_ context.Context, userID string, offset, limit int) ([]Txn, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []Txn
	for _, t := range r.m {
		if t.UserID == userID && t.Status == StatusDone {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if !a.CreatedAt.Equal(b.CreatedAt) {
			return a.CreatedAt.After(b.CreatedAt)
		}
		return r.seq[a.ID] > r.seq[b.ID]
	})
	if offset >= len(out) {
		return []Txn{}, nil
	}
	return out[offset:min(offset+limit, len(out))], nil
}
