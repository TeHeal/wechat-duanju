// Package follow 追剧与观看历史。规格见 docs/specs/0006-follow-and-history.md。
package follow

import "time"

// Follow 一条追剧。SeenEpisodes 是追剧时这部剧的总集数（没看过时用它判断"有更新"）。
type Follow struct {
	UserID       string
	DramaID      string
	SeenEpisodes int
	CreatedAt    time.Time
}

// Watch 一部剧的观看记录（每个用户每部剧一条，只保留最新）。SeenEpisodes 是看时这部剧的总集数。
type Watch struct {
	UserID       string
	DramaID      string
	SerialNo     int
	SeenEpisodes int
	WatchedAt    time.Time
}

// 列表上限。
const (
	MaxHistory = 100 // 最近观看最多保留的剧数
	MaxFollows = 500 // 追剧最多数量
)
