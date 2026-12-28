// 图标：name 对应 miniprogram/icons/ 下的文件名（Solar 图标，来源见仓库根目录 NOTICE），颜色跟随外层文字颜色。
// gradient：图标填品牌渐变，只用于少量品牌时刻（Tab 选中、会员皇冠等）。
Component({
  options: { virtualHost: true },
  properties: {
    name: { type: String, value: '' },
    size: { type: String, value: '44rpx' },
    gradient: { type: Boolean, value: false },
  },
})
