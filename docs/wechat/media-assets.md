# 媒资管理与内容合作

> 以下内容均核对自官方文档（2026-12 读取）。标"未核实"的是官方页面没写清楚、需要实测的。

## 概况

官方：<https://developers.weixin.qq.com/miniprogram/dev/platform-capabilities/industry/mini-drama/mini_drama.html>

- 小程序需申请【文娱-微短剧】或【文娱-互动微短剧】类目，审核通过后自动开通媒资管理 API 权限。
- 剧目在「媒资管理」上传、提审；审核通过后得到剧目 ID，播放器凭 `dramaId` + `srcAppid` 播放。
- 「内容合作」里有两个计划：
  - **短剧合作推广计划**：剧目进入官方「绿泡泡短剧」内容池分发，不要求我们的小程序有代码。
  - **CPS 合作计划**：要求小程序已接入官方播放器，否则显示"不满足参与条件：需接入官方播放器"。

## 通用约定（以下各接口相同）

- 全部是 `POST https://api.weixin.qq.com/wxa/sec/vod/<接口>?access_token=ACCESS_TOKEN`，`Content-Type: application/json`。
- 只能服务端调用；不支持云调用；支持第三方平台代调用（权限集 id 153）。
- 返回体都有 `errcode`、`errmsg`。
- **返回的图片/视频链接都是临时链接，不要存库**：同步时只存 ID 和文本字段，封面等需要时再取或转存（转存方案自定）。
- 分页：`offset` + `limit`（`limit` 最大 100）；返回里**没有 total 字段**，拉到返回条数 < limit 为止（终止条件属推断）。
- 频率限制：官方页面未给出具体数值（未核实）；有错误码 `10093023 操作过于频繁`，需退避重试。
- 常见错误码：`-1` 系统错误、`-2` 初始化未完成稍后再试、`47001` 输入格式错误、`10093014` 参数错误、`10093030` 资源不存在、
  `10090038` 被授权账号没有微短剧类目、`10090043` 不存在授权关系。
- ID 类型：`drama_id`、`media_id` 在服务端 API 里都是 **number**；播放器插件的 `dramaId` 是 string，加密明文里的 `drama_id` 也是 string。

## 获取剧目列表 listdramas

官方：<https://developers.weixin.qq.com/miniprogram/dev/server/API/minidrama/auditdrama/api_listdramas>

- 请求：`{ "offset": 0, "limit": 10 }`（均选填）。
- 返回：`drama_info_list[]`，每项字段同下方 getdrama 的 `drama_info`（无 `extra_info`）。

## 获取剧目信息 getdrama

官方：<https://developers.weixin.qq.com/miniprogram/dev/server/API/minidrama/auditdrama/api_getdrama>

- 请求：`{ "drama_id": 10001 }`（number，必填）。
- 返回 `drama_info`：
  - `drama_id` number、`create_time` number、`name` string（剧名）、`description` string（简介）
  - `cover_url` string：海报**临时**链接（由提审时的 `cover_material_id` 转存）
  - `media_count` number：集数；`media_list[]`：`{ media_id: number }`（顺序即集序？未核实）
  - `producer`、`playwright`、`production_license`、`recommendations`（推荐语）、`promotion_poster` string
  - `expedited` number（1 加急）
  - `actor_list.actor[]`：`{ name, photo_material_id, role, profile }`
  - `status` number：**剧目状态** 0 正常可播、1 审核中、2 审核失败、3 平台下架
  - `audit_detail`：`{ status, audit_type, create_time, audit_time }`，`status` 0 无效、1 审核中、2 最终失败、3 审核通过、4 驳回重填
  - `extra_info.drama_novel_info`（小说绑定信息，可忽略）
- 是否上架可播看 `status == 0`；审核失败/驳回的逐集原因要用 listmedia / getmedia 查。

## 获取媒资列表 listmedia

官方：<https://developers.weixin.qq.com/miniprogram/dev/server/API/minidrama/vod_media/api_listmedia>

- 请求（均选填）：`drama_id` number、`media_name` string（可在前后加 `%` 模糊）、`media_name_fuzzy` string、
  `start_time` / `end_time` number（上传时间）、`limit`（最大 100）、`offset`。
