package drama

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"duanju/server/internal/httpx"
)

// 列表页签。
const (
	TabFeatured = "featured"
	TabRanking  = "ranking"
	TabNew      = "new"
	TabFinished = "finished"
)

// 封面角标。
const (
	BadgeNone     = "none"
	BadgeNew      = "new"
	BadgeHot      = "hot"
	BadgeFinished = "finished"
)

const (
	defaultLimit = 20
	maxLimit     = 50
	newDays      = 14 // 上架 14 天内算新剧
	hotTop       = 3  // 热度前 3 标"热"
	freshDays    = 30 // 精选里 30 天内的新剧有加权
	bannerCount  = 5
)

// Card 列表里的一部剧（附带角标）。
type Card struct {
	Drama *Drama
	Badge string
}

// Page 一页结果；NextCursor 为空表示没有更多。
type Page struct {
	Items      []Card
	NextCursor string
}

// Service 剧目业务。
type Service struct {
	cat *Catalog
	now func() time.Time
}

// NewService 创建剧目业务。
func NewService(cat *Catalog) *Service { return &Service{cat: cat, now: time.Now} }

func (s *Service) ageDays(d *Drama) float64 { return s.now().Sub(d.PublishedAt).Hours() / 24 }

// badges 给每部剧算角标：新剧 > 热门 > 完结。
func (s *Service) card(d *Drama, hot map[string]bool) Card {
	switch {
	case s.ageDays(d) <= newDays:
		return Card{d, BadgeNew}
	case hot[d.ID]:
		return Card{d, BadgeHot}
	case d.Status == StatusFinished:
		return Card{d, BadgeFinished}
	default:
		return Card{d, BadgeNone}
	}
}

func hotSet(all []Drama) map[string]bool {
	hot := map[string]bool{}
	for i := 0; i < len(all) && i < hotTop; i++ { // all 已按热度降序
		hot[all[i].ID] = true
	}
	return hot
}

// featuredScore 精选排序：热度 × 新鲜度加权。
func (s *Service) featuredScore(d *Drama) float64 {
	bonus := (freshDays - s.ageDays(d)) / freshDays
	if bonus < 0 {
		bonus = 0
	}
	return float64(d.Heat) * (1 + bonus)
}

func (s *Service) sorted(all []Drama, tab, category string) ([]*Drama, error) {
	list := make([]*Drama, 0, len(all))
	for i := range all {
		d := &all[i]
		if category != "" && d.Category != category {
			continue
		}
		if tab == TabFinished && d.Status != StatusFinished {
			continue
		}
		list = append(list, d)
	}
	switch tab {
	case "", TabFeatured:
		sort.SliceStable(list, func(i, j int) bool { return s.featuredScore(list[i]) > s.featuredScore(list[j]) })
	case TabRanking, TabFinished: // 已按热度降序
	case TabNew:
		sort.SliceStable(list, func(i, j int) bool { return list[i].PublishedAt.After(list[j].PublishedAt) })
	default:
		return nil, fmt.Errorf("%w: 不认识的页签 %q", httpx.ErrBadRequest, tab)
	}
	return list, nil
}

// paginate 用偏移量作为游标。
func paginate[T any](items []T, cursor string, limit int) ([]T, string, error) {
	off := 0
	if cursor != "" {
		n, err := strconv.Atoi(cursor)
		if err != nil || n < 0 {
			return nil, "", fmt.Errorf("%w: 分页参数无效，请刷新重试", httpx.ErrBadRequest)
		}
		off = n
	}
	if limit <= 0 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	if off >= len(items) {
		return []T{}, "", nil
	}
	end := min(off+limit, len(items))
	next := ""
	if end < len(items) {
		next = strconv.Itoa(end)
	}
	return items[off:end], next, nil
}

func (s *Service) toPage(all []Drama, list []*Drama, cursor string, limit int) (Page, error) {
	items, next, err := paginate(list, cursor, limit)
	if err != nil {
		return Page{}, err
	}
	hot := hotSet(all)
	cards := make([]Card, len(items))
	for i, d := range items {
		cards[i] = s.card(d, hot)
	}
	return Page{Items: cards, NextCursor: next}, nil
}

// List 剧场列表。
func (s *Service) List(ctx context.Context, tab, category, cursor string, limit int) (Page, error) {
	all, _, err := s.cat.snapshot(ctx)
	if err != nil {
		return Page{}, err
	}
	list, err := s.sorted(all, tab, category)
	if err != nil {
		return Page{}, err
	}
	return s.toPage(all, list, cursor, limit)
}

// Search 按剧名、标签、分类名搜索：剧名命中排在前面，同级按热度。
func (s *Service) Search(ctx context.Context, q, cursor string, limit int) (Page, error) {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return Page{Items: []Card{}}, nil
	}
	all, _, err := s.cat.snapshot(ctx)
	if err != nil {
		return Page{}, err
	}
	catName := map[string]string{}
	for _, c := range Categories {
		catName[c.Key] = c.Name
	}
	type hit struct {
		d     *Drama
		score int
	}
	var hits []hit
	for i := range all {
		d := &all[i]
		score := 0
		if strings.Contains(strings.ToLower(d.Title), q) {
			score = 2
		} else if strings.Contains(catName[d.Category], q) {
			score = 1
		} else {
			for _, t := range d.Tags {
				if strings.Contains(strings.ToLower(t), q) {
					score = 1
					break
				}
			}
		}
		if score > 0 {
			hits = append(hits, hit{d, score})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].score > hits[j].score }) // 同分保持热度顺序
	list := make([]*Drama, len(hits))
	for i, h := range hits {
		list[i] = h.d
	}
	return s.toPage(all, list, cursor, limit)
}

// Get 剧目详情。
func (s *Service) Get(ctx context.Context, id string) (Card, error) {
	all, byID, err := s.cat.snapshot(ctx)
	if err != nil {
		return Card{}, err
	}
	d, ok := byID[id]
	if !ok {
		return Card{}, fmt.Errorf("%w: 这部剧不存在或已下架", httpx.ErrNotFound)
	}
	return s.card(d, hotSet(all)), nil
}

// GetMany 批量取剧目（追剧、历史列表用）；不存在或已下架的不在结果里。
func (s *Service) GetMany(ctx context.Context, ids []string) (map[string]Card, error) {
	all, byID, err := s.cat.snapshot(ctx)
	if err != nil {
		return nil, err
	}
	hot := hotSet(all)
	out := make(map[string]Card, len(ids))
	for _, id := range ids {
		if d, ok := byID[id]; ok {
			out[id] = s.card(d, hot)
		}
	}
	return out, nil
}

// Theater 剧场首屏：轮播（精选前 5）与有剧的分类。
func (s *Service) Theater(ctx context.Context) ([]Card, []Category, error) {
	all, _, err := s.cat.snapshot(ctx)
	if err != nil {
		return nil, nil, err
	}
	list, _ := s.sorted(all, TabFeatured, "")
	hot := hotSet(all)
	banners := make([]Card, 0, bannerCount)
	for i := 0; i < len(list) && i < bannerCount; i++ {
		banners = append(banners, s.card(list[i], hot))
	}
	has := map[string]bool{}
	for i := range all {
		has[all[i].Category] = true
	}
	cats := make([]Category, 0, len(Categories))
	for _, c := range Categories {
		if has[c.Key] {
			cats = append(cats, c)
		}
	}
	return banners, cats, nil
}

// Feed 推荐流：按精选顺序（以后接个性化推荐）。
func (s *Service) Feed(ctx context.Context, cursor string, limit int) (Page, error) {
	return s.List(ctx, TabFeatured, "", cursor, limit)
}
