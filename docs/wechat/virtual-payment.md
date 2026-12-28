# 虚拟支付

> 以下内容核对自官方文档（2026-12 读取，主文档最后编辑于 2026-12-17）。标"未核实"的是官方没写清楚、需要联调确认的；标"报道"的来自媒体报道。
> 官方每个页面都有 `.md` 版本（把 `.html` 换成 `.md`，服务端 API 页面直接加 `.md`），读起来更方便。

## 为什么必须用、费用

官方：<https://developers.weixin.qq.com/miniprogram/dev/platform-capabilities/business-capabilities/virtual-payment.html>
运营指南：<https://developers.weixin.qq.com/community/minihome/doc/00002cf077cd4810fee42f4b865c01>
费率：<https://developers.weixin.qq.com/miniprogram/dev/platform-capabilities/business-capabilities/virtual-payment/devplan.html>

- 虚拟商品（代币、解锁、订阅、付费功能等）必须走虚拟支付，不能引导到 App/公众号/H5 支付。短剧属于"典型虚拟服务场景"，**须全终端接入**（Android、iOS、鸿蒙、Windows）。
- 只有虚拟类目的小程序，平台会关闭它在非 iOS 端的普通微信支付能力。
- 开通条件：已认证、主体为企业/事业单位/个体工商户。开通后得到一个新的微信支付二级商户号。结算 T+3。
- 短剧类目技术服务费（安卓/鸿蒙/Windows）：主动支付 5%（非视频号挂载），视频号挂载 10%，会员自动续费 10%。iOS 12%（全部是 Apple 佣金）。
- 「报道」：Apple 12% 从 2026-03-15 起生效（官方费率页只写"当前生效 12%"，没写日期）。
- 退款：支付后 180 天内退款会退还手续费，超过 180 天不退；`refund_order` 只能退 365 天内的订单。

## 公众平台里要人来配置的（MP → 虚拟支付）

- **基础配置**：查看 `offerId`、**现网 AppKey / 沙箱 AppKey**、发货订阅。
- **代币配置**：代币名称 + **兑换比例**。**代币一旦发布就不能修改**，名称要合规。
- **道具管理**：上传道具到开发版、发布到现网；也可以用 `/xpay/start_upload_goods` + `start_publish_goods` 接口（一次一个道具）。
  道具字段：`id`（≤20，字母数字 `_` `-`）、`name`（≤20）、`price`（分，>0）、`remark`、`item_url`（图片）。
- 代币和道具在 Android/iOS 两端通用。新发布的代币/道具大约 10 分钟后生效（错误码 -15014）。
- iOS 额外条件：要配置**小程序简称**（Apple 要显示 display name）。
- 消息推送地址：MP「开发 → 开发管理 → 消息推送配置」（URL、Token、EncodingAESKey、XML/JSON）。
  虚拟支付事件是不是还要在"基础配置 → 发货订阅"里另外开启：未核实。

## 客户端：wx.requestVirtualPayment

官方：<https://developers.weixin.qq.com/miniprogram/dev/api/payment/wx.requestVirtualPayment.html>

- 基础库 **≥ 2.19.2**，更低版本用 `wx.canIUse('requestVirtualPayment')` 判断。**不支持 Promise 风格**，插件里不能调用。
- 参数：
  - `mode`：`short_series_goods` 道具直购 | `short_series_coin` 代币充值
  - `signData`：**字符串**（`JSON.stringify` 之后的结果），字段：
    - `offerId` string 必填；`buyQuantity` number 必填（"购买数量"）；`env` number（0 现网，默认 0；1 沙箱）；`currencyType` 必填，只能是 `"CNY"`
    - `productId` string、`goodsPrice` number（分）：**只有道具直购时必填**；goodsPrice 必须和后台道具价格一致（否则 -15013）
    - `activitySellingPrice` number（分）：选填，优惠价，要和 goodsPrice 一起传
    - `outTradeNo` string 必填：8–32 位，只能用数字、字母和 `_-|*@`，不能以 `_` 开头，每个单号只能用一次
    - `attach` string 必填：透传，发货推送里会带回来
  - `paySig`、`signature`：见下面"签名"，**都在后端算好再下发**。
  - `success(res{errMsg})` / `fail(err{errMsg, errCode})` / `complete`
