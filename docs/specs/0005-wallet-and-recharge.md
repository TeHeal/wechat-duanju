# 0005 泡泡钱包、解锁付费集与充值

- 状态：已确认（AI 自主决定，2026-12-26）
- 相关：`docs/wechat/virtual-payment.md`；0004（播放与解锁）

## 决定：泡泡余额由微信托管（官方"代币"模式）

微信虚拟支付自带代币账户：充值（`short_series_coin`）后余额记在微信侧，后端用 `currency_pay` 扣币、`present_currency` 赠币、`query_user_balance` 查余额。
我们**不再记第二份余额**，只记自己的流水（每次扣币解锁、赠送、充值订单）用于展示和对账。理由：官方短剧方案就是这样设计的；双份余额必然对不上。
代价：查余额和扣币都要用户最新的 `session_key`（解锁加密本来就要），过期时返回 401 让前端重新登录后重试。

## 用户流程

1. 播放器进入付费集 → 解锁面板显示"第 N 集 X 泡泡"、当前余额。
2. 余额够：点「解锁本集」→ `POST /dramas/{id}/episodes/{no}/unlock` → 后端扣币、写解锁记录 → 返回新的 lockData → 面板交给 `pm.isCanPlay` 并关闭，继续播放。
3. 余额不够：解锁接口返回 402（带价格和余额）→ 面板显示「去充值」→ 通过 `pm.navigateTo` 打开充值页（播放器插件里不能直接调起支付）→ 充值成功后自动返回 → 面板刷新余额，用户再点解锁。
4. 「我的」显示余额，点进充值页；充值页有档位、余额、流水入口。

## 后端

### 接口

| 接口 | 说明 |
|---|---|
| `GET /wallet` | 余额 `balance`（含赠送）、`presentBalance` |
| `GET /wallet/packs` | 充值档位：`id`、`priceFen`、`coins`、`tag`（"热门"等） |
| `POST /wallet/recharge` `{packId}` | 生成充值参数：`mode`、`signData`、`paySig`、`signature`、`outTradeNo`；`devPay=true` 表示开发桩（见下） |
| `POST /wallet/recharge/{outTradeNo}/dev-pay` | 只在开发桩模式可用：直接到账，其他情况 404 |
| `GET /wallet/txns?cursor=` | 流水：类型（recharge / unlock / gift）、泡泡数、说明、时间 |
| `POST /dramas/{id}/episodes/{no}/unlock` | 泡泡解锁一集，返回 EpisodeAccess；已解锁直接返回；余额不足 402 |

### 规则

- 档位：按元定价 6 / 18 / 30 / 68 / 128 / 198，泡泡 = 元 × 兑换比例（配置 `pay.coin_ratio`，默认 100，必须与公众平台代币配置一致，发布后不能改）。
  `signData.buyQuantity` 填泡泡个数（官方未写明含义，沙箱实测后修正）。
- 扣币单号 `order_id` 由"用户 + 剧 + 集"确定性生成，重复请求得到同一单号，微信返回 268490004（已成功）按成功处理，不会重复扣。
- 扣币成功后写解锁记录（source=coin）；写记录失败时下次请求会因单号相同而不重复扣币、并补写记录。
- 充值单号 `outTradeNo`：`r` + 时间 + 随机，8–32 位；下单时记一条待支付流水，到账以推送（M5 第二步，需配置消息推送）或开发桩为准。
- 错误映射：268490006 余额不足 → 402；268490009 / -15007 session_key 过期 → 401；其他 → 503。
- 支付环境 `pay.env`：开发、体验用沙箱 1，现网必须 0（发布模式强制）。AppKey 按环境配置（`pay.app_key`），只放本地配置。

### 开发桩

debug 模式且没有配置 `pay.app_key` 时用内存钱包：充值接口返回 `devPay=true`，前端跳过微信支付、调 dev-pay 直接到账。用于本地调试和自动化截图；发布模式禁止。

## 小程序

- `services/wallet.ts`；`stores/wallet.ts` 保存余额（「我的」、解锁面板共用）。
- 解锁面板（charge-dialog）：余额、解锁按钮、余额不足时「去充值」。
- 分包 `packages/wallet`：`recharge`（档位网格、支付、成功自动返回）、`txns`（流水列表）。
- 支付：`wx.requestVirtualPayment`（回调风格包成 Promise），用户取消（-2）不提示错误。

## 验收

- 单元测试：签名与官方测试向量一致；扣币幂等；余额不足 402；解锁后 lockData 含该集；开发桩充值到账。
- e2e：充值页显示档位；开发桩充值后余额增加；解锁面板在余额够/不够时的两种状态截图。
- 真机（需要用户开通虚拟支付、提供沙箱 AppKey 和 offerId）：沙箱充值到账、扣币解锁继续播放。
