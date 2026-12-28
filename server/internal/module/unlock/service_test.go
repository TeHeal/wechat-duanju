package unlock

import (
	"context"
	"errors"
	"testing"
	"time"

	"duanju/server/internal/httpx"
	"duanju/server/internal/module/auth"
	"duanju/server/internal/module/drama"
	"duanju/server/internal/module/user"
	"duanju/server/internal/platform/wechat"
)

type fakeDramas map[string]*drama.Drama

func (f fakeDramas) Get(_ context.Context, id string) (drama.Card, error) {
	d, ok := f[id]
	if !ok {
		return drama.Card{}, httpx.ErrNotFound
	}
	return drama.Card{Drama: d}, nil
}

type fakeSpender struct {
	balance int64
	orders  map[string]int
}

func (f *fakeSpender) Spend(_ context.Context, _, _, orderID string, amount int64, _, _ string) (int64, error) {
	if f.orders == nil {
		f.orders = map[string]int{}
	}
	f.orders[orderID]++
	if f.orders[orderID] > 1 {
		return -1, nil // 同一单号：已扣过
	}
	if f.balance < amount {
		delete(f.orders, orderID)
		return -1, httpx.ErrPaymentRequired
	}
	f.balance -= amount
	return f.balance, nil
}

type fakeUsers struct{}

func (fakeUsers) Get(_ context.Context, id string) (user.User, error) {
	return user.User{ID: id, OpenID: "openid-" + id}, nil
}

const sessionKey = "c2Vzc2lvbmtleTEyMzQ1Ng=="

func newSvc(t *testing.T) (*Service, *auth.MemorySessionKeys) {
	t.Helper()
	keys := auth.NewMemorySessionKeys()
	_ = keys.Save(context.Background(), "u1", auth.Session{OpenID: "openid-u1", SessionKey: sessionKey})
	dramas := fakeDramas{
		"d1": {ID: "d1", MediaDramaID: "100001", TotalEpisodes: 6, FreeEpisodes: 2, Price: 30},
		"d2": {ID: "d2", TotalEpisodes: 10},
	}
	s := NewService(NewMemoryRepo(), &fakeSpender{}, dramas, fakeUsers{}, keys, wechat.LockKeyString, "wxself")
	s.now = func() time.Time { return time.Unix(1_800_000_000, 0) }
	return s, keys
}