- 代币充值时 `buyQuantity` 指代币个数还是充值档位、实际扣多少钱（是否 = 数量 ÷ 兑换比例）：**未核实**，需要沙箱实测。
- `signData` 里没有 `platform` 字段。按设备自动路由：Android/鸿蒙/Windows 走微信支付，iOS 走 Apple 支付。
- Windows：要用 `wx.getSystemInfoSync().platform == 'windows'` 放行支付逻辑（官方示例同时判断 android 和 windows）。
- **success 回调可能丢失**（比如微信异常退出），不能作为到账依据，要以推送或轮询结果为准。
- fail 错误码：`-2` 用户取消，`-1` 支付失败，`-4` 风控拦截，`1001`/`-15001` 参数错误，`-15002` outTradeNo 重复（换新单号），
  `-15005` signature 错，`-15006` paySig 错，`-15007` session_key 过期，`-15008` 商户进件未完成，`-15009` 代币未发布，
  `-15010` 道具未发布，`-15011` 现网版本 env 只能是 0，`-15012` 关单（换新单号重试），`-15013` goodsPrice 错，
  `-15014` 刚发布还没生效（约 10 分钟），`-15016` signData 格式错，`-15018` 代币/道具审核不通过，`-15020` 操作太快，`-15021` 小程序被限频。

## iOS

- 用户条件：iOS 15+、微信 **8.0.68+**、只支持中国大陆 App Store 账户、**最低 1 元**。
- **Apple 支付不支持沙箱，只能用现网测试**。
- iOS 订单：`query_order` 可以直接查；只有 Apple 凭证号时用 `/xpay/query_order_id_by_ios_order` 反查（不能轮询，也不能批量调用）。
- Apple 不支持开发者主动退款。用户申请退款时会推送 `xpay_subscribe_ios_refund_query_notify`，要在 3 秒内应答
  `{result_code: 0 建议退 | 1 拒绝, result_info, evidence(必填)}`，连续 3 次没应答就交给 Apple 自己决定。退款成功后走 `xpay_refund_notify`。
- iOS 可以接入已核实；旧笔记里"2025-11 起开放"这个日期官方没写（只写了需要微信 8.0.68+）：未核实。

## 签名（paySig / signature）

官方：同主文档 2.5、2.6 节

- **支付签名**：`paySig = hex(HMAC_SHA256(key=AppKey, msg = uri + "&" + signData))`
  - 客户端调用：`uri` 固定是 `requestVirtualPayment`，`signData` 就是传给 wx 的那个字符串。
  - 服务端 API：`uri` 是路径本身（如 `/xpay/query_user_balance`，**不带 query**），`signData` 是 **POST body 原文**。
  - AppKey 按 `env` 选：`env=0` 用现网 AppKey，`env=1` 用沙箱 AppKey。
- **用户态签名**：`signature = hex(HMAC_SHA256(key=session_key, msg=signData 或 POST body))`。
  `session_key` **直接用 base64 字符串本身的 UTF-8 字节当密钥**（官方 Python 示例是 `session_key.encode('utf-8')`），不需要先解码。
- 签名用的 body 必须和真正发出去的 body **逐字节一致**，所以先序列化一次，签名和发送都用这一份。
- 官方测试向量（用来做单元测试，已用 Python 在本地复现通过）：
  - `uri="/xpay/query_user_balance"`，`body='{"openid": "xxx", "user_ip": "127.0.0.1", "env": 0}'`，`appkey="12345"`
    → `pay_sig = c37809f27c6d7fd1837ad2500a04512b66b34fd793a39a385fade56dca89a4b5`
  - 同一个 body，`session_key="9hAb/NEYUlkaMBEsmFgzig=="` → `signature = 089d9e8dc5d308977360c4b79ec600a93d736802802a807d634192328032f6c7`

