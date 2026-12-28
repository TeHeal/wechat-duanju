package drama

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/dgraph-io/dgo/v250/protos/api"

	"duanju/server/internal/platform/dgraph"
)

// DgraphRepo 剧目数据的 Dgraph 实现。
type DgraphRepo struct{ db *dgraph.Client }

// NewDgraphRepo 创建 Dgraph 实现。
func NewDgraphRepo(db *dgraph.Client) *DgraphRepo { return &DgraphRepo{db: db} }

type episodeNode struct {
	UID      string `json:"uid,omitempty"`
	No       int    `json:"episode.no"`
	Duration int    `json:"episode.duration"`
	DType    string `json:"dgraph.type,omitempty"`
}

type dramaNode struct {
	UID           string        `json:"uid,omitempty"`
	ID            string        `json:"drama.id"`
	Title         string        `json:"drama.title"`
	Cover         string        `json:"drama.cover"`
	Description   string        `json:"drama.description"`
	Category      string        `json:"drama.category"`
	Tags          []string      `json:"drama.tags"`
	Status        string        `json:"drama.status"`
	TotalEpisodes int           `json:"drama.total_episodes"`
	FreeEpisodes  int           `json:"drama.free_episodes"`
	Price         int64         `json:"drama.price"`
	Heat          int64         `json:"drama.heat"`
	PublishedAt   time.Time     `json:"drama.published_at"`
	MediaDramaID  string        `json:"drama.media_drama_id"`
	SrcAppID      string        `json:"drama.src_appid"`
	Preview       string        `json:"drama.preview"`
	Hidden        bool          `json:"drama.hidden"`
	Episodes      []episodeNode `json:"drama.episodes"`
	DType         string        `json:"dgraph.type,omitempty"`
}

const qAll = `{
  d(func: type(Drama)) {
    drama.id drama.title drama.cover drama.description drama.category drama.tags drama.status
    drama.total_episodes drama.free_episodes drama.price drama.heat drama.published_at
    drama.media_drama_id drama.src_appid drama.preview drama.hidden
    drama.episodes { episode.no episode.duration }
  }
}`

// All 读出全部剧目。
func (r *DgraphRepo) All(ctx context.Context) ([]Drama, error) {
	var out struct {
		D []dramaNode `json:"d"`
	}
	if err := r.db.Query(ctx, qAll, nil, &out); err != nil {
		return nil, err
	}
	res := make([]Drama, 0, len(out.D))
	for _, n := range out.D {
		eps := make([]Episode, len(n.Episodes))
		for i, e := range n.Episodes {
			eps[i] = Episode{No: e.No, DurationSec: e.Duration}
		}
		sort.Slice(eps, func(i, j int) bool { return eps[i].No < eps[j].No })
		res = append(res, Drama{
			ID: n.ID, Title: n.Title, Cover: n.Cover, Description: n.Description, Category: n.Category, Tags: n.Tags,
			Status: n.Status, TotalEpisodes: n.TotalEpisodes, FreeEpisodes: n.FreeEpisodes, Price: n.Price, Heat: n.Heat,
			PublishedAt: n.PublishedAt, MediaDramaID: n.MediaDramaID, SrcAppID: n.SrcAppID, Preview: n.Preview, Hidden: n.Hidden, Episodes: eps,
		})
	}
	return res, nil
}

// Upsert 按 drama.id 覆盖一部剧：先删掉旧的选集节点，再写入新数据。
func (r *DgraphRepo) Upsert(ctx context.Context, d Drama) error {
	node := dramaNode{
		ID: d.ID, Title: d.Title, Cover: d.Cover, Description: d.Description, Category: d.Category, Tags: d.Tags,
		Status: d.Status, TotalEpisodes: d.TotalEpisodes, FreeEpisodes: d.FreeEpisodes, Price: d.Price, Heat: d.Heat,
		PublishedAt: d.PublishedAt, MediaDramaID: d.MediaDramaID, SrcAppID: d.SrcAppID, Preview: d.Preview, Hidden: d.Hidden, DType: "Drama",
	}
	for _, e := range d.Episodes {
		node.Episodes = append(node.Episodes, episodeNode{UID: fmt.Sprintf("_:e%d", e.No), No: e.No, Duration: e.DurationSec, DType: "Episode"})
	}
	existing, created := node, node
	existing.UID, created.UID = "uid(d)", "_:d"
	setExisting, err := json.Marshal(existing)
	if err != nil {
		return err
	}
	setCreated, err := json.Marshal(created)
	if err != nil {
		return err
	}
	query := `query q($id: string) { d as var(func: eq(drama.id, $id)) { e as drama.episodes } }`
	_, err = r.db.Upsert(ctx, query, map[string]string{"$id": d.ID},
		&api.Mutation{Cond: "@if(gt(len(d), 0))", DelNquads: []byte("uid(e) * * .\nuid(d) <drama.episodes> * .\nuid(d) <drama.tags> * .")},
		&api.Mutation{Cond: "@if(gt(len(d), 0))", SetJson: setExisting},
		&api.Mutation{Cond: "@if(eq(len(d), 0))", SetJson: setCreated},
	)
	return err
}
