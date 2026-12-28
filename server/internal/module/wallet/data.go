package wallet

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/dgraph-io/dgo/v250/protos/api"

	"duanju/server/internal/platform/dgraph"
)

// Repo 流水读写。
type Repo interface {
	// Add 新增一条流水；同一 ID 已存在时不变（幂等）。
	Add(ctx context.Context, t Txn) error
	Get(ctx context.Context, id string) (Txn, error)
	// MarkDone 充值到账：状态改为 done，时间改为到账时间（流水按到账时间排序）。
	MarkDone(ctx context.Context, id string, at time.Time) error
	// ListDone 用户已完成的流水，按时间倒序。
	ListDone(ctx context.Context, userID string, offset, limit int) ([]Txn, error)
}

// DgraphRepo Dgraph 实现。
type DgraphRepo struct{ db *dgraph.Client }

// NewDgraphRepo 创建 Dgraph 实现。
func NewDgraphRepo(db *dgraph.Client) *DgraphRepo { return &DgraphRepo{db: db} }

type txnNode struct {
	UID       string    `json:"uid,omitempty"`
	ID        string    `json:"txn.id"`
	UserID    string    `json:"txn.user_id"`
	Kind      string    `json:"txn.kind"`
	Coins     int64     `json:"txn.coins"`
	Title     string    `json:"txn.title"`
	Status    string    `json:"txn.status"`
	CreatedAt time.Time `json:"txn.created_at"`
	DType     string    `json:"dgraph.type,omitempty"`
}

func (n txnNode) txn() Txn {
	return Txn{ID: n.ID, UserID: n.UserID, Kind: n.Kind, Coins: n.Coins, Title: n.Title, Status: n.Status, CreatedAt: n.CreatedAt}
}

const txnFields = `txn.id txn.user_id txn.kind txn.coins txn.title txn.status txn.created_at`

func (r *DgraphRepo) Add(ctx context.Context, t Txn) error {
	set, err := json.Marshal(txnNode{UID: "_:t", ID: t.ID, UserID: t.UserID, Kind: t.Kind, Coins: t.Coins, Title: t.Title,
		Status: t.Status, CreatedAt: t.CreatedAt, DType: "WalletTxn"})
	if err != nil {
		return err
	}
	_, err = r.db.Upsert(ctx, `query q($id: string) { t as var(func: eq(txn.id, $id)) }`, map[string]string{"$id": t.ID},
		&api.Mutation{Cond: "@if(eq(len(t), 0))", SetJson: set})
	return err
}

func (r *DgraphRepo) Get(ctx context.Context, id string) (Txn, error) {
	var out struct {
		T []txnNode `json:"t"`
	}
	if err := r.db.Query(ctx, `query q($id: string) { t(func: eq(txn.id, $id)) { `+txnFields+` } }`, map[string]string{"$id": id}, &out); err != nil {
		return Txn{}, err
	}
	if len(out.T) == 0 {
		return Txn{}, ErrTxnNotFound
	}
	return out.T[0].txn(), nil
}

func (r *DgraphRepo) MarkDone(ctx context.Context, id string, at time.Time) error {
	set, _ := json.Marshal(map[string]string{"uid": "uid(t)", "txn.status": StatusDone, "txn.created_at": at.UTC().Format(time.RFC3339Nano)})
	_, err := r.db.Upsert(ctx, `query q($id: string) { t as var(func: eq(txn.id, $id)) }`, map[string]string{"$id": id},
		&api.Mutation{Cond: "@if(eq(len(t), 1))", SetJson: set})
	return err
}

func (r *DgraphRepo) ListDone(ctx context.Context, userID string, offset, limit int) ([]Txn, error) {
	q := `query q($uid: string, $first: int, $offset: int) {
  t(func: eq(txn.user_id, $uid), orderdesc: txn.created_at, first: $first, offset: $offset) @filter(eq(txn.status, "done")) { ` + txnFields + ` }
}`
	var out struct {
		T []txnNode `json:"t"`
	}
	vars := map[string]string{"$uid": userID, "$first": strconv.Itoa(limit), "$offset": strconv.Itoa(offset)}
	if err := r.db.Query(ctx, q, vars, &out); err != nil {
		return nil, err
	}
	res := make([]Txn, len(out.T))
	for i, n := range out.T {
		res[i] = n.txn()
	}
	return res, nil
}
