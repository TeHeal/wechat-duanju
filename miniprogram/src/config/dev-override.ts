// 真机预览用的开发版后端地址覆盖。
// 仓库里始终为空字符串；scripts/preview.sh 生成预览二维码时临时写入本机局域网地址，预览完自动还原。
// 只在开发版生效，体验版、正式版永远用 env.ts 里的地址。
export const DEV_API_OVERRIDE = ''
