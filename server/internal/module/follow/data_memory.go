package follow

import (
	"context"
	"sort"
	"sync"
)

// MemoryRepo 进程内存实现（单元测试与 app.store=memory）。
type MemoryRepo struct {
	mu      sync.Mutex
	follows map[string]Follow // key → 追剧
	watches map[string]Watch  // key → 观看
}

// NewMemoryRepo 创建内存实现。
func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{follows: map[string]Follow{}, watches: map[string]Watch{}}
}

func (r *MemoryRepo) AddFollow(_ context.Context, f Follow) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.follows[key(f.UserID, f.DramaID)]; !ok {
		r.follows[key(f.UserID, f.DramaID)] = f
	}
	return nil
}

func (r *MemoryRepo) RemoveFollow(_ context.Context, userID, dramaID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.follows, key(userID, dramaID))
	return nil
}

func (r *MemoryRepo) GetFollow(_ context.Context, userID, dramaID string) (Follow, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	f, ok := r.follows[key(userID, dramaID)]
	return f, ok, nil
}

func (r *MemoryRepo) Follows(_ context.Context, userID string, limit int) ([]Follow, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []Follow
	for _, f := range r.follows {
		if f.UserID == userID {
			out = append(out, f)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out[:min(limit, len(out))], nil
}

func (r *MemoryRepo) PutWatch(_ context.Context, w Watch) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.watches[key(w.UserID, w.DramaID)] = w
	return nil
}

func (r *MemoryRepo) GetWatch(_ context.Context, userID, dramaID string) (Watch, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	w, ok := r.watches[key(userID, dramaID)]
	return w, ok, nil
}

func (r *MemoryRepo) Watches(_ context.Context, userID string, limit int) ([]Watch, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []Watch
	for _, w := range r.watches {
		if w.UserID == userID {
			out = append(out, w)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].WatchedAt.After(out[j].WatchedAt) })
	return out[:min(limit, len(out))], nil
}

func (r *MemoryRepo) RemoveWatches(_ context.Context, userID string, dramaIDs []string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(dramaIDs) == 0 {
		for k, w := range r.watches {
			if w.UserID == userID {
				delete(r.watches, k)
			}
		}
		return nil
	}
	for _, id := range dramaIDs {
		delete(r.watches, key(userID, id))
	}
	return nil
}
