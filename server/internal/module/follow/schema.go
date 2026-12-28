package follow

import "duanju/server/internal/platform/dgraph"

// Schema 追剧与观看记录。key = 用户ID|剧目ID，保证每人每部剧只有一条。
var Schema = dgraph.SchemaStep{Module: "follow", Schema: `
follow.key: string @index(exact) @upsert .
follow.user: string @index(exact) .
follow.drama: string .
follow.seen: int .
follow.created_at: datetime .

watch.key: string @index(exact) @upsert .
watch.user: string @index(exact) .
watch.drama: string .
watch.serial_no: int .
watch.seen: int .
watch.at: datetime @index(hour) .

type Follow {
  follow.key
  follow.user
  follow.drama
  follow.seen
  follow.created_at
}

type Watch {
  watch.key
  watch.user
  watch.drama
  watch.serial_no
  watch.seen
  watch.at
}
`}
