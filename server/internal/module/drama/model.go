// Package drama 剧目目录：剧场、排行、搜索、详情、推荐流。规格见 docs/specs/0003-dramas-and-feed.md。
package drama

import (
	"errors"
	"time"
)

// Drama 剧目。Cover、Preview 可以是完整地址，也可以是相对于文件服务的路径（如 covers/d01.svg）。
type Drama struct {
	ID            string
	Title         string
	Cover         string
	Description   string
	Category      string
	Tags          []string
	Status        string // ongoing / finished
	TotalEpisodes int
	FreeEpisodes  int
	Price         int64 // 每集泡泡
	Heat          int64
	PublishedAt   time.Time
	MediaDramaID  string
	SrcAppID      string
	Preview       string
	Episodes      []Episode
	// Hidden 不对用户展示：媒资里审核中、审核失败或被下架的剧（同步时设置）
	Hidden bool
}

// Episode 一集。No 从 1 开始，等于播放器的 serialNo。
type Episode struct {
	No          int
	DurationSec int
}

// 剧目状态。
const (
	StatusOngoing  = "ongoing"
	StatusFinished = "finished"
)

// Category 分类。
type Category struct {
	Key  string
	Name string
}

// Categories 全部分类（展示顺序）。剧目的 Category 必须是其中之一。
var Categories = []Category{
	{"sweet", "甜宠"},
	{"comeback", "逆袭"},
	{"costume", "古装"},
	{"urban", "都市"},
	{"suspense", "悬疑"},
	{"family", "萌宝家庭"},
	{"fantasy", "玄幻"},
}

// ErrNotFound 数据层找不到剧目。
var ErrNotFound = errors.New("drama: not found")
