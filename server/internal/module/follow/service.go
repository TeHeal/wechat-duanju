package follow

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"time"

	"duanju/server/internal/httpx"
	"duanju/server/internal/module/drama"
)

// Dramas 读剧目（drama.Service 实现）。
type Dramas interface {
	Get(ctx context.Context, id string) (drama.Card, error)
	GetMany(ctx context.Context, ids []string) (map[string]drama.Card, error)
}

// Relation 我和一部剧的关系。
type Relation struct {
	Following    bool
	LastSerialNo int
}

// Item 追剧或最近观看列表的一项。At 在追剧列表是追剧时间，在最近观看是观看时间。
type Item struct {
	Card         drama.Card
	LastSerialNo int
	HasUpdate    bool
	At           time.Time
}

const (
	defaultLimit = 20
	maxLimit     = 50
)

// Service 追剧与观看历史。
type Service struct {
	repo   Repo
	dramas Dramas
	now    func() time.Time
}

// NewService 创建服务。
func NewService(repo Repo, dramas Dramas) *Service {
	return &Service{repo: repo, dramas: dramas, now: time.Now}
}

// Relation 是否追剧、看到第几集。剧目不存在时 404。
func (s *Service) Relation(ctx context.Context, userID, dramaID string) (Relation, error) {
	if _, err := s.dramas.Get(ctx, dramaID); err != nil {
		return Relation{}, err
	}
	return s.relation(ctx, userID, dramaID)
}

func (s *Service) relation(ctx context.Context, userID, dramaID string) (Relation, error) {
	_, following, err := s.repo.GetFollow(ctx, userID, dramaID)
	if err != nil {
		return Relation{}, err
	}
	no, err := s.LastSerial(ctx, userID, dramaID)
	return Relation{Following: following, LastSerialNo: no}, err
}

// LastSerial 上次看到第几集，没看过返回 0（播放票据用）。
func (s *Service) LastSerial(ctx context.Context, userID, dramaID string) (int, error) {
	w, ok, err := s.repo.GetWatch(ctx, userID, dramaID)
	if err != nil || !ok {
		return 0, err
	}
	return w.SerialNo, nil
}

// SetFollow 加入或取消追剧（幂等）。
func (s *Service) SetFollow(ctx context.Context, userID, dramaID string, on bool) (Relation, error) {
	c, err := s.dramas.Get(ctx, dramaID)
	if err != nil {
		return Relation{}, err
	}
	if on {
		list, err := s.repo.Follows(ctx, userID, MaxFollows)
		if err != nil {
			return Relation{}, err
		}
		if _, exists, _ := s.repo.GetFollow(ctx, userID, dramaID); !exists && len(list) >= MaxFollows {
			return Relation{}, fmt.Errorf("%w: 追剧太多啦，先取消一些再追吧", httpx.ErrBadRequest)
		}
		err = s.repo.AddFollow(ctx, Follow{UserID: userID, DramaID: dramaID, SeenEpisodes: c.Drama.TotalEpisodes, CreatedAt: s.now()})
		if err != nil {
			return Relation{}, err
		}
	} else if err := s.repo.RemoveFollow(ctx, userID, dramaID); err != nil {
		return Relation{}, err
	}
	return s.relation(ctx, userID, dramaID)
}

// Report 上报看到第几集；超过保留上限时淘汰最旧的记录。
func (s *Service) Report(ctx context.Context, userID, dramaID string, serialNo int) error {
	c, err := s.dramas.Get(ctx, dramaID)
	if err != nil {
		return err
	}
	if serialNo < 1 || serialNo > c.Drama.TotalEpisodes {
		return fmt.Errorf("%w: 集数不对", httpx.ErrBadRequest)
	}
	w := Watch{UserID: userID, DramaID: dramaID, SerialNo: serialNo, SeenEpisodes: c.Drama.TotalEpisodes, WatchedAt: s.now()}
	if err := s.repo.PutWatch(ctx, w); err != nil {
		return err
	}
	list, err := s.repo.Watches(ctx, userID, MaxHistory+10)
	if err != nil || len(list) <= MaxHistory {
		return err
	}
	old := make([]string, 0, len(list)-MaxHistory)
	for _, x := range list[MaxHistory:] {
		old = append(old, x.DramaID)
	}
	return s.repo.RemoveWatches(ctx, userID, old)
}

// ClearHistory 清空最近观看。
func (s *Service) ClearHistory(ctx context.Context, userID string) error {
	return s.repo.RemoveWatches(ctx, userID, nil)
}

// Follows 我的追剧：有更新的在前，其余按追剧时间倒序。
func (s *Service) Follows(ctx context.Context, userID, cursor string, limit int) ([]Item, string, error) {
	follows, err := s.repo.Follows(ctx, userID, MaxFollows)
	if err != nil {
		return nil, "", err
	}
	ids := make([]string, len(follows))
	for i, f := range follows {
		ids[i] = f.DramaID
	}
	cards, err := s.dramas.GetMany(ctx, ids)
	if err != nil {
		return nil, "", err
	}
	watches, err := s.watchMap(ctx, userID)
	if err != nil {
		return nil, "", err
	}
	items := make([]Item, 0, len(follows))
	for _, f := range follows {
		c, ok := cards[f.DramaID]
		if !ok {
			continue // 已下架
		}
		seen, last := f.SeenEpisodes, 0
		if w, ok := watches[f.DramaID]; ok {
			seen, last = w.SeenEpisodes, w.SerialNo
		}
		items = append(items, Item{Card: c, LastSerialNo: last, HasUpdate: c.Drama.TotalEpisodes > seen, At: f.CreatedAt})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].HasUpdate && !items[j].HasUpdate })
	return page(items, cursor, limit)
}

func (s *Service) watchMap(ctx context.Context, userID string) (map[string]Watch, error) {
	list, err := s.repo.Watches(ctx, userID, MaxHistory)
	if err != nil {
		return nil, err
	}
	m := make(map[string]Watch, len(list))
	for _, w := range list {
		m[w.DramaID] = w
	}
	return m, nil
}

// History 最近观看，按观看时间倒序。
func (s *Service) History(ctx context.Context, userID, cursor string, limit int) ([]Item, string, error) {
	list, err := s.repo.Watches(ctx, userID, MaxHistory)
	if err != nil {
		return nil, "", err
	}
	ids := make([]string, len(list))
	for i, w := range list {
		ids[i] = w.DramaID
	}
	cards, err := s.dramas.GetMany(ctx, ids)
	if err != nil {
		return nil, "", err
	}
	items := make([]Item, 0, len(list))
	for _, w := range list {
		if c, ok := cards[w.DramaID]; ok {
			items = append(items, Item{Card: c, LastSerialNo: w.SerialNo, HasUpdate: c.Drama.TotalEpisodes > w.SeenEpisodes, At: w.WatchedAt})
		}
	}
	return page(items, cursor, limit)
}

// page 偏移量游标分页。
func page(items []Item, cursor string, limit int) ([]Item, string, error) {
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
	limit = min(limit, maxLimit)
	if off >= len(items) {
		return []Item{}, "", nil
	}
	end := min(off+limit, len(items))
	next := ""
	if end < len(items) {
		next = strconv.Itoa(end)
	}
	return items[off:end], next, nil
}
