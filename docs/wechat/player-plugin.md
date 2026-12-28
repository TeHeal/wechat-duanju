# 短剧播放器插件

> 以下内容均核对自官方文档（2026-12 读取）。标"未核实"的是官方页面没写清楚、需要实测的。

## 引入与配置

官方：<https://developers.weixin.qq.com/miniprogram/dev/platform-capabilities/industry/videoplayer.html>

- 插件 AppID：`wx94a6522b1d640c3b`。公众平台「设置 → 第三方设置 → 插件管理 → 添加插件」，或开发者工具 Console 里点「添加插件」。
- 前提：播放方小程序要有提审方（`srcAppid`）的剧目授权或账号授权（播放方与提审方是同一个小程序时是否免授权：未核实）。
- 基础库建议 **3.1.5 及以上**。
- `app.json`（`version` 官方要求填 `"latest"`；插件名必须与 `requirePlugin('playlet-plugin')` 一致）：

  ```json
  {
    "plugins": {
      "playlet-plugin": {
        "version": "latest",
        "provider": "wx94a6522b1d640c3b",
        "genericsImplementation": {
          "playlet": {
            "charge-dialog": "/components/charge-dialog/charge-dialog",
            "open-area-left": "/components/open-area-left/open-area-left",
            "open-area-left-side": "/components/open-area-left-side/open-area-left-side"
          }
        }
      }
    }
  }
  ```
  - `charge-dialog` 同时要在 `app.json` 的 `usingComponents` 里声明；在分包引入插件时，充值组件也要放在该分包内。
  - 用 uniapp 等框架时组件可能被裁掉：建一个空页面在 `usingComponents` 里引用这些组件。
- 调试：`app.json` 不要开 `"lazyCodeLoading": "requiredComponents"`，否则可能黑屏或报 `Plugin module "__wx__/plugin-private-api" is not defined`。

## 跳转播放页

- `plugin-private://wx94a6522b1d640c3b/pages/playlet/playlet?dramaId=..&srcAppid=..&serialNo=..&extParam=..`
  - `dramaId` 必填：媒资管理提审的剧目 ID（插件侧是 string，服务端 API 里 `drama_id` 是 number）。
  - `srcAppid` 必填：提审方（上传剧目的）小程序 AppID。
  - `serialNo` 选填：第几集，从 1 开始，**不是**媒资管理的 `mediaNo`/`media_id`；不传则从上次看到的集继续。
  - `extParam` 选填：先 `encodeURIComponent`；`getInfo()` 能取回，分享时会带上。
- 投放链接同上（不带 `serialNo`）。旧链接可 `redirectTo` 到播放页。
- 插件页里不能用 `wx.navigateTo` 等，改用 `pm.navigateTo/navigateBack/redirectTo/switchTab/reLaunch`（参数同 wx 接口，需用户至少点击过页面）。

## 核心接口

官方：<https://developers.weixin.qq.com/miniprogram/dev/platform-capabilities/industry/videoplayer-interface.html>

- `const playletPlugin = requirePlugin('playlet-plugin')`
- `playletPlugin.onPageLoad(func)`：播放页 onLoad，在 `App.onLaunch` 里注册；`func(info)`，`info.playerId` 用来取管理器。
- `playletPlugin.PlayletManager.getPageManager(playerId)` → `pm`（下面的方法都在 `pm` 上）。
- `playletPlugin.getShareParams()` → Promise；仅当首个页面就是播放页（分享卡片、二维码、投流）时 resolve，否则 reject `{err:'首个页面不是播放器页面'}`。返回里 `extParam` 需 `decodeURIComponent`。
- `playletPlugin.getPluginVersion()`、`playletPlugin.setLoggerConfig({ info, debug, log, warn, error })`。
- `pm.getInfo()` → `{ playerId, srcAppid, dramaId, serialNo, extParam, ...路径上其他参数 }`。
- `pm.setCanPlaySerialList({ serialList?, data?, freeList? })`：初始化解锁状态；`serialList` 与 `data`（加密串）二选一。
  - `SerialItem`：`{ start_serial_no: number, end_serial_no: number(含), status: 1 已解锁 | 2 未解锁 }`
  - `FreeItem`：`{ start_serial_no, end_serial_no }`，只改目录 UI，不真正解锁。
- `pm.onCheckIsCanPlay(func)`：进入未解锁集时触发，参数 `{ serialNo: number, isRetry: boolean, needToCancelAdTimer: boolean }`。
  - `isRetry`：解密失败（如 session_key 过期）时插件会重试一次再触发。
- `pm.isCanPlay({ serialNo, serialList? | data? | useLastStatus? })`：必须调用以消除 loading。`useLastStatus: true` 表示维持未解锁，可不传列表（免开发激励广告解锁时不可用）。
- 充值弹窗：`pm.showChargeDialog()` / `hideChargeDialog()`；`onShowChargeDialog/offShowChargeDialog`、`onHideChargeDialog/offHideChargeDialog`；
  `updateChargeDialogHeight({ height })`；`updateChargeDialogInfo({ isTransparentBackground, isDestroyOnHide, maskTransparent, maskClosable(默认 true) })`。