func decrypt(t *testing.T, data string) wechat.LockData {
	t.Helper()
	key, _ := wechat.LockKey(sessionKey, wechat.LockKeyString)
	d, err := wechat.DecryptLockData(data, key)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestTicket(t *testing.T) {
	s, _ := newSvc(t)
	ctx := context.Background()
	tk, err := s.Ticket(ctx, "u1", "d1", 1)
	if err != nil {
		t.Fatal(err)
	}
	if tk.MediaDramaID != "100001" || tk.SrcAppID != "wxself" || tk.FreeEpisodes != 2 || tk.Price != 30 {
		t.Fatalf("票据 %+v", tk)
	}
	d := decrypt(t, tk.LockData)
	if d.OpenID != "openid-u1" || d.DramaID != "100001" || d.SrcAppID != "wxself" || d.DataExpireAt != 1_800_000_000+7200 {
		t.Fatalf("明文 %+v", d)
	}
	want := []wechat.SerialItem{{Start: 1, End: 2, Status: 1}, {Start: 3, End: 6, Status: 2}}
	if len(d.SerialList) != 2 || d.SerialList[0] != want[0] || d.SerialList[1] != want[1] {
		t.Fatalf("解锁区间 %v", d.SerialList)
	}

	if _, err := s.Ticket(ctx, "u1", "d2", 1); !errors.Is(err, httpx.ErrConflict) {
		t.Errorf("没有媒资 ID 应 409，得到 %v", err)
	}
	if _, err := s.Ticket(ctx, "u1", "d1", 7); !errors.Is(err, httpx.ErrBadRequest) {
		t.Errorf("超出集数应 400，得到 %v", err)
	}
	if _, err := s.Ticket(ctx, "nobody", "d1", 0); !errors.Is(err, httpx.ErrUnauthorized) {
		t.Errorf("没有 session_key 应 401，得到 %v", err)
	}
}

func TestCheckAndGrant(t *testing.T) {
	s, _ := newSvc(t)
	ctx := context.Background()
	a, err := s.Check(ctx, "u1", "d1", 2)
	if err != nil || !a.CanPlay {
		t.Fatalf("免费集应能看：%+v %v", a, err)
	}
	a, _ = s.Check(ctx, "u1", "d1", 4)
	if a.CanPlay || a.Price != 30 {
		t.Fatalf("付费集未解锁不能看：%+v", a)
	}
	if err := s.Grant(ctx, "u1", "d1", 4, SourceCoin); err != nil {
		t.Fatal(err)
	}
	_ = s.Grant(ctx, "u1", "d1", 4, SourceCoin) // 幂等
	a, _ = s.Check(ctx, "u1", "d1", 4)
	if !a.CanPlay {
		t.Fatal("解锁后应能看")
	}
	got := decrypt(t, a.LockData).SerialList
	si := func(a, b, st int) wechat.SerialItem { return wechat.SerialItem{Start: a, End: b, Status: st} }
	want := []wechat.SerialItem{si(1, 2, 1), si(3, 3, 2), si(4, 4, 1), si(5, 6, 2)}
	for i := range want {
		if i >= len(got) || got[i] != want[i] {
			t.Fatalf("解锁区间 %v，期望 %v", got, want)
		}
	}
	if _, err := s.Check(ctx, "u1", "d1", 0); !errors.Is(err, httpx.ErrBadRequest) {
		t.Errorf("第 0 集应 400，得到 %v", err)
	}
}

func TestBuy(t *testing.T) {
	s, _ := newSvc(t)
	sp := s.spender.(*fakeSpender)
	ctx := context.Background()
	if _, err := s.Buy(ctx, "u1", "ip", "d1", 3); !errors.Is(err, httpx.ErrPaymentRequired) {
		t.Fatalf("余额不足应 402，得到 %v", err)
	}
	sp.balance = 100
	a, err := s.Buy(ctx, "u1", "ip", "d1", 3)
	if err != nil || !a.CanPlay || sp.balance != 70 {
		t.Fatalf("解锁后应能看并扣 30：%+v %v 余额 %d", a, err, sp.balance)
	}
	if a.Balance == nil || *a.Balance != 70 {
		t.Errorf("扣费后应带回余额 70，得到 %v", a.Balance)
	}
	a, _ = s.Buy(ctx, "u1", "ip", "d1", 3)
	if !a.CanPlay || sp.balance != 70 || a.Balance != nil {
		t.Fatalf("已解锁不应再扣、也不带余额：余额 %d %v", sp.balance, a.Balance)
	}
	if _, err := s.Buy(ctx, "u1", "ip", "d1", 1); err != nil || sp.balance != 70 {
		t.Fatalf("免费集不应扣币：%v %d", err, sp.balance)
	}
	if unlockOrderID("u1", "d1", 3) != unlockOrderID("u1", "d1", 3) || len(unlockOrderID("u1", "d1", 3)) != 32 {
		t.Error("扣币单号应确定且 32 位")
	}
}

type fakeMembers map[string]time.Time

func (f fakeMembers) ActiveUntil(_ context.Context, userID string) (time.Time, error) {
	return f[userID], nil
}

func TestMemberCanPlayAll(t *testing.T) {
	s, _ := newSvc(t)
	ctx := context.Background()
	until := s.now().Add(time.Hour) // 会员 1 小时后到期，早于加密数据默认的 2 小时
	s.UseMembers(fakeMembers{"u1": until})
	a, err := s.Check(ctx, "u1", "d1", 6)
	if err != nil || !a.CanPlay {
		t.Fatalf("会员应能看付费集 %+v %v", a, err)
	}
	d := decrypt(t, a.LockData)
	if len(d.SerialList) != 1 || d.SerialList[0] != (wechat.SerialItem{Start: 1, End: 6, Status: 1}) {
		t.Fatalf("会员应全部解锁 %v", d.SerialList)
	}
	if d.DataExpireAt != until.Unix() {
		t.Errorf("加密数据不能晚于会员到期：%d，想要 %d", d.DataExpireAt, until.Unix())
	}
	spender := s.spender.(*fakeSpender)
	if _, err := s.Buy(ctx, "u1", "", "d1", 6); err != nil || len(spender.orders) != 0 {
		t.Errorf("会员不应扣币 %v %v", err, spender.orders)
	}
}
