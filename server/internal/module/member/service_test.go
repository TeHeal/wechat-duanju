package member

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

type sessions struct{}

func (sessions) Get(context.Context, string) (auth.Session, error) {
	return auth.Session{OpenID: "o1", SessionKey: "sk"}, nil
}

// fakeCashier 按单号记录支付状态：paid 已付款、delivered 微信侧已发货。
type fakeCashier struct {
	paid, delivered map[string]bool
	marks           int
	markErr         error
}

func (f *fakeCashier) Order(Account, string, Plan) (PayParams, error) {
	return PayParams{Mode: "short_series_goods"}, nil
}

func (f *fakeCashier) Paid(_ context.Context, _ Account, no string) (bool, bool, error) {
	return f.paid[no], f.delivered[no], nil
}

func (f *fakeCashier) MarkDelivered(_ context.Context, no string) error {
	if f.markErr != nil {
		return f.markErr
	}
	f.marks++
	f.delivered[no] = true
	return nil
}

var base = time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)

func newSvc() (*Service, *fakeCashier) {
	c := &fakeCashier{paid: map[string]bool{}, delivered: map[string]bool{}}
	s := NewService(NewMemoryRepo(), c, users{}, sessions{})
	s.now = func() time.Time { return base }
	return s, c
}

func TestBuyAndRenew(t *testing.T) {
	ctx := context.Background()
	s, c := newSvc()
	no, _, err := s.CreateOrder(ctx, "u1", "", "vip_30d")
	if err != nil || len(no) < 8 || len(no) > 32 {
		t.Fatalf("下单 %q %v", no, err)
	}
	if _, err := s.Confirm(ctx, "u1", "", no); !errors.Is(err, httpx.ErrConflict) {
		t.Fatalf("没付款应 409，得到 %v", err)
	}
	if _, err := s.Confirm(ctx, "u2", "", no); !errors.Is(err, httpx.ErrNotFound) {
		t.Errorf("别人的订单应 404，得到 %v", err)
	}
	c.paid[no] = true
	c.markErr = errors.New("网络")
	if _, err := s.Confirm(ctx, "u1", "", no); !errors.Is(err, httpx.ErrServiceUnavailable) {
		t.Fatalf("标记发货失败应 503，得到 %v", err)
	}
	c.markErr = nil
	m, err := s.Confirm(ctx, "u1", "", no)
	want := base.Add(30 * 24 * time.Hour)
	if err != nil || !m.ExpireAt.Equal(want) || c.marks != 1 {
		t.Fatalf("开通 %+v %v，标记发货 %d 次", m, err, c.marks)
	}
	if m, _ := s.Confirm(ctx, "u1", "", no); !m.ExpireAt.Equal(want) || c.marks != 1 {
		t.Fatalf("重复确认不应重复加天数、不应重复标记 %+v %d", m, c.marks)
	}

	// 续买：从当前到期时间往后加
	no2, _, _ := s.CreateOrder(ctx, "u1", "", "vip_7d")
	c.paid[no2], c.delivered[no2] = true, true // 推送已发货
	if m, err := s.Confirm(ctx, "u1", "", no2); err != nil || !m.ExpireAt.Equal(want.Add(7*24*time.Hour)) || c.marks != 1 {
		t.Fatalf("续买 %+v %v %d", m, err, c.marks)
	}
	if until, _ := s.ActiveUntil(ctx, "u1"); !until.Equal(want.Add(7 * 24 * time.Hour)) {
		t.Errorf("有效期 %v", until)
	}

	// 过期后再买：从现在算
	s.now = func() time.Time { return base.Add(400 * 24 * time.Hour) }
	if until, _ := s.ActiveUntil(ctx, "u1"); !until.IsZero() {
		t.Errorf("过期后不再有效 %v", until)
	}
	no3, _, _ := s.CreateOrder(ctx, "u1", "", "vip_7d")
	c.paid[no3] = true
	if m, _ := s.Confirm(ctx, "u1", "", no3); !m.ExpireAt.Equal(s.now().Add(7 * 24 * time.Hour)) {
		t.Errorf("过期后续买应从现在算 %v", m.ExpireAt)
	}
	if _, _, err := s.CreateOrder(ctx, "u1", "", "vip_1d"); !errors.Is(err, httpx.ErrBadRequest) {
		t.Errorf("不存在的套餐 400，得到 %v", err)
	}
}
