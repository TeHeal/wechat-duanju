package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"duanju/server/internal/httpx"
	"duanju/server/internal/module/user"
	"duanju/server/internal/platform/wechat"
)

type fakeWx struct {
	err error
}

func (f fakeWx) Code2Session(_ context.Context, code string) (wechat.Session, error) {
	if f.err != nil {
		return wechat.Session{}, f.err
	}
	return wechat.Session{OpenID: "o_" + code[:1], SessionKey: "sk_" + code}, nil
}

func newSvc(wx wechat.Authenticator) (*Service, *MemorySessionKeys, *Signer) {
	users := user.NewService(user.NewMemoryRepo(), "http://x/files/avatars/")
	keys := NewMemorySessionKeys()
	signer := NewSigner("test-secret-test-secret-test-secret", time.Hour)
	return NewService(wx, users, keys, signer), keys, signer
}

func TestLoginSameOpenIDSameUser(t *testing.T) {
	svc, keys, signer := newSvc(fakeWx{})
	r1, err := svc.Login(context.Background(), "a1")
	if err != nil {
		t.Fatal(err)
	}
	r2, err := svc.Login(context.Background(), "a2") // 同一个 openid（o_a）
	if err != nil {
		t.Fatal(err)
	}
	if r1.User.ID != r2.User.ID {
		t.Fatalf("同一 openid 应得到同一用户：%s / %s", r1.User.ID, r2.User.ID)
	}
	if uid, err := signer.Verify(r2.Token); err != nil || uid != r1.User.ID {
		t.Fatalf("令牌校验失败：%v %s", err, uid)
	}
	if k, _ := keys.Get(context.Background(), r1.User.ID); k.SessionKey != "sk_a2" || k.OpenID == "" {
		t.Errorf("会话应更新为最新一次登录的，并带上 openid，得到 %+v", k)
	}
	if r1.ExpiresIn != 3600 {
		t.Errorf("expiresIn = %d", r1.ExpiresIn)
	}
}

func TestLoginErrors(t *testing.T) {
	cases := []struct {
		name string
		wx   wechat.Authenticator
		code string
		want error
	}{
		{"空 code", fakeWx{}, "", httpx.ErrBadRequest},
		{"code 无效", fakeWx{err: wechat.ErrInvalidCode}, "x", httpx.ErrUnauthorized},
		{"微信不可用", fakeWx{err: wechat.ErrUnavailable}, "x", httpx.ErrServiceUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, _, _ := newSvc(tc.wx)
			if _, err := svc.Login(context.Background(), tc.code); !errors.Is(err, tc.want) {
				t.Fatalf("错误 %v，想要 %v", err, tc.want)
			}
		})
	}
}

func TestSignerExpiryAndTamper(t *testing.T) {
	s := NewSigner("k1-k1-k1-k1-k1-k1-k1-k1-k1-k1-k1-k1", time.Minute)
	tok, _ := s.Sign("u1")
	s.now = func() time.Time { return time.Now().Add(2 * time.Minute) }
	if _, err := s.Verify(tok); err == nil {
		t.Error("过期令牌应被拒绝")
	}
	other := NewSigner("k2-k2-k2-k2-k2-k2-k2-k2-k2-k2-k2-k2", time.Minute)
	tok2, _ := other.Sign("u1")
	if _, err := NewSigner("k1-k1-k1-k1-k1-k1-k1-k1-k1-k1-k1-k1", time.Minute).Verify(tok2); err == nil {
		t.Error("其他密钥签的令牌应被拒绝")
	}
}
