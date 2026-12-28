package drama

import (
	"context"
	"sync"
)

// MemoryRepo 进程内存实现：单元测试和 app.store=memory 的本地调试用。
type MemoryRepo struct {
	mu sync.Mutex
	m  map[string]Drama
}

// NewMemoryRepo 创建内存实现。
func NewMemoryRepo() *MemoryRepo { return &MemoryRepo{m: map[string]Drama{}} }

func (r *MemoryRepo) All(_ context.Context) ([]Drama, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Drama, 0, len(r.m))
	for _, d := range r.m {
		out = append(out, d)
	}
	return out, nil
}

func (r *MemoryRepo) Upsert(_ context.Context, d Drama) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[d.ID] = d
	return nil
}
