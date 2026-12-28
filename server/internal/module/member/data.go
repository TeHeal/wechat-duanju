package member

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/dgraph-io/dgo/v250"
	"github.com/dgraph-io/dgo/v250/protos/api"

	"duanju/server/internal/platform/dgraph"
)

// Repo 会员状态与订单的读写。
type Repo interface {
	Get(ctx context.Context, userID string) (Membership, error)
	AddOrder(ctx context.Context, o Order) error
	GetOrder(ctx context.Context, id string) (Order, error)
	// Grant 订单从 pending 变成 done，同时把会员到期时间改成 extend(旧到期时间)。
	// 订单已经是 done 时什么都不改，applied 为 false。两步在同一个事务里完成。
	Grant(ctx context.Context, orderID string, extend func(old time.Time) time.Time) (m Membership, applied bool, err error)
}

// DgraphRepo Dgraph 实现。
type DgraphRepo struct{ db *dgraph.Client }

// NewDgraphRepo 创建 Dgraph 实现。
func NewDgraphRepo(db *dgraph.Client) *DgraphRepo { return &DgraphRepo{db: db} }

type orderNode struct {
	UID       string    `json:"uid,omitempty"`
	ID        string    `json:"morder.id"`
	User      string    `json:"morder.user"`
	Plan      string    `json:"morder.plan"`
	Days      int       `json:"morder.days"`
	Price     int64     `json:"morder.price"`
	Status    string    `json:"morder.status"`
	CreatedAt time.Time `json:"morder.created_at"`
}

func (n orderNode) order() Order {
	return Order{ID: n.ID, UserID: n.User, PlanID: n.Plan, Days: n.Days, PriceFen: n.Price, Status: n.Status, CreatedAt: n.CreatedAt}
}

type memberNode struct {
	UID      string    `json:"uid,omitempty"`
	ExpireAt time.Time `json:"member.expire_at"`
}

const orderFields = `uid morder.id morder.user morder.plan morder.days morder.price morder.status morder.created_at`

func (r *DgraphRepo) Get(ctx context.Context, userID string) (Membership, error) {
	var out struct {
		M []memberNode `json:"m"`
	}
	if err := r.db.Query(ctx, `query q($u: string) { m(func: eq(member.user, $u)) { member.expire_at } }`, map[string]string{"$u": userID}, &out); err != nil {
		return Membership{}, err
	}
	if len(out.M) == 0 {
		return Membership{}, nil
	}
	return Membership{ExpireAt: out.M[0].ExpireAt}, nil
}

func (r *DgraphRepo) AddOrder(ctx context.Context, o Order) error {
	set, err := json.Marshal(map[string]any{
		"uid": "_:o", "dgraph.type": "MemberOrder", "morder.id": o.ID, "morder.user": o.UserID, "morder.plan": o.PlanID,
		"morder.days": o.Days, "morder.price": o.PriceFen, "morder.status": o.Status, "morder.created_at": o.CreatedAt.UTC().Format(time.RFC3339Nano),
	})
	if err != nil {
		return err
	}
	_, err = r.db.Upsert(ctx, `query q($id: string) { v as var(func: eq(morder.id, $id)) }`, map[string]string{"$id": o.ID},
		&api.Mutation{Cond: "@if(eq(len(v), 0))", SetJson: set})
	return err
}

func (r *DgraphRepo) GetOrder(ctx context.Context, id string) (Order, error) {
	var out struct {
		O []orderNode `json:"o"`
	}
	if err := r.db.Query(ctx, `query q($id: string) { o(func: eq(morder.id, $id)) { `+orderFields+` } }`, map[string]string{"$id": id}, &out); err != nil {
		return Order{}, err
	}
	if len(out.O) == 0 {
		return Order{}, ErrOrderNotFound
	}
	return out.O[0].order(), nil
}

func (r *DgraphRepo) Grant(ctx context.Context, orderID string, extend func(old time.Time) time.Time) (Membership, bool, error) {
	var m Membership
	var applied bool
	err := r.db.InTxn(ctx, func(ctx context.Context, txn *dgo.Txn) error {
		m, applied = Membership{}, false
		resp, err := txn.QueryWithVars(ctx, `query q($id: string) { o(func: eq(morder.id, $id)) { `+orderFields+` } }`, map[string]string{"$id": orderID})
		if err != nil {
			return err
		}
		var out struct {
			O []orderNode `json:"o"`
		}
		if err := json.Unmarshal(resp.Json, &out); err != nil {
			return err
		}
		if len(out.O) == 0 {
			return ErrOrderNotFound
		}
		o := out.O[0]
		resp, err = txn.QueryWithVars(ctx, `query q($u: string) { m(func: eq(member.user, $u)) { uid member.expire_at } }`, map[string]string{"$u": o.User})
		if err != nil {
			return err
		}
		var mem struct {
			M []memberNode `json:"m"`
		}
		if err := json.Unmarshal(resp.Json, &mem); err != nil {
			return err
		}
		node := memberNode{UID: "_:m"}
		if len(mem.M) > 0 {
			node = mem.M[0]
		}
		if o.Status == StatusDone {
			m = Membership{ExpireAt: node.ExpireAt}
			return nil
		}
		m = Membership{ExpireAt: extend(node.ExpireAt)}
		set, err := json.Marshal([]map[string]any{
			{"uid": o.UID, "morder.status": StatusDone},
			{"uid": node.UID, "dgraph.type": "Member", "member.user": o.User, "member.expire_at": m.ExpireAt.UTC().Format(time.RFC3339Nano)},
		})
		if err != nil {
			return err
		}
		if _, err := txn.Mutate(ctx, &api.Mutation{SetJson: set}); err != nil {
			return fmt.Errorf("dgraph: 开通会员: %w", err)
		}
		applied = true
		return nil
	})
	return m, applied, err
}
