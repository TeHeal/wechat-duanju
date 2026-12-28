// 协议类文档页：?doc=agreement|privacy|minor。正文在 content.ts。
import { DOCS } from './content'
import type { Doc, DocKey } from './content'

Page({
  data: { doc: null as Doc | null },
  onLoad(q: Record<string, string | undefined>) {
    const key = (q.doc ?? '') as DocKey
    this.setData({ doc: DOCS[key] ?? DOCS.agreement })
  },
})
