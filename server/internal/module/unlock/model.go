// Package unlock 播放与解锁：判断哪一集能看，生成播放器需要的加密解锁数据。规格见 docs/specs/0004-playback-and-unlock.md。
package unlock

import "time"

// 解锁来源。
const (
	SourceCoin = "coin" // 泡泡购买（M5）
	SourceVIP  = "vip"  // 会员（M7）
	SourceAd   = "ad"   // 激励广告
	SourceGift = "gift" // 运营赠送
)

// Record 一条解锁记录：某用户解锁了某部剧的某一集。同一用户同一集只有一条。
type Record struct {
	UserID    string
	DramaID   string
	SerialNo  int
	Source    string
	CreatedAt time.Time
}

// Ticket 播放票据。
type Ticket struct {
	MediaDramaID  string
	SrcAppID      string
	SerialNo      int // 0 表示从上次看到的集继续
	LockData      string
	FreeEpisodes  int
	TotalEpisodes int
	Price         int64
	ExpireAt      time.Time
}

// Access 单集判断结果。
type Access struct {
	SerialNo int
	CanPlay  bool
	LockData string
	Price    int64
	Balance  *int64 // 解锁扣费后的总余额；只有本次扣了泡泡且拿到余额时才有
}
