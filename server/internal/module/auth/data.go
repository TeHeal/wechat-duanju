package auth

import (
	"context"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"duanju/server/internal/platform/redisx"
)

// SessionKeyTTL 会话（openid + 微信 session_key）保存时长（播放器解锁数据加密、虚拟支付签名要用），每次登录刷新。
const SessionKeyTTL = 72 * time.Hour

// ErrNoSessionKey 没有保存的会话（过期或从未登录），用户需要重新登录。
var ErrNoSessionKey = redis.Nil

// Session 用户最近一次登录的微信会话。把 openid 一起存下，播放、支付时不用再查一次用户表。
type Session struct {
	OpenID     string
	SessionKey string
}

// SessionKeyStore 保存每个用户最新的微信会话。找不到时 Get 返回 ErrNoSessionKey。
type SessionKeyStore interface {
	Save(ctx context.Context, userID string, s Session) error
	Get(ctx context.Context, userID string) (Session, error)
}

// RedisSessionKeys Redis 实现：hash dj:auth:session:<userId>（openid、session_key）。
type RedisSessionKeys struct{ rdb *redis.Client }

// NewRedisSessionKeys 创建 Redis 实现。
func NewRedisSessionKeys(rdb *redis.Client) *RedisSessionKeys { return &RedisSessionKeys{rdb: rdb} }

func (r *RedisSessionKeys) Save(ctx context.Context, userID string, s Session) error {
	k := redisx.Key("auth", "session", userID)
	_, err := r.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.HSet(ctx, k, "openid", s.OpenID, "session_key", s.SessionKey)
		p.Expire(ctx, k, SessionKeyTTL)
		return nil
	})
	return err
}

func (r *RedisSessionKeys) Get(ctx context.Context, userID string) (Session, error) {
	m, err := r.rdb.HGetAll(ctx, redisx.Key("auth", "session", userID)).Result()
	if err != nil {
		return Session{}, err
	}
	if m["session_key"] != "" {
		return Session{OpenID: m["openid"], SessionKey: m["session_key"]}, nil
	}
	// 兼容旧版：升级前登录的用户只存了 session_key（字符串 key），72 小时内自然过期。之后可删掉这段。
	sk, err := r.rdb.Get(ctx, redisx.Key("auth", "session_key", userID)).Result()
	if err != nil {
		return Session{}, err
	}
	return Session{SessionKey: sk}, nil
}

// MemorySessionKeys 进程内存实现（单元测试与 app.store=memory）。
type MemorySessionKeys struct {
	mu sync.Mutex
	m  map[string]Session
}

// NewMemorySessionKeys 创建内存实现。
func NewMemorySessionKeys() *MemorySessionKeys { return &MemorySessionKeys{m: map[string]Session{}} }

func (m *MemorySessionKeys) Save(_ context.Context, userID string, s Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.m[userID] = s
	return nil
}

func (m *MemorySessionKeys) Get(_ context.Context, userID string) (Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.m[userID]
	if !ok {
		return Session{}, ErrNoSessionKey
	}
	return s, nil
}
