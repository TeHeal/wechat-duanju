// 客服与帮助：常见问题（ui-cell 列表，点开看答案）+ 底部操作栏里的微信在线客服（button open-type=contact）。
interface Faq {
  q: string
  a: string
  icon: string // 问题前的图标
  tone: string // 图标底色，对应 ui-cell 的 icon-tone
}

const FAQS: Faq[] = [
  { q: '怎么解锁付费的剧集？', a: '播放到付费集时会弹出解锁面板：泡泡够就点「解锁本集」，不够可以先充值，也可以开通会员，会员有效期内全部剧集直接看。', icon: 'lock', tone: 'primary' },
  { q: '充值成功了，泡泡没到账怎么办？', a: '到账一般只要几秒。请先回到「我的」看看余额（每次打开都会刷新）；超过 10 分钟还没到账，请点下方「联系在线客服」，告诉我们充值时间和金额。', icon: 'bubble', tone: 'coin' },
  { q: '会员会自动续费吗？', a: '不会。会员是单次购买，到期后不会自动扣费；续费时从原到期日往后顺延，不会浪费剩余天数。', icon: 'vip', tone: 'vip' },
  { q: '已经解锁的剧集能看多久？', a: '一直可以看，不限次数。换手机也没关系，用同一个微信登录即可。', icon: 'play', tone: 'accent' },
  { q: '看到一半退出了，怎么接着看？', a: '在「追剧 → 最近观看」里点「继续看」，会从你上次看到的那一集开始播放。', icon: 'history', tone: 'primary' },
  { q: '泡泡或会员可以退款吗？', a: '泡泡和会员属于虚拟商品，购买后一般不支持退款。如遇重复扣款、未成年人误充值等特殊情况，请联系在线客服处理。', icon: 'wallet', tone: 'coin' },
]

Page({
  data: { faqs: FAQS, open: -1 },
  onToggle(e: WechatMiniprogram.CustomEvent) {
    const i = Number(e.currentTarget.dataset.i)
    this.setData({ open: this.data.open === i ? -1 : i })
  },
})