## 服务端 API 通用规则

官方：<https://developers.weixin.qq.com/miniprogram/dev/server/API/VirtualPayment/api_query_user_balance>（各接口在同一目录下）

- `POST https://api.weixin.qq.com/xpay/<name>?access_token=..&pay_sig=..[&signature=..]`，body 是 JSON，金额单位是分。
- 需要 `signature`（也就是需要该用户**当前有效的 session_key**）的接口：`query_user_balance`、`currency_pay`、`cancel_currency_pay`。
  只需要 `pay_sig` 的：`present_currency`、`query_order`、`refund_order`、道具上传/发布、`download_bill` 等。
  `notify_provide_goods` 文档里只列了 `access_token`（是否也要 pay_sig：未核实）。
- 每个请求都要带 `env`（0 现网 / 1 沙箱），而且要和 AppKey 对应。
- 通用错误码：`-1` 系统错误，`268490001` openid 错，`268490002` 参数错，`268490003` 签名错，
  **`268490004` 重复操作（表示之前那次已经成功，赠送/代币支付会返回）**，`268490005` 已经退过款，`268490006` 代币不足，
  `268490008` 代币未发布，**`268490009` session_key 不存在或过期（让用户重新登录）**，`268490013` 核销状态的单不能退款，
  `268490014` 退款进行中（用同样参数重试），`268490015` 频率限制，`268490016` left_fee 和实际不符。

## 代币（泡泡）接口：余额由微信托管

- 代币余额**存在微信侧**。官方代币流程：下单 → `query_user_balance` → 余额不够就 `requestVirtualPayment(short_series_coin)` 充值 →
  收到推送或轮询 `query_order` 确认 → 再查余额 → `currency_pay` 扣代币 → 更新订单并发货。
- `query_user_balance` body `{openid, env, user_ip}` → `balance`（总余额，含赠送）、`present_balance`（赠送余额）、`sum_save`（累计充值）、
  `sum_present`、`sum_balance`、`sum_cost`、`first_save_flag`（是否满足首充活动）。
- `currency_pay` body `{openid, env, user_ip, amount(代币数), order_id, payitem, remark}` → `{order_id, balance, used_present_amount}`。
  - `payitem` 是字符串，如 `'[{"productid":"xx","unit_price":1,"quantity":1}]'`，会记到账户流水里。
  - `order_id` 就是幂等键：重复提交会返回 `268490004`，按成功处理。order_id 的格式限制：未核实（先按 8–32 位字母数字 `_-` 来生成）。
  - 文档把所有字段都标成"非必填"，实际都应该传。
- `cancel_currency_pay` body `{openid, env, user_ip, pay_order_id(原 currency_pay 的 order_id), order_id(退款单号), amount}`，是 currency_pay 的逆操作。
- `present_currency` body `{openid, env, order_id, amount}` → `{balance, order_id, present_balance}`。**不能按单号查询**，
  所以要一直重试到返回 `0` 或 `268490004` 为止。只需要 pay_sig，不需要用户登录态。
- 对充值单（现金单）调用 `refund_order` 时，微信侧代币会不会被同时扣回：**未核实**。

## 现金单接口（充值单、道具直购单）

- `query_order` body `{openid, env, order_id | wx_order_id}`（`order_id` = 客户端的 `outTradeNo`）→ `order{status, order_fee, paid_fee, left_fee, order_type, env_type(1 现网 2 沙箱), wx_order_id, wxpay_order_id, paid_time, provide_time, sett_state ...}`。
  - `status`：0 初始化，1 已创建，**2 已支付待发货**，3 发货中，**4 已发货**，5/8 退款中/退款完成，6 已关闭，7 退款失败。
  - `order_type`：0 普通支付，1 普通退款，7 iOS 支付，8 iOS 退款。
- `refund_order` body `{openid, order_id|wx_order_id, refund_order_id(8–32), left_fee, refund_fee, biz_meta, refund_reason("0".."5"), req_from("1".."3"), env}`，
  只是**启动**退款，之后用 query_order 查状态，或者等 `xpay_refund_notify`。
