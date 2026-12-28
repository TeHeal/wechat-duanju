package member

import "duanju/server/internal/platform/dgraph"

// Schema 会员状态（每个用户一条）与会员订单。
var Schema = dgraph.SchemaStep{Module: "member", Schema: `
member.user: string @index(exact) @upsert .
member.expire_at: datetime .

morder.id: string @index(exact) @upsert .
morder.user: string @index(exact) .
morder.plan: string .
morder.days: int .
morder.price: int .
morder.status: string .
morder.created_at: datetime .

type Member {
  member.user
  member.expire_at
}

type MemberOrder {
  morder.id
  morder.user
  morder.plan
  morder.days
  morder.price
  morder.status
  morder.created_at
}
`}
