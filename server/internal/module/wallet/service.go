package wallet

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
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

// 充值档位（元）。泡泡 = 元 × 兑换比例。
var packYuan = []struct {
	yuan int64
	tag  string
}{{1, "尝鲜"}, {3, ""}, {6, "够看一部"}, {12, ""}, {30, ""}, {68, ""}} // 低门槛：1 元可看 20 集，6 元够解锁一整部（见 docs/product/pricing.md）

const (
	defaultTxnLimit = 20
	maxTxnLimit     = 50
)

// Service 钱包业务。
type Service struct {
	repo     Repo
	coins    Coins
	users    Users
	sessions SessionKeys
	ratio    int64 // 1 元 = ratio 泡泡
	now      func() time.Time
}

// NewService ratio 为代币兑换比例（必须与公众平台代币配置一致）。
func NewService(repo Repo, coins Coins, users Users, sessions SessionKeys, ratio int64) *Service {
	return &Service{repo: repo, coins: coins, users: users, sessions: sessions, ratio: ratio, now: time.Now}
}

// Packs 充值档位。
func (s *Service) Packs() []Pack {
	out := make([]Pack, len(packYuan))
	for i, p := range packYuan {
		out[i] = Pack{ID: "p" + strconv.FormatInt(p.yuan, 10), PriceFen: p.yuan * 100, Coins: p.yuan * s.ratio, Tag: p.tag}
	}
	return out
}

func (s *Service) account(ctx context.Context, userID, ip string) (Account, error) {
	sess, err := auth.LoadSession(ctx, s.sessions, s.users, userID)
	if err != nil {
		return Account{}, err
	}
	return Account{UserID: userID, OpenID: sess.OpenID, SessionKey: sess.SessionKey, IP: ip}, nil
}

// coinErr 把代币账户错误转成接口错误。
func coinErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrNotEnough):
		return fmt.Errorf("%w: 泡泡余额不足，请先充值", httpx.ErrPaymentRequired)
	case errors.Is(err, ErrSessionExpired):
		return fmt.Errorf("%w: 登录已过期，请重新进入", httpx.ErrUnauthorized)
	}
	return fmt.Errorf("%w: 支付服务暂时不可用，请稍后再试（%v）", httpx.ErrServiceUnavailable, err)
}

// Balance 当前余额。
func (s *Service) Balance(ctx context.Context, userID, ip string) (Balance, error) {
	a, err := s.account(ctx, userID, ip)
	if err != nil {
		return Balance{}, err
	}
	b, err := s.coins.Balance(ctx, a)
	return b, coinErr(err)
}

// CreateRecharge 生成充值参数，并记一条待到账的流水。返回单号。
func (s *Service) CreateRecharge(ctx context.Context, userID, ip, packID string) (string, RechargeParams, error) {
	var pack *Pack
	for _, p := range s.Packs() {
		if p.ID == packID {
			pack = &p
			break
		}
	}
	if pack == nil {
		return "", RechargeParams{}, fmt.Errorf("%w: 没有这个充值档位", httpx.ErrBadRequest)
	}
	a, err := s.account(ctx, userID, ip)
	if err != nil {
		return "", RechargeParams{}, err
	}
	no, err := s.newTradeNo()
	if err != nil {
		return "", RechargeParams{}, err
	}
	params, err := s.coins.Recharge(a, no, pack.Coins)
	if err != nil {
		return "", RechargeParams{}, err
	}
	txn := Txn{ID: no, UserID: userID, Kind: KindRecharge, Coins: pack.Coins, Title: fmt.Sprintf("充值 %d 泡泡", pack.Coins), Status: StatusPending, CreatedAt: s.now()}
	if err := s.repo.Add(ctx, txn); err != nil {
		return "", RechargeParams{}, err
	}
	return no, params, nil
}

// newTradeNo r + 时间 + 8 位随机，共 23 位，满足 outTradeNo 8–32 位的要求。
func (s *Service) newTradeNo() (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "r" + s.now().Format("20060102150405") + hex.EncodeToString(b), nil
}

// DevPay 开发桩：直接到账。真实支付下返回 404。
func (s *Service) DevPay(ctx context.Context, userID, ip, tradeNo string) (Balance, error) {
	t, err := s.repo.Get(ctx, tradeNo)
	if errors.Is(err, ErrTxnNotFound) || (err == nil && (t.UserID != userID || t.Kind != KindRecharge)) {
		return Balance{}, fmt.Errorf("%w: 订单不存在", httpx.ErrNotFound)
	}
	if err != nil {
		return Balance{}, err
	}
	a, err := s.account(ctx, userID, ip)
	if err != nil {
		return Balance{}, err
	}
	if t.Status != StatusDone {
		if err := s.coins.DevCredit(ctx, a, t.Coins); errors.Is(err, ErrDevOnly) {
			return Balance{}, fmt.Errorf("%w: 接口不存在", httpx.ErrNotFound)
		} else if err != nil {
			return Balance{}, err
		}
		if err := s.repo.MarkDone(ctx, tradeNo, s.now()); err != nil {
			return Balance{}, err
		}
	}
	b, err := s.coins.Balance(ctx, a)
	return b, coinErr(err)
}

// Spend 扣币并记流水，返回扣后总余额（拿不到时为 -1）。orderID 必须由业务确定性生成（同一件东西同一个单号），重复调用不会重复扣。
func (s *Service) Spend(ctx context.Context, userID, ip, orderID string, amount int64, title, productID string) (int64, error) {
	a, err := s.account(ctx, userID, ip)
	if err != nil {
		return -1, err
	}
	bal, err := s.coins.Pay(ctx, a, orderID, amount, productID, title)
	if err := coinErr(err); err != nil {
		return -1, err
	}
	return bal, s.repo.Add(ctx, Txn{ID: orderID, UserID: userID, Kind: KindUnlock, Coins: -amount, Title: title, Status: StatusDone, CreatedAt: s.now()})
}

// Txns 已完成的流水，游标为偏移量。
func (s *Service) Txns(ctx context.Context, userID, cursor string, limit int) ([]Txn, string, error) {
	off := 0
	if cursor != "" {
		n, err := strconv.Atoi(cursor)
		if err != nil || n < 0 {
			return nil, "", fmt.Errorf("%w: 分页参数无效，请刷新重试", httpx.ErrBadRequest)
		}
		off = n
	}
	if limit <= 0 {
		limit = defaultTxnLimit
	}
	limit = min(limit, maxTxnLimit)
	list, err := s.repo.ListDone(ctx, userID, off, limit+1)
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(list) > limit {
		list, next = list[:limit], strconv.Itoa(off+limit)
	}
	return list, next, nil
}
