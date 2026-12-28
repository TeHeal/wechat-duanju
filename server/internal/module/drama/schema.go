package drama

import "duanju/server/internal/platform/dgraph"

// Schema 剧目模块的 Dgraph schema。
var Schema = dgraph.SchemaStep{Module: "drama", Schema: `
drama.id: string @index(exact) @upsert .
drama.title: string .
drama.cover: string .
drama.description: string .
drama.category: string @index(exact) .
drama.tags: [string] .
drama.status: string .
drama.total_episodes: int .
drama.free_episodes: int .
drama.price: int .
drama.heat: int .
drama.published_at: datetime .
drama.media_drama_id: string .
drama.src_appid: string .
drama.preview: string .
drama.hidden: bool .
drama.episodes: [uid] .
episode.no: int .
episode.duration: int .

type Drama {
  drama.id
  drama.title
  drama.cover
  drama.description
  drama.category
  drama.tags
  drama.status
  drama.total_episodes
  drama.free_episodes
  drama.price
  drama.heat
  drama.published_at
  drama.media_drama_id
  drama.src_appid
  drama.preview
  drama.hidden
  drama.episodes
}

type Episode {
  episode.no
  episode.duration
}
`}
