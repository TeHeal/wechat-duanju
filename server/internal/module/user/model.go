// Package user 用户资料：按 openid 建档、头像昵称。规格见 docs/specs/0002-login-and-user.md。
package user

import (
	"errors"
	"time"
)

// User 用户。
type User struct {
	ID          string
	OpenID      string
	UnionID     string
	Nickname    string
	AvatarURL   string
	CreatedAt   time.Time
	LastLoginAt time.Time
}

// ErrNotFound 数据层找不到用户。
var ErrNotFound = errors.New("user: not found")

// ProfilePatch 资料修改；nil 表示不改。
type ProfilePatch struct {
	Nickname  *string
	AvatarURL *string
}
