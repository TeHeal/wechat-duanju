package follow

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/dgraph-io/dgo/v250/protos/api"

	"duanju/server/internal/platform/dgraph"
)

// Repo 追剧与观看记录的读写。
type Repo interface {
	// AddFollow 加入追剧；已存在时不变（幂等）。
	AddFollow(ctx context.Context, f Follow) error
	RemoveFollow(ctx context.Context, userID, dramaID string) error
	GetFollow(ctx context.Context, userID, dramaID string) (Follow, bool, error)
	// Follows 用户的追剧，按追剧时间倒序，最多 limit 条。
	Follows(ctx context.Context, userID string, limit int) ([]Follow, error)

	// PutWatch 写观看记录，覆盖这部剧的旧记录。
	PutWatch(ctx context.Context, w Watch) error
	GetWatch(ctx context.Context, userID, dramaID string) (Watch, bool, error)
	// Watches 用户的观看记录，按观看时间倒序，最多 limit 条。
	Watches(ctx context.Context, userID string, limit int) ([]Watch, error)
	// RemoveWatches 删除指定剧的观看记录；dramaIDs 为空时删除全部。
	RemoveWatches(ctx context.Context, userID string, dramaIDs []string) error
}

func key(userID, dramaID string) string { return userID + "|" + dramaID }

// DgraphRepo Dgraph 实现。
type DgraphRepo struct{ db *dgraph.Client }

// NewDgraphRepo 创建 Dgraph 实现。
func NewDgraphRepo(db *dgraph.Client) *DgraphRepo { return &DgraphRepo{db: db} }

type followNode struct {
	User      string    `json:"follow.user"`
	Drama     string    `json:"follow.drama"`
	Seen      int       `json:"follow.seen"`
	CreatedAt time.Time `json:"follow.created_at"`
}

func (n followNode) follow() Follow {
	return Follow{UserID: n.User, DramaID: n.Drama, SeenEpisodes: n.Seen, CreatedAt: n.CreatedAt}
}

type watchNode struct {
	User  string    `json:"watch.user"`
	Drama string    `json:"watch.drama"`
	No    int       `json:"watch.serial_no"`
	Seen  int       `json:"watch.seen"`
	At    time.Time `json:"watch.at"`
}

func (n watchNode) watch() Watch {
	return Watch{UserID: n.User, DramaID: n.Drama, SerialNo: n.No, SeenEpisodes: n.Seen, WatchedAt: n.At}
}

const (
	followFields = `follow.user follow.drama follow.seen follow.created_at`
	watchFields  = `watch.user watch.drama watch.serial_no watch.seen watch.at`
)

func (r *DgraphRepo) AddFollow(ctx context.Context, f Follow) error {
	set, err := json.Marshal(map[string]any{
		"uid": "_:f", "dgraph.type": "Follow", "follow.key": key(f.UserID, f.DramaID), "follow.user": f.UserID,
		"follow.drama": f.DramaID, "follow.seen": f.SeenEpisodes, "follow.created_at": f.CreatedAt.UTC().Format(time.RFC3339Nano),
	})
	if err != nil {
		return err
	}
	_, err = r.db.Upsert(ctx, `query q($k: string) { v as var(func: eq(follow.key, $k)) }`, map[string]string{"$k": key(f.UserID, f.DramaID)},
		&api.Mutation{Cond: "@if(eq(len(v), 0))", SetJson: set})
	return err
}

func (r *DgraphRepo) RemoveFollow(ctx context.Context, userID, dramaID string) error {
	_, err := r.db.Upsert(ctx, `query q($k: string) { v as var(func: eq(follow.key, $k)) }`, map[string]string{"$k": key(userID, dramaID)},
		&api.Mutation{Cond: "@if(gt(len(v), 0))", DelNquads: []byte(`uid(v) * * .`)})
	return err
}

