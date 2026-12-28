package unlock

import "duanju/server/internal/platform/dgraph"

// Schema 解锁模块的 Dgraph schema。unlock.key = 用户ID|剧目ID|集号，保证同一集只有一条。
var Schema = dgraph.SchemaStep{Module: "unlock", Schema: `
unlock.key: string @index(exact) @upsert .
unlock.user_drama: string @index(exact) .
unlock.serial_no: int .
unlock.source: string .
unlock.created_at: datetime .

type Unlock {
  unlock.key
  unlock.user_drama
  unlock.serial_no
  unlock.source
  unlock.created_at
}
`}
