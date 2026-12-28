package user

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/dgraph-io/dgo/v250/protos/api"

	"duanju/server/internal/platform/dgraph"
)

// DgraphRepo 用户数据的 Dgraph 实现。
type DgraphRepo struct {
	db *dgraph.Client
}

// NewDgraphRepo 创建 Dgraph 实现。
func NewDgraphRepo(db *dgraph.Client) *DgraphRepo { return &DgraphRepo{db: db} }

type userNode struct {
	UID         string    `json:"uid,omitempty"`
	ID          string    `json:"user.id,omitempty"`
	OpenID      string    `json:"user.openid,omitempty"`
	UnionID     string    `json:"user.unionid,omitempty"`
	Nickname    string    `json:"user.nickname,omitempty"`
	Avatar      string    `json:"user.avatar,omitempty"`
	CreatedAt   time.Time `json:"user.created_at,omitempty"`
	LastLoginAt time.Time `json:"user.last_login_at,omitempty"`
	DType       []string  `json:"dgraph.type,omitempty"`
}

func (n userNode) toUser() User {
	return User{ID: n.ID, OpenID: n.OpenID, UnionID: n.UnionID, Nickname: n.Nickname, AvatarURL: n.Avatar, CreatedAt: n.CreatedAt, LastLoginAt: n.LastLoginAt}
}

const userFields = `uid user.id user.openid user.unionid user.nickname user.avatar user.created_at user.last_login_at`

const qByOpenID = `query q($openid: string) {
  u(func: eq(user.openid, $openid), first: 1) { ` + userFields + ` }
}`

const qByID = `query q($id: string) {
  u(func: eq(user.id, $id), first: 1) { ` + userFields + ` }
}`

func (r *DgraphRepo) findOne(ctx context.Context, q string, vars map[string]string) (User, error) {
	var out struct {
		U []userNode `json:"u"`
	}
	if err := r.db.Query(ctx, q, vars, &out); err != nil {
		return User{}, err
	}
	if len(out.U) == 0 {
		return User{}, ErrNotFound
	}
	return out.U[0].toUser(), nil
}

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("user: 序列化变更: %v", err)) // 只序列化本文件里的结构体，不会失败
	}
	return b
}

// LoginByOpenID upsert 块：openid 不存在就建，存在就更新最后登录时间。
// user.openid 带 @upsert 索引，并发创建会触发事务冲突并重试，保证只建一个用户。
func (r *DgraphRepo) LoginByOpenID(ctx context.Context, openID, unionID, newID string, now time.Time) (User, error) {
	query := `query q($openid: string) { u as var(func: eq(user.openid, $openid)) }`
	create := userNode{UID: "_:u", ID: newID, OpenID: openID, UnionID: unionID, CreatedAt: now, LastLoginAt: now, DType: []string{"User"}}
	touch := userNode{UID: "uid(u)", LastLoginAt: now, UnionID: unionID}
	_, err := r.db.Upsert(ctx, query, map[string]string{"$openid": openID},
		&api.Mutation{Cond: "@if(eq(len(u), 0))", SetJson: mustJSON(create)},
		&api.Mutation{Cond: "@if(gt(len(u), 0))", SetJson: mustJSON(touch)},
	)
	if err != nil {
		return User{}, err
	}
	return r.findOne(ctx, qByOpenID, map[string]string{"$openid": openID})
}

// Get 按用户 ID 读取。
func (r *DgraphRepo) Get(ctx context.Context, id string) (User, error) {
	return r.findOne(ctx, qByID, map[string]string{"$id": id})
}

// UpdateProfile 修改头像昵称。
func (r *DgraphRepo) UpdateProfile(ctx context.Context, id string, p ProfilePatch) (User, error) {
	set := map[string]any{"uid": "uid(u)"}
	if p.Nickname != nil {
		set["user.nickname"] = *p.Nickname
	}
	if p.AvatarURL != nil {
		set["user.avatar"] = *p.AvatarURL
	}
	query := `query q($id: string) { u as var(func: eq(user.id, $id)) }`
	if _, err := r.db.Upsert(ctx, query, map[string]string{"$id": id},
		&api.Mutation{Cond: "@if(eq(len(u), 1))", SetJson: mustJSON(set)},
	); err != nil {
		return User{}, err
	}
	return r.Get(ctx, id)
}
