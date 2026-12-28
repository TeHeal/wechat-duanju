package auth

import (
	"context"
	"errors"
	"fmt"

	"duanju/server/internal/httpx"
	"duanju/server/internal/module/user"
	"duanju/server/internal/platform/wechat"
)

// UserLogin 登录时需要的用户能力（由 user 模块的 Service 实现）。
type UserLogin interface {
	LoginByOpenID(ctx context.Context, openID, unionID string) (user.User, error)
}

// Service 登录业务。
type Service struct {
	wx       wechat.Authenticator
	users    UserLogin
	sessions SessionKeyStore
	signer   *Signer
}

// NewService 创建登录业务。
func NewService(wx wechat.Authenticator, users UserLogin, sessions SessionKeyStore, signer *Signer) *Service {
	return &Service{wx: wx, users: users, sessions: sessions, signer: signer}
}

// Result 登录结果。
type Result struct {
	Token     string
	ExpiresIn int
	User      user.User
}

// Login 用 wx.login 的 code 登录。
func (s *Service) Login(ctx context.Context, code string) (Result, error) {
	if code == "" {
		return Result{}, fmt.Errorf("%w: 缺少登录凭证", httpx.ErrBadRequest)
	}
	sess, err := s.wx.Code2Session(ctx, code)
	switch {
	case errors.Is(err, wechat.ErrInvalidCode):
		return Result{}, fmt.Errorf("%w: 登录凭证已失效，请重试: %w", httpx.ErrUnauthorized, err)
	case err != nil:
		return Result{}, fmt.Errorf("%w: 微信登录暂时不可用，请稍后再试: %w", httpx.ErrServiceUnavailable, err)
	}
	u, err := s.users.LoginByOpenID(ctx, sess.OpenID, sess.UnionID)
	if err != nil {
		return Result{}, err
	}
	if err := s.sessions.Save(ctx, u.ID, Session{OpenID: u.OpenID, SessionKey: sess.SessionKey}); err != nil {
		return Result{}, err
	}
	token, err := s.signer.Sign(u.ID)
	if err != nil {
		return Result{}, err
	}
	return Result{Token: token, ExpiresIn: int(s.signer.TTL().Seconds()), User: u}, nil
}