- 返回 `media_info_list[]`：
  - `media_id` number、`drama_id` number、`name` string（如"xxx - 第1集"）、`description` string
  - `duration` number（秒）、`file_size` string（字节）、`create_time`、`expire_time` number
  - `cover_url`、`original_url`、`mp4_url`、`hls_url` string：均为临时链接（示例中 mp4/hls 可能为空串）
  - `audit_detail`：`{ status(0/1/2 驳回/3 通过/4 驳回重填), create_time, audit_time, reason, evidence_material_id_list[] }`
- 单集审核通过不代表剧目通过；能否取播放链接取决于**剧目**审核状态。
- 媒资里**没有集序号字段**；播放器的 `serialNo` 与媒资的对应关系官方没给（未核实，推测按 getdrama 的 `media_list` 顺序）。

## 获取媒资详细信息 getmedia

官方：<https://developers.weixin.qq.com/miniprogram/dev/server/API/minidrama/vod_media/api_getmedia>

- 请求：`{ "media_id": 28918028 }`；返回 `media_info`，字段同 listmedia 单项。

## 获取媒资播放链接 getmedialink（试看/预览用）

官方：<https://developers.weixin.qq.com/miniprogram/dev/server/API/minidrama/vod_media/api_getmedialink>

- 请求：
  - `media_id` number 必填
  - `t` number 必填：链接过期时间戳，最长不超过 2 小时后
  - `us` string：自定义链接标识（最终为"开发者标识-平台标识"），可用于区分渠道
  - `exper` number：试看时长（秒），不超过视频长度
  - `rlimit` number：最多几个不同 IP 播放，最大 9（官方建议别设 1，可设 3）
  - `whref` / `bkref` string：允许/禁止的 Referer 域名，1–10 条逗号分隔
- 返回 `media_info`：`media_id`、`duration`、`name`、`description`、`cover_url`、`mp4_url`、`hls_url`。
- 只有审核通过（剧目整体通过）的视频能取；链接是临时的，域名不固定，不要写死。
- **播放消耗本小程序的媒资流量资源包**（已核实 2026-12-27）：余额为 0 时 `getmedialink` 返回 `errcode 10090016`「流量资源包余额不足」，
  官方播放器则**不报任何错**（`onDataReport` 只有 LOAD/SHOW，没有 START_PLAY、VIDEO_ERROR），停在封面不动。
  排查"能进播放页但不播"时先用 `getmedialink` 取一集链接确认流量；上线前在公众平台「媒资管理」购买流量资源包并留意余量。

## 剧目授权（播放别人的剧时）

- 被授权方查自己被授权的剧：`/wxa/sec/vod/getauthorizedobjects`；账号授权 `/wxa/sec/vod/authorizeapp` 等（请求/返回字段未核实）。

## access_token（稳定版）

官方：<https://developers.weixin.qq.com/miniprogram/dev/server/API/mp-access-token/api_getstableaccesstoken.html>

- `POST https://api.weixin.qq.com/cgi-bin/stable_token`，JSON 请求体：
  - `grant_type` = `"client_credential"`、`appid`、`secret`（AppSecret，只放配置/环境变量）
  - `force_refresh` boolean 选填，默认 false
- 返回：`{ "access_token": string, "expires_in": number }`；`expires_in` ≤ 7200，未过期时重复调用返回同一 token 和剩余秒数。
- 与旧接口 `/cgi-bin/token` 的 token 完全隔离、互不影响。
- 限制：1 万次/分钟、50 万次/天；`force_refresh=true` 每天 25 次且需间隔 30 秒（会让旧 token 失效，慎用）。
- 普通模式下平台提前 5 分钟更新 token；存储空间至少留 512 字符。
- 缓存建议：后端集中缓存（如 Redis），按 `expires_in` 设过期并提前几分钟重新获取；只用普通模式。
- 错误码：`40013` appid 无效、`40125` secret 无效、`40164` IP 不在白名单、`45009` 超日限额、`45011` 超分钟限额。
