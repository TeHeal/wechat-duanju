# 0003 剧目、剧场与推荐流

- 状态：已实现（2026-12-26，开发者工具截图验证；媒资同步并入 M4）
- 相关：`docs/wechat/media-assets.md`、`docs/wechat/player-plugin.md`；0001（基础层）

## 目标

用户能刷到剧、找到剧、看懂一部剧：推荐页上下滑看片段，剧场页按分类和榜单逛，详情页看简介和选集，搜索能按剧名找到。播放与解锁在 M4。

## 用户流程

1. **推荐**（深色沉浸）：全屏竖屏片段上下滑动，自动播放当前条；右侧点赞/追剧占位，底部剧名、简介、"看全集 · 共 N 集"按钮 → 详情页（M4 起直接进播放器）。
2. **剧场**（浅色）：顶部搜索框 → 轮播大图（热度前 5）→ 分类标签（全部 / 甜宠 / 逆袭 / 古装 / 都市 / 悬疑……）→ 页签「精选 / 排行 / 新剧 / 完结」→ 双列封面网格（排行为带名次的列表）；下拉刷新、滚动加载。
3. **详情**：大封面背景 + 剧名、标签、热度、集数状态、简介（可展开）→ 选集宫格（免费集角标）→ 底部"立即观看"。
4. **搜索**：输入剧名，实时出结果；无结果时推荐热门。

## 接口

| 接口 | 说明 |
|---|---|
| `GET /theater` | 剧场首屏：`banners`（轮播）、`categories`（分类） |
| `GET /dramas` | 剧目列表。参数 `tab`（featured / ranking / new / finished）、`category`、`cursor`、`limit`；返回 `{ items, nextCursor }` |
| `GET /dramas/{id}` | 详情：剧目信息 + 选集列表 |
| `GET /dramas/search` | 参数 `q`、`cursor`；按剧名、标签匹配 |
| `GET /feed` | 推荐片段流，参数 `cursor`；返回 `{ items, nextCursor }` |

以上接口都需要登录（便于以后个性化推荐和解锁状态），但不判断付费。

## 数据

- Dgraph 类型 `Drama`：`drama.id`、`drama.title`、`drama.cover`、`drama.description`、`drama.category`、`drama.tags`、`drama.status`（ongoing / finished）、`drama.total_episodes`、`drama.free_episodes`、`drama.price`（每集泡泡）、`drama.heat`、`drama.published_at`、`drama.media_drama_id`（微信媒资剧目 ID，播放器用）、`drama.src_appid`、`drama.preview`（片段地址）、`drama.episodes`（指向 `Episode`）。
- `Episode`：`episode.no`（从 1 开始，等于播放器的 serialNo）、`episode.duration`。
- **目录整份缓存在内存**：剧目量级是几百到几千部，列表、排序、筛选、搜索都在内存里做，每 60 秒从数据库刷新一次。这样数据库查询极简单，响应也快。
- 内容来源：
  - 现在：`server/seed/dramas.json` 示例数据，`go run ./cmd/seed` 导入（内存模式启动时自动加载）。示例封面由程序生成 SVG；示例片段由 `scripts/gen-sample-media.sh` 用 ffmpeg 生成（可选，没有时推荐页只显示封面）。
  - 以后：从微信「媒资管理」同步（需要 AppSecret），见 M3 后续。

## 规则与边界情况

- 排行按热度；新剧按上架时间；完结只含 finished；精选 = 热度和新鲜度综合（热度 × 新剧加权）。
- 分页游标是不透明字符串，前端原样带回；`limit` 默认 20，最大 50。
- 搜索：去掉空白后为空返回空列表；按剧名包含 > 标签包含排序。
- 示例数据里的剧名都是虚构的，只有团队自有剧目可以用真实名称。

## 验收标准

- [ ] 后端单元测试：各页签排序、分类筛选、分页游标、搜索排序、详情不存在返回 404
- [ ] 小程序截图：推荐页（深色、片段、看全集按钮）、剧场首屏（轮播、分类、网格）、排行页签、详情页、搜索结果
- [ ] 推荐页上下滑动切换并自动播放当前条（自动化脚本模拟滑动）
