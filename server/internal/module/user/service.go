package user

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"duanju/server/internal/httpx"
)

// Repo 用户数据的读写，Dgraph 实现见 data.go，内存实现见 data_memory.go。
type Repo interface {
	// LoginByOpenID 按 openid 找到用户并更新最后登录时间；不存在则用 newID 创建。并发调用只会创建一个用户。
	LoginByOpenID(ctx context.Context, openID, unionID, newID string, now time.Time) (User, error)
	Get(ctx context.Context, id string) (User, error)
	UpdateProfile(ctx context.Context, id string, p ProfilePatch) (User, error)
}

// Service 用户业务。
type Service struct {
	repo         Repo
	avatarPrefix string
	now          func() time.Time
}

// NewService avatarPrefix 为允许的头像地址前缀（本服务上传得到的地址）。
func NewService(repo Repo, avatarPrefix string) *Service {
	return &Service{repo: repo, avatarPrefix: avatarPrefix, now: time.Now}
}

// LoginByOpenID 登录时建档或更新最后登录时间。
func (s *Service) LoginByOpenID(ctx context.Context, openID, unionID string) (User, error) {
	if openID == "" {
		return User{}, errors.New("user: openid 为空")
	}
	return s.repo.LoginByOpenID(ctx, openID, unionID, "u_"+strings.ReplaceAll(uuid.NewString(), "-", ""), s.now())
}

// Get 读取用户资料。
func (s *Service) Get(ctx context.Context, id string) (User, error) {
	u, err := s.repo.Get(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return User{}, fmt.Errorf("%w: 用户不存在，请重新打开小程序", httpx.ErrUnauthorized)
	}
	return u, err
}

// MaxNicknameLen 昵称最多字数。
const MaxNicknameLen = 20

// UpdateProfile 修改头像昵称。
func (s *Service) UpdateProfile(ctx context.Context, id string, p ProfilePatch) (User, error) {
	if p.Nickname != nil {
		n := strings.TrimSpace(*p.Nickname)
		if n == "" {
			return User{}, fmt.Errorf("%w: 昵称不能为空", httpx.ErrBadRequest)
		}
		if utf8.RuneCountInString(n) > MaxNicknameLen {
			return User{}, fmt.Errorf("%w: 昵称最多 %d 个字", httpx.ErrBadRequest, MaxNicknameLen)
		}
		p.Nickname = &n
	}
	if p.AvatarURL != nil && !strings.HasPrefix(*p.AvatarURL, s.avatarPrefix) {
		return User{}, fmt.Errorf("%w: 头像地址无效，请重新选择头像", httpx.ErrBadRequest)
	}
	if p.Nickname == nil && p.AvatarURL == nil {
		return s.Get(ctx, id)
	}
	u, err := s.repo.UpdateProfile(ctx, id, p)
	if errors.Is(err, ErrNotFound) {
		return User{}, fmt.Errorf("%w: 用户不存在，请重新打开小程序", httpx.ErrUnauthorized)
	}
	return u, err
}