func (r *DgraphRepo) GetFollow(ctx context.Context, userID, dramaID string) (Follow, bool, error) {
	var out struct {
		F []followNode `json:"f"`
	}
	if err := r.db.Query(ctx, `query q($k: string) { f(func: eq(follow.key, $k)) { `+followFields+` } }`, map[string]string{"$k": key(userID, dramaID)}, &out); err != nil {
		return Follow{}, false, err
	}
	if len(out.F) == 0 {
		return Follow{}, false, nil
	}
	return out.F[0].follow(), true, nil
}

func (r *DgraphRepo) Follows(ctx context.Context, userID string, limit int) ([]Follow, error) {
	var out struct {
		F []followNode `json:"f"`
	}
	q := `query q($u: string, $n: int) { f(func: eq(follow.user, $u), orderdesc: follow.created_at, first: $n) { ` + followFields + ` } }`
	if err := r.db.Query(ctx, q, map[string]string{"$u": userID, "$n": strconv.Itoa(limit)}, &out); err != nil {
		return nil, err
	}
	list := make([]Follow, len(out.F))
	for i, n := range out.F {
		list[i] = n.follow()
	}
	return list, nil
}

func (r *DgraphRepo) PutWatch(ctx context.Context, w Watch) error {
	// 变量为空时 uid(v) 会新建节点，所以一条变更同时覆盖"新建"和"更新"
	set, err := json.Marshal(map[string]any{
		"uid": "uid(v)", "dgraph.type": "Watch", "watch.key": key(w.UserID, w.DramaID), "watch.user": w.UserID,
		"watch.drama": w.DramaID, "watch.serial_no": w.SerialNo, "watch.seen": w.SeenEpisodes, "watch.at": w.WatchedAt.UTC().Format(time.RFC3339Nano),
	})
	if err != nil {
		return err
	}
	_, err = r.db.Upsert(ctx, `query q($k: string) { v as var(func: eq(watch.key, $k)) }`, map[string]string{"$k": key(w.UserID, w.DramaID)},
		&api.Mutation{SetJson: set})
	return err
}

func (r *DgraphRepo) GetWatch(ctx context.Context, userID, dramaID string) (Watch, bool, error) {
	var out struct {
		W []watchNode `json:"w"`
	}
	if err := r.db.Query(ctx, `query q($k: string) { w(func: eq(watch.key, $k)) { `+watchFields+` } }`, map[string]string{"$k": key(userID, dramaID)}, &out); err != nil {
		return Watch{}, false, err
	}
	if len(out.W) == 0 {
		return Watch{}, false, nil
	}
	return out.W[0].watch(), true, nil
}

func (r *DgraphRepo) Watches(ctx context.Context, userID string, limit int) ([]Watch, error) {
	var out struct {
		W []watchNode `json:"w"`
	}
	q := `query q($u: string, $n: int) { w(func: eq(watch.user, $u), orderdesc: watch.at, first: $n) { ` + watchFields + ` } }`
	if err := r.db.Query(ctx, q, map[string]string{"$u": userID, "$n": strconv.Itoa(limit)}, &out); err != nil {
		return nil, err
	}
	list := make([]Watch, len(out.W))
	for i, n := range out.W {
		list[i] = n.watch()
	}
	return list, nil
}

func (r *DgraphRepo) RemoveWatches(ctx context.Context, userID string, dramaIDs []string) error {
	if len(dramaIDs) == 0 {
		_, err := r.db.Upsert(ctx, `query q($u: string) { v as var(func: eq(watch.user, $u)) }`, map[string]string{"$u": userID},
			&api.Mutation{Cond: "@if(gt(len(v), 0))", DelNquads: []byte(`uid(v) * * .`)})
		return err
	}
	for _, id := range dramaIDs {
		_, err := r.db.Upsert(ctx, `query q($k: string) { v as var(func: eq(watch.key, $k)) }`, map[string]string{"$k": key(userID, id)},
			&api.Mutation{Cond: "@if(gt(len(v), 0))", DelNquads: []byte(`uid(v) * * .`)})
		if err != nil {
			return err
		}
	}
	return nil
}
