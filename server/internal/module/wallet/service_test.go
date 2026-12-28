package wallet

import (
	"context"
	"errors"
	"testing"
	"time"

	"duanju/server/internal/httpx"
	"duanju/server/internal/module/auth"
	"duanju/server/internal/module/user"
)

type users struct{}

func (users) Get(_ context.Context, id string) (user.User, error) {
	return user.User{ID: id, OpenID: "o_" + id}, nil
}

type sessions map[string]string

// 只有 session_key、没有 openid：走旧版会话的兼容路径（openid 从用户表取）
func (s sessions) Get(_ context.Context, id string) (auth.Session, error) {
	return auth.Session{SessionKey: s[id]}, nil
}

func newSvc() *Service {
	s := NewService(NewMemoryRepo(), NewDevCoins(), users{}, sessions{"u1": "sk", "u2": "sk"}, 100)
	base := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	n := 0
	s.now = func() time.Time { n++; return base.Add(time.Duration(n) * time.Second) }
	return s
}

func TestPacks(t *testing.T) {
	p := newSvc().Packs()
	if len(p) != 6 || p[0].ID != "p1" || p[0].PriceFen != 100 || p[0].Coins != 100 || p[2].Tag != "够看一部" {
		t.Fatalf("档位 %+v", p)
	}
}

func TestRechargeSpendAndTxns(t *testing.T) {
	ctx := context.Background()
	s := newSvc()
	no, params, err := s.CreateRecharge(ctx, "u1", "", "p12")
	if err != nil || !params.DevPay || len(no) < 8 || len(no) > 32 {
		t.Fatalf("下单 %q %+v %v", no, params, err)
	}
	if _, err := s.DevPay(ctx, "u2", "", no); !errors.Is(err, httpx.ErrNotFound) {
		t.Errorf("别人的订单应 404，得到 %v", err)
	}
	if list, _, _ := s.Txns(ctx, "u1", "", 0); len(list) != 0 {
		t.Errorf("未到账的充值不应出现在流水里 %+v", list)
	}
	if b, err := s.DevPay(ctx, "u1", "", no); err != nil || b.Balance != 1200 {
		t.Fatalf("到账 %+v %v", b, err)
	}
	for i := range 3 {
		if _, err := s.Spend(ctx, "u1", "", "ul"+string(rune('a'+i)), 100, "解锁", "d01"); err != nil {
			t.Fatal(err)
		}
	}
	if bal, err := s.Spend(ctx, "u1", "", "big", 5000, "解锁", "d01"); !errors.Is(err, httpx.ErrPaymentRequired) || bal != -1 {
		t.Errorf("余额不足应 402，得到 %v", err)
	}
	page, next, err := s.Txns(ctx, "u1", "", 3)
	if err != nil || len(page) != 3 || next != "3" || page[0].ID != "ulc" {
		t.Fatalf("第一页 %+v %q %v", page, next, err)
	}
	page, next, _ = s.Txns(ctx, "u1", next, 3)
	if len(page) != 1 || next != "" || page[0].Kind != KindRecharge {
		t.Fatalf("第二页 %+v %q", page, next)
	}
	if _, _, err := s.Txns(ctx, "u1", "x", 3); !errors.Is(err, httpx.ErrBadRequest) {
		t.Errorf("无效游标应 400，得到 %v", err)
	}
}

func TestNoSessionKey(t *testing.T) {
	if _, err := newSvc().Balance(context.Background(), "u3", ""); !errors.Is(err, httpx.ErrUnauthorized) {
		t.Errorf("没有 session_key 应 401，得到 %v", err)
	}
}
