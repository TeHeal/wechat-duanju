# 0004 播放与解锁

- 状态：已实现，待真机联调（2026-12-26：开发者工具里能进官方播放器；解锁加密需真实 AppSecret 验证）
- 相关：`docs/wechat/player-plugin.md`、`docs/wechat/media-assets.md`；0003（剧目）；泡泡扣费与充值在 M5（0005）

## 目标

从详情页、选集、推荐页「看全集」进入官方播放器；免费集直接看；付费集由后端判断能不能看，不能看时弹我们自己的解锁面板。前端从不判断哪一集能看，只转交后端加密好的解锁数据。

## 用户流程

1. 详情页点「免费看第1集」或某一集、推荐页点「看全集」→ 前端调 `GET /dramas/{id}/play` 取播放票据 → 跳转插件播放页。
2. 播放页加载（`onPageLoad`）→ `pm.setCanPlaySerialList({ data, freeList })`：data 是后端加密的全剧解锁状态，freeList 让目录显示"免费"。
3. 用户滑到未解锁的集 → `onCheckIsCanPlay` → 前端调 `GET /dramas/{id}/episodes/{no}/access` → 把返回的 `lockData` 交给 `pm.isCanPlay`；`canPlay=false` 时再 `pm.showChargeDialog()`。
4. 解锁面板（charge-dialog）显示"解锁第 N 集需要 X 泡泡"、余额（M5）、「充值并解锁」（M5 接入虚拟支付；M4 先提示"即将开放"）和「先看免费集」。
5. 剧还没在媒资管理上架（没有 `mediaDramaId`）时，播放票据返回 409「这部剧正在准备中，敬请期待」，前端轻提示。

## 后端

### 接口

| 接口 | 说明 |
|---|---|
| `GET /dramas/{id}/play?serialNo=` | 播放票据：`dramaId`（媒资 ID 字符串）、`srcAppid`、`serialNo`（可空：从上次继续）、`lockData`、`freeEpisodes`、`totalEpisodes`、`price`、`expireAt` |
| `GET /dramas/{id}/episodes/{no}/access` | 单集判断：`serialNo`、`canPlay`、`lockData`（含全剧最新状态）、`price` |

都需要登录。`{id}` 是我们自己的剧目 ID（不是媒资 ID）。

### 解锁规则（`module/unlock`）

- 能看的集 = `1..freeEpisodes` ∪ 用户的解锁记录（M5 起由泡泡购买写入；会员在 M7）。
- 解锁记录：`unlock.user_id`、`unlock.drama_id`、`unlock.serial_no`、`unlock.source`（coin / vip / ad / gift）、`unlock.created_at`；同一用户同一集只一条（upsert）。
- `serial_list` 把 1..总集数压缩成连续区间，`status` 1 已解锁 / 2 未解锁。

### 解锁数据加密（`platform/wechat/lockdata.go`）

- 明文 JSON：`openid`、`src_appid`、`drama_id`（字符串）、`serial_list`、`data_expire_at`（秒，当前 + 2 小时）。
- AES-128-ECB + PKCS#7，base64 标准编码。
- 密钥：`session_key` 的"前 16 字节"。官方没说清是 base64 字符串本身还是解码后的字节，做成配置 `wechat.lock_key: string | decoded`，默认 `string`（官方写"不足 16 字节补零"，只对变长字符串有意义）。真机联调若报 21003 就切换。
- session_key 取用户最新一次登录保存的（`auth` 模块）；取不到返回 401，前端会自动重新登录后重发，登录会刷新 session_key。
- 登录桩模式下 session_key 是假的，播放器解密会失败（只能验证流程，不能真播）。

### 媒资同步（本里程碑第二步）

- `platform/wechat`：`stable_token` 获取并缓存 access_token（提前 5 分钟刷新）；`listdramas`、`getdrama`。
- `drama` 模块定时同步（默认 30 分钟，`wechat.media_sync_minutes`，0 关闭；登录桩模式不同步）：按 `media_drama_id` 对应本地剧目；只更新剧名、简介、集数、状态（审核通过且可播 = 上架）；分类、标签、免费集数、价格、热度由运营维护不覆盖；新剧建为草稿（分类取 `wechat.media_default_category`）。
- 封面是临时链接：同步时下载到本地文件服务（`covers/m<媒资ID>.jpg`），不存临时地址。

## 小程序

- `app.json`：`plugins.playlet-plugin`（version `latest`），`genericsImplementation.playlet.charge-dialog` 指向 `/player/charge-dialog/index`，并在 `usingComponents` 声明；不开 `lazyCodeLoading`。
- `player/`：`player.ts` 在 `App.onLaunch` 注册 `onPageLoad`，按 `extParam` 里的剧目 ID 找到票据；`openPlayer(id, serialNo?)` 取票据后跳转插件页。
- `player/charge-dialog`：插件弹窗里的组件，不在页面树内，样式自带设计变量（同 custom-tab-bar）；与播放页通过 `pm.emitCustomEvent` 通信。
- `services/play.ts`：两个接口。

## 播放器报错上报

播放器 `onDataReport` 里的报错类事件（`REQUEST_ERROR`、`VIDEO_ERROR`、`VIDEO_REMOVED` 等）由小程序发到 `POST /client/events`，后端只写一条 WARN 日志（含用户 ID、事件和原始参数），不落库；每次启动最多报 30 条。用于线上"播放不了"时不必让用户开调试也能看到错误码（返回码含义见 `docs/wechat/player-plugin.md`）。

## 验收

- 单元测试：区间压缩、加密结果可用同一密钥解密回明文、两种密钥模式、免费集与解锁记录合并、无媒资 ID 返回 409、无 session_key 返回 401。
- e2e：详情页点播放能拿到票据并发起跳转（开发者工具里插件页能否渲染取决于插件授权，截图记录实际情况）。
- 已知限制：从官方分发或分享卡片进入、extParam 里没有我们剧目 ID 时，不接管解锁判断（保持插件默认行为）。
- 开发者工具里插件取正片会报 30001，属模拟器限制；e2e 只验证能跳进播放页。
- 真机（需要用户）：示例剧目（如《改命代码》或媒资已上架剧目）第 1 集能播；第 11 集弹出解锁面板。
