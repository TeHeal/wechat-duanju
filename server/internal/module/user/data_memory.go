package user

import (
	"context"
	"sync"
	"time"
)

// MemoryRepo 进程内存实现：单元测试和 app.store=memory 的本地调试用。
type MemoryRepo struct {
	mu     sync.Mutex
	byID   map[string]*User
	byOpen map[string]string
}

// NewMemoryRepo 创建内存实现。
func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{byID: map[string]*User{}, byOpen: map[string]string{}}
}

func (r *MemoryRepo) LoginByOpenID(_ context.Context, openID, unionID, newID string, now time.Time) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if id, ok := r.byOpen[openID]; ok {
		u := r.byID[id]
		u.LastLoginAt = now
		if unionID != "" {
			u.UnionID = unionID
		}
		return *u, nil
	}
	u := &User{ID: newID, OpenID: openID, UnionID: unionID, CreatedAt: now, LastLoginAt: now}
	r.byID[newID] = u
	r.byOpen[openID] = newID
	return *u, nil
}

func (r *MemoryRepo) Get(_ context.Context, id string) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.byID[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return *u, nil
}

func (r *MemoryRepo) UpdateProfile(_ context.Context, id string, p ProfilePatch) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.byID[id]
	if !ok {
		return User{}, ErrNotFound
	}
	if p.Nickname != nil {
		u.Nickname = *p.Nickname
	}
	if p.AvatarURL != nil {
		u.AvatarURL = *p.AvatarURL
	}
	return *u, nil
}
