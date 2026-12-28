package member

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"duanju/server/internal/httpx"
	"duanju/server/internal/module/auth"
	"duanju/server/internal/module/user"
)

// Users 读用户（user.Service 实现）。
type Users interface {
	Get(ctx context.Context, id string) (user.User, error)
}

// SessionKeys 读用户最新的微信会话（auth.SessionKeyStore 实现）。
type SessionKeys = auth.SessionReader

// Service 会员业务。
type Service struct {
	repo     Repo
	cashier  Cashier
	users    Users
	sessions SessionKeys
	now      func() time.Time
}

// NewService 创建会员业务。
func NewService(repo Repo, cashier Cashier, users Users, sessions SessionKeys) *Service {
	return &Service{repo: repo, cashier: cashier, users: users, sessions: sessions, now: time.Now}
}

// Status 会员状态。
func (s *Service) Status(ctx context.Context, userID string) (Membership, error) {
	return s.repo.Get(ctx, userID)
}

// ActiveUntil 会员有效时返回到期时间，否则返回零值（解锁判断用）。
func (s *Service) ActiveUntil(ctx context.Context, userID string) (time.Time, error) {
	m, err := s.repo.Get(ctx, userID)
	if err != nil || !m.Active(s.now()) {
		return time.Time{}, err
	}
	return m.ExpireAt, nil
}

func planByID(id string) (Plan, bool) {
	for _, p := range Plans {
		if p.ID == id {
			return p, true
		}
	}
	return Plan{}, false
}

func (s *Service) account(ctx context.Context, userID, ip string) (Account, error) {
	sess, err := auth.LoadSession(ctx, s.sessions, s.users, userID)
	if err != nil {
		return Account{}, err
	}
	return Account{UserID: userID, OpenID: sess.OpenID, SessionKey: sess.SessionKey, IP: ip}, nil
}

// CreateOrder 下单：记一条待支付订单，返回调起支付的参数和单号。
func (s *Service) CreateOrder(ctx context.Context, userID, ip, planID string) (string, PayParams, error) {
	p, ok := planByID(planID)
	if !ok {
		return "", PayParams{}, fmt.Errorf("%w: 没有这个会员套餐", httpx.ErrBadRequest)
	}
	a, err := s.account(ctx, userID, ip)
	if err != nil {
		return "", PayParams{}, err
	}
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", PayParams{}, err
	}
	no := "m" + s.now().Format("20060102150405") + hex.EncodeToString(b) // 23 位，满足 8–32 位
	params, err := s.cashier.Order(a, no, p)
	if err != nil {
		return "", PayParams{}, err
	}
	o := Order{ID: no, UserID: userID, PlanID: p.ID, Days: p.Days, PriceFen: p.PriceFen, Status: StatusPending, CreatedAt: s.now()}
	if err := s.repo.AddOrder(ctx, o); err != nil {
		return "", PayParams{}, err
	}
	return no, params, nil
}

// Confirm 确认支付并开通（幂等）。还没付款时返回 409。
// 先在我们这边开通，再告诉微信已发货；标记失败返回 503，客户端重试时不会重复加天数。
func (s *Service) Confirm(ctx context.Context, userID, ip, orderID string) (Membership, error) {
	o, err := s.repo.GetOrder(ctx, orderID)
	if errors.Is(err, ErrOrderNotFound) || (err == nil && o.UserID != userID) {
		return Membership{}, fmt.Errorf("%w: 订单不存在", httpx.ErrNotFound)
	}
	if err != nil {
		return Membership{}, err
	}
	u, err := s.users.Get(ctx, userID)
	if err != nil {
		return Membership{}, err
	}
	paid, delivered, err := s.cashier.Paid(ctx, Account{UserID: userID, OpenID: u.OpenID, IP: ip}, orderID)
	if err != nil {
		return Membership{}, fmt.Errorf("%w: 支付结果查询失败，请稍后再试（%v）", httpx.ErrServiceUnavailable, err)
	}
	if !paid {
		if o.Status == StatusDone {
			return s.repo.Get(ctx, userID)
		}
		return Membership{}, fmt.Errorf("%w: 支付结果确认中，请稍后再试", httpx.ErrConflict)
	}
	m, _, err := s.repo.Grant(ctx, orderID, func(old time.Time) time.Time {
		start := s.now()
		if old.After(start) {
			start = old // 续买：从当前到期时间往后加
		}
		return start.Add(time.Duration(o.Days) * 24 * time.Hour)
	})
	if err != nil {
		return Membership{}, err
	}
	if !delivered {
		if err := s.cashier.MarkDelivered(ctx, orderID); err != nil {
			return Membership{}, fmt.Errorf("%w: 会员已开通，确认发货失败，请稍后再试（%v）", httpx.ErrServiceUnavailable, err)
		}
	}
	return m, nil
}
