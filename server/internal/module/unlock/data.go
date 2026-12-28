package unlock

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/dgraph-io/dgo/v250/protos/api"

	"duanju/server/internal/platform/dgraph"
)

// Repo 解锁记录的读写。
type Repo interface {
	// Episodes 用户在这部剧已解锁的集号（升序）。
	Episodes(ctx context.Context, userID, dramaID string) ([]int, error)
	// Add 写入一条解锁记录；已存在时不变（幂等）。
	Add(ctx context.Context, rec Record) error
}

// DgraphRepo Dgraph 实现。
type DgraphRepo struct{ db *dgraph.Client }

// NewDgraphRepo 创建 Dgraph 实现。
func NewDgraphRepo(db *dgraph.Client) *DgraphRepo { return &DgraphRepo{db: db} }

func userDrama(userID, dramaID string) string { return userID + "|" + dramaID }

func (r *DgraphRepo) Episodes(ctx context.Context, userID, dramaID string) ([]int, error) {
	const q = `query q($ud: string) {
  list(func: eq(unlock.user_drama, $ud), orderasc: unlock.serial_no) { unlock.serial_no }
}`
	var resp struct {
		List []struct {
			No int `json:"unlock.serial_no"`
		} `json:"list"`
	}
	if err := r.db.Query(ctx, q, map[string]string{"$ud": userDrama(userID, dramaID)}, &resp); err != nil {
		return nil, err
	}
	out := make([]int, len(resp.List))
	for i, x := range resp.List {
		out[i] = x.No
	}
	return out, nil
}

func (r *DgraphRepo) Add(ctx context.Context, rec Record) error {
	key := fmt.Sprintf("%s|%d", userDrama(rec.UserID, rec.DramaID), rec.SerialNo)
	const q = `query q($key: string) { v as var(func: eq(unlock.key, $key)) }`
	node := map[string]any{
		"uid":               "_:u",
		"dgraph.type":       "Unlock",
		"unlock.key":        key,
		"unlock.user_drama": userDrama(rec.UserID, rec.DramaID),
		"unlock.serial_no":  rec.SerialNo,
		"unlock.source":     rec.Source,
		"unlock.created_at": rec.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
	set, err := json.Marshal(node)
	if err != nil {
		return err
	}
	_, err = r.db.Upsert(ctx, q, map[string]string{"$key": key}, &api.Mutation{Cond: "@if(eq(len(v), 0))", SetJson: set})
	return err
}