- `notify_provide_goods` body `{order_id | wx_order_id, env}`：只在推送没能成功时，用来手动把单子标成已发货（只能用于现金单）。
- 对账：`download_bill {begin_ds, end_ds}`（如 20230801）→ `url`（半小时有效，第一次调用只触发生成，之后轮询拿结果）；另外还有 `start_download_order`/`query_download_order`。

## 消息推送

官方：主文档 2.4 节；接收配置与加解密：<https://developers.weixin.qq.com/miniprogram/dev/framework/server-ability/message-push.html>

- 事件：`xpay_goods_deliver_notify`（道具现金支付成功，**会员订阅扣款成功也用这个**）、`xpay_coin_pay_notify`（代币）、`xpay_refund_notify`、
  `xpay_complaint_notify`、`xpay_wxpay_callback_notify`（风控）、`xpay_subscribe_ios_refund_query_notify`。
- `xpay_coin_pay_notify` 的触发时机：事件表里写的是"用户代币扣减成功后"，但时序图里它出现在**充值支付成功**那一步，
  载荷里也带 `WeChatPayInfo` 和金额（分）。所以它是充值到账通知还是 currency_pay 扣减通知：**未核实**，先当充值到账处理，联调时确认。
- 公共字段：`ToUserName`、`FromUserName`（固定是官方 openid，**不是用户**）、`CreateTime`、`MsgType=event`、`Event`、`OpenId`（用户）、`OutTradeNo`、`Env`。
  - 道具：`WeChatPayInfo{MchOrderNo, TransactionId, PaidTime}`（非微信支付渠道可能没有）、`GoodsInfo{ProductId, Quantity, OrigPrice, ActualPrice, Attach}`。
  - 代币：`WeChatPayInfo`，加上 `CoinInfo{Quantity, OrigPrice, ActualPrice, Attach}`。
  - 退款：`WxRefundId, MchRefundId, WxOrderId, MchOrderId, RefundFee, RetCode(0 成功), RetMsg, RefundStartTimestamp, RefundSuccTimestamp, RetryTimes`，iOS 还会带 `Attach, WxTransactionId`。
- 应答：JSON 推送回 `{"ErrCode":0,"ErrMsg":"success"}`，XML 推送回 `<xml><ErrCode>0</ErrCode><ErrMsg><![CDATA[success]]></ErrMsg></xml>`；
  回空串或 `success` 也算成功。**格式不对会重推，最多 15 次**（间隔 2、4、8、16…秒）。
  **先发货（落库）成功，再回 ErrCode 0**；回 ErrCode 0 就等于告诉微信"已发货"，订单状态会变成已发货。
- 通用限制：HTTP 状态码必须是 200，5 秒内要回包；安全模式下要校验 `msg_signature`，并用 AES-256-CBC 解密 `Encrypt`。
  （通用文档写"重试 3 次"，xpay 写的是"最多 15 次"，以 xpay 为准，所以处理逻辑必须幂等。）
- 推送和轮询（`query_order`）至少实现一个，官方建议两个都做。

## 沙箱与测试

- `env=1` 是沙箱，要用**沙箱 AppKey**；**现网版本小程序只能用 env=0**（否则 -15011），所以沙箱只能在开发版/体验版里用。
- iOS（Apple 支付）没有沙箱。会员订阅（安卓/鸿蒙）也不支持沙箱，env 只能是 0。

## 会员（后面再做）

- 单次购买会员 = 普通道具直购，不需要开通订阅。自动续费要发邮件申请（企业主体、上线 ≥ 90 天、DAU ≥ 1000；iOS 订阅要求 DAU ≥ 1 万）。
- 安卓/鸿蒙：<https://developers.weixin.qq.com/miniprogram/dev/platform-capabilities/business-capabilities/vips.html>
- iOS（`wx.requestAppleSubscribeSign`，微信 8.0.71+、基础库 3.16.1+）：<https://developers.weixin.qq.com/miniprogram/dev/platform-capabilities/business-capabilities/vip.html>
