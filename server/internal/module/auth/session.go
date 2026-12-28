package auth

import (
	"context"
	"errors"
	"fmt"

	"duanju/server/internal/httpx"
	"duanju/server/internal/module/user"
)

// SessionReader 读用户最新的微信会话（SessionKeyStore 实现）。
type SessionReader interface {
	Get(ctx context.Context, userID string) (Session, error)
}

// UserReader 读用户（user.Service 实现）；只在旧版会话缺 openid 时用到。
type UserReader interface {
	Get(ctx context.Context, id string) (user.User, error)
}

// LoadSession 取用户的 openid 和 session_key（播放器加密、虚拟支付用）。
// 会话不存在或已过期时返回 401，前端会重新登录。
func LoadSession(ctx context.Context, sessions SessionReader, users UserReader, userID string) (Session, error) {
	s, err := sessions.Get(ctx, userID)
	if errors.Is(err, ErrNoSessionKey) || (err == nil && s.SessionKey == "") {
		return Session{}, fmt.Errorf("%w: 登录已过期，请重新进入", httpx.ErrUnauthorized)
	}
	if err != nil {
		return Session{}, err
	}
	if s.OpenID == "" { // 旧版会话只有 session_key
		u, err := users.Get(ctx, userID)
		if err != nil {
			return Session{}, err
		}
		s.OpenID = u.OpenID
	}
	return s, nil
}