- 自定义事件：`pm.onCustomEvent(name, func)` / `offCustomEvent(name, func)` / `emitCustomEvent(name, args)`，用于充值组件与 App 通信。
- 其他：`play()`、`pause()`、`onBack(func)`（回调里不能调 wx 路由）、`changeDrama({ queryString: 'srcAppid=..&dramaId=..' })`、
  `setFreeList({ list })`、`setVideoOption({ objectFit, aspectRatio, loop })`、`setVisualEffectOnCapture`（默认 hidden 防录屏）、
  `setCustomer({ isShow })`、`setActivityInfo({ url, logo })`、`updateOpenArea({...})`、`setPageOrientationPortrait()`。
- 广告解锁：`setUseAdUnlock({ list: FreeItem[] })` + `onUseAdUnlock(func)`。
- 未解锁预览：`startBackgroundPreview({ loop, mask, muted })` / `stopBackgroundPreview()`（会消耗流量、有泄露链接风险）。

## 充值组件 charge-dialog（我们实现）

- 渲染在半屏弹窗内，有最大高度，超出用 `scroll-view`；数据要提前取好，避免弹出后高度变化。
- 插件传入属性：`playerId: String`、`srcAppid: String`、`dramaId: String`、`serialNo: Number`、`extParam: String`；用 `observers.serialNo` 响应切集。
- 组件里不能在 wxml 绑事件给页面，只能用 `pm.emitCustomEvent`。

## 解锁数据加密（本项目采用）

官方：<https://developers.weixin.qq.com/miniprogram/dev/platform-capabilities/industry/videoplayer.html>（3.2.7 数据加密方案）

- 明文 `LockDataReq` 的 JSON：
  - `openid` string：当前用户 openid
  - `src_appid` string：提审方 AppID
  - `drama_id` string：剧目 ID（**字符串**）
  - `serial_list` SerialItem[]
  - `data_expire_at` number：过期时间戳（秒），建议当前 +2 小时
- 算法：AES-128-ECB；密钥 = `session_key` 的前 16 字节（不足 16 字节后面补零）；密文 base64（标准，含 `+/=`）。**只在后端做。**
- 填充：官方未写明；用官方示例密文解密实测为 **PKCS#7**（已核实）。
- 官方示例密钥是普通字符串、直接取前 16 个字符；真实 `session_key` 是 base64 串，"前 16 字节"是取 base64 字符串本身还是解码后的 16 字节，官方未说明 → **未核实，需联调确认**（错了会报 21003）。
- 必须用该用户**最新**的 session_key；用户重新 `wx.login` 后旧 key 失效。
- 接入"免开发激励视频广告解锁"时必须用加密方案。
- 后台返回码（`onDataReport` 的 `REQUEST_ERROR.ret`）：`1` dramaId/srcAppid 错，`21000` 未授权，`21001` 用户 sessionkey 不存在，
  `21002` 未 base64，`21003` 解密失败，`21004` 明文非法 JSON/字段类型错，`21005` openid/src_appid/drama_id 为空，
  `21006` 播放器入参与加密包不一致，`21007` openid 无效，`21009` 商家流量不足。

## 数据上报 onDataReport

- `pm.onDataReport(func)`，回调参数含 `event` 及公共字段：`playerId`、`srcAppid`、`extParam`、`serialNo`、`playTime`、`duration`、`totalCount`。
- 常用事件：`LOAD`、`SHOW`、`START_PLAY`、`UNLOAD_OR_HIDE {type:1 unload|2 hide}`、`VIDEO_END`、`VIDEO_ERROR {error}`、
  `VIDEO_REMOVED`（已下架）、`CHANGE_SERIAL {isFinish, slideType:1 自动|2 滑动|3 选集}`、`SHARE {shareType:1 好友|2 海报, shareId}`、
  `WATCH_TIME {type, playTime, duration}`（type：1 unload、2 hide、3 集结束、5 切集、6 暂停）、`TAP_UNLOCK`、`SERIAL_LOCK`、
  `REQUEST_ERROR {ret}`、`DRAMA_STATUS_INVALID {type:1 未授权|2 已下架}`、`LIKE/UNLIKE`、`CHANGE_SPEED`、`VIDEO_PAUSE {reason}`。
  完整列表见官方 4.4 节。

## 分享

- `pm.setDramaFlag({ share: true, withShareTicket: true })`：分享默认开；小程序分享受限时只剩海报。
- 海报需先在 MP「设置 → 基本设置 → 服务内容声明 → 用户隐私保护指引」勾选"相册（仅写入）"。
- `pm.setExtParam(str)`：插件会 `encodeURIComponent`，读取时要 decode。
- 每次分享在 path 上带 `shareId`，同时通过 `SHARE` 事件上报；从卡片回来时用 `getShareParams()` 取回。
- 分享组件：`"playlet-share": "plugin://playlet-plugin/share"`，属性 `imageUrl`、`title`、`shareExt`。

## 插件附带组件

- 最近观看：`plugin://playlet-plugin/recent-list`（`showHeader`、`url`，事件 `tapempty`、`click`）。
- 刷剧：`plugin://playlet-plugin/drama-feed-list`（`autoplay`、`mode="custom-list"` + `custom-list=[{dramaId, srcAppid}]`；
  事件 `videoPlay/videoPause/videoEnded/videoError/change/watchFullDrama/willReachEnd/reachEnd`；只播第一集）。

官方代码示例：<https://developers.weixin.qq.com/s/aswCzvmR8Q89>
