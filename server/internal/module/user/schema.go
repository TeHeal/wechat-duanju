package user

import "duanju/server/internal/platform/dgraph"

// Schema 用户模块的 Dgraph schema。
var Schema = dgraph.SchemaStep{Module: "user", Schema: `
user.id: string @index(exact) @upsert .
user.openid: string @index(exact) @upsert .
user.unionid: string @index(exact) .
user.nickname: string .
user.avatar: string .
user.created_at: datetime .
user.last_login_at: datetime .

type User {
  user.id
  user.openid
  user.unionid
  user.nickname
  user.avatar
  user.created_at
  user.last_login_at
}
`}
