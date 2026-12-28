package drama

import (
	"context"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// Repo 剧目数据的读写。Dgraph 实现见 data.go，内存实现见 data_memory.go。
type Repo interface {
	// All 读出全部剧目（含选集）。
	All(ctx context.Context) ([]Drama, error)
	// Upsert 按 ID 新建或整体覆盖一部剧（含选集），用于导入示例数据和同步媒资。
	Upsert(ctx context.Context, d Drama) error
}

// Catalog 整份目录的内存缓存：剧目量级小（几百到几千部），列表、排序、搜索都在内存里做。
//
// 读路径不等数据库：定期过期后先返回旧数据，后台刷新（同一时间只有一个刷新）；
// 只有首次加载、或导入/同步后调用了 Invalidate，下一次读取才同步重新加载，保证改动立刻可见。
type Catalog struct {
	repo Repo
	ttl  time.Duration
	now  func() time.Time

	mu         sync.Mutex // 串行化加载
	state      atomic.Pointer[catalogState]
	gen        atomic.Uint64 // Invalidate 一次加一；快照记下加载时的代数，不一致就要同步重载
	refreshing atomic.Bool
}

type catalogState struct {
	dramas   []Drama // 按热度降序
	byID     map[string]*Drama
	loadedAt time.Time
	gen      uint64
}

// refreshTimeout 后台刷新的超时（不跟随请求的 ctx，请求结束不应中断刷新）。
const refreshTimeout = 30 * time.Second

// NewCatalog ttl 为后台刷新间隔。
func NewCatalog(repo Repo, ttl time.Duration) *Catalog {
	return &Catalog{repo: repo, ttl: ttl, now: time.Now}
}

// snapshot 返回当前目录。刷新失败但已有旧数据时继续用旧数据。
func (c *Catalog) snapshot(ctx context.Context) ([]Drama, map[string]*Drama, error) {
	st := c.state.Load()
	if st != nil && st.gen == c.gen.Load() {
		if c.now().Sub(st.loadedAt) >= c.ttl && c.refreshing.CompareAndSwap(false, true) {
			go c.refreshInBackground()
		}
		return st.dramas, st.byID, nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if cur := c.state.Load(); cur != nil && cur.gen == c.gen.Load() { // 等锁期间别人已经加载好了
		return cur.dramas, cur.byID, nil
	}
	cur, err := c.load(ctx)
	if err != nil {
		if st != nil {
			return st.dramas, st.byID, nil
		}
		return nil, nil, err
	}
	return cur.dramas, cur.byID, nil
}

func (c *Catalog) refreshInBackground() {
	defer c.refreshing.Store(false)
	ctx, cancel := context.WithTimeout(context.Background(), refreshTimeout)
	defer cancel()
	c.mu.Lock()
	defer c.mu.Unlock()
	_, _ = c.load(ctx) // 失败就继续用旧数据，下个周期再试
}

// load 从数据库读出整份目录并替换快照；调用方持有 c.mu。
func (c *Catalog) load(ctx context.Context) (*catalogState, error) {
	gen := c.gen.Load()
	loaded, err := c.repo.All(ctx)
	if err != nil {
		return nil, err
	}
	all := loaded[:0]
	for _, d := range loaded { // 隐藏的剧不进目录：列表、详情、播放都看不到
		if !d.Hidden {
			all = append(all, d)
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].Heat > all[j].Heat })
	byID := make(map[string]*Drama, len(all))
	for i := range all {
		byID[all[i].ID] = &all[i]
	}
	st := &catalogState{dramas: all, byID: byID, loadedAt: c.now(), gen: gen}
	c.state.Store(st)
	return st, nil
}

// Invalidate 让下次读取时同步重新加载（导入或同步后调用）。
func (c *Catalog) Invalidate() {
	c.gen.Add(1)
}
