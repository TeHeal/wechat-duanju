package unlock

import (
	"context"
	"sort"
	"sync"
)

// MemoryRepo 进程内存实现（单元测试与 app.store=memory）。
type MemoryRepo struct {
	mu sync.Mutex
	m  map[string]map[int]Record // userID|dramaID → 集号 → 记录
}

// NewMemoryRepo 创建内存实现。
func NewMemoryRepo() *MemoryRepo { return &MemoryRepo{m: map[string]map[int]Record{}} }

func (r *MemoryRepo) Episodes(_ context.Context, userID, dramaID string) ([]int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []int
	for no := range r.m[userID+"|"+dramaID] {
		out = append(out, no)
	}
	sort.Ints(out)
	return out, nil
}

func (r *MemoryRepo) Add(_ context.Context, rec Record) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := rec.UserID + "|" + rec.DramaID
	if r.m[k] == nil {
		r.m[k] = map[int]Record{}
	}
	if _, ok := r.m[k][rec.SerialNo]; !ok {
		r.m[k][rec.SerialNo] = rec
	}
	return nil
}
