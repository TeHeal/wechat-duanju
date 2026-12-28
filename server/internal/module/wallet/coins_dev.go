package wallet

import (
	"context"
	"sync"
)

// DevCoins 开发桩代币账户：余额存在进程内存（debug 且没有配置支付密钥时使用，发布模式禁止）。
type DevCoins struct {
	mu   sync.Mutex
	bal  map[string]int64 // openid → 余额
	paid map[string]bool  // 已处理的扣币单号（幂等）
}

// NewDevCoins 创建开发桩。
func NewDevCoins() *DevCoins { return &DevCoins{bal: map[string]int64{}, paid: map[string]bool{}} }

func (d *DevCoins) Balance(_ context.Context, a Account) (Balance, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return Balance{Balance: d.bal[a.OpenID]}, nil
}

func (d *DevCoins) Pay(_ context.Context, a Account, orderID string, amount int64, _, _ string) (int64, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.paid[orderID] {
		return -1, nil // 和微信一致：重复单号按成功处理，不返回余额
	}
	if d.bal[a.OpenID] < amount {
		return -1, ErrNotEnough
	}
	d.bal[a.OpenID] -= amount
	d.paid[orderID] = true
	return d.bal[a.OpenID], nil
}

func (d *DevCoins) Recharge(Account, string, int64) (RechargeParams, error) {
	return RechargeParams{Mode: "short_series_coin", DevPay: true}, nil
}

func (d *DevCoins) DevCredit(_ context.Context, a Account, coins int64) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.bal[a.OpenID] += coins
	return nil
}
