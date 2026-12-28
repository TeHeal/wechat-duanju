// 组件演示页（仅开发版入口）：用于截图检查基础组件在浅色主题下的效果。
import { ApiError, humanize } from '../../../services/errors'
import { toast } from '../../../utils/feedback'

Page({
  data: {
    loading: false,
    followed: false,
    notes: ['会员为单次购买，到期不会自动续费', '会员为虚拟商品，开通后不支持退款'],
    sheet: false,
    tab: 0,
    tabs: [
      { key: 'a', label: '精选' },
      { key: 'b', label: '排行' },
      { key: 'c', label: '新剧' },
      { key: 'd', label: '完结' },
      { key: 'e', label: '甜宠' },
      { key: 'f', label: '逆袭' },
    ],
    swatches: [
      { name: '--color-primary', label: '主色' },
      { name: '--color-accent', label: '丁香紫' },
      { name: '--gradient-brand', label: '品牌渐变' },
      { name: '--color-coin', label: '泡泡' },
      { name: '--color-vip', label: '会员' },
      { name: '--color-success', label: '成功' },
      { name: '--color-warning', label: '警告' },
      { name: '--color-danger', label: '危险' },
      { name: '--color-text-1', label: '主文字' },
      { name: '--color-text-3', label: '辅助' },
      { name: '--color-bg', label: '页面底' },
      { name: '--color-surface-muted', label: '占位' },
    ],
    icons: ['feed', 'feed-fill', 'theater', 'theater-fill', 'follow', 'follow-duo', 'mine', 'mine-fill', 'vip-fill', 'edit', 'gift', 'play', 'search', 'bubble', 'bubble-fill', 'vip', 'lock', 'history', 'wallet', 'service', 'doc', 'setting', 'refresh', 'check', 'close', 'plus', 'alert', 'network', 'image'],
    networkError: humanize(ApiError.network('request:fail timeout')),
    faultError: humanize(new ApiError('http', 500, 500, 'internal')),
  },
  onPress() {
    toast('点击了')
  },
  onReady() {
    // 预览解锁面板的两种状态：余额够 / 不够（价格由播放器传入，这里手动设置）
    const set = (id: string, price: number) => (this.selectComponent(id) as unknown as { setPrice?: (p: number) => void } | null)?.setPrice?.(price)
    set('#charge-ok', 40)
    set('#charge-lack', 99999)
  },
  onFollow() {
    this.setData({ followed: !this.data.followed })
  },
  onLoadingPress() {
    this.setData({ loading: true })
    setTimeout(() => this.setData({ loading: false }), 1500)
  },
  onTab(e: WechatMiniprogram.CustomEvent<{ index: number }>) {
    this.setData({ tab: e.detail.index })
  },
  openSheet() {
    this.setData({ sheet: true })
  },
  closeSheet() {
    this.setData({ sheet: false })
  },
})
