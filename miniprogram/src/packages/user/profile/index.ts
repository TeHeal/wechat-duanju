// 编辑头像昵称：头像用微信「选择头像」，昵称输入框 type="nickname"（微信自带昵称填写与安全检测）。
import { session, setUser } from '../../../stores/session'
import { updateProfile, uploadAvatar } from '../../../services/user'
import type { ProfilePatch } from '../../../services/user'
import { toastError } from '../../../services/errors'
import { toast } from '../../../utils/feedback'

Page({
  data: {
    avatar: '',
    nickname: '',
    dirty: false,
    saving: false,
  },
  // 选中但还没上传的本地头像
  pendingAvatar: '',
  onLoad() {
    const u = session.get().user
    this.setData({ avatar: u?.avatarUrl ?? '', nickname: u?.nickname ?? '' })
  },
  onChooseAvatar(e: WechatMiniprogram.CustomEvent<{ avatarUrl: string }>) {
    this.pendingAvatar = e.detail.avatarUrl
    this.setData({ avatar: e.detail.avatarUrl, dirty: true })
  },
  onNicknameInput(e: WechatMiniprogram.CustomEvent<{ value: string }>) {
    const nickname = e.detail.value
    if (nickname === this.data.nickname) return
    this.setData({ nickname, dirty: true })
  },
  async onSave() {
    const nickname = this.data.nickname.trim()
    if (!nickname) {
      toast('昵称不能为空')
      return
    }
    this.setData({ saving: true })
    try {
      const patch: ProfilePatch = {}
      if (this.pendingAvatar) patch.avatarUrl = await uploadAvatar(this.pendingAvatar)
      if (nickname !== (session.get().user?.nickname ?? '')) patch.nickname = nickname
      setUser(await updateProfile(patch))
      this.pendingAvatar = ''
      toast('保存成功', 'success')
      setTimeout(() => wx.navigateBack(), 800)
    } catch (err) {
      toastError(err, 'profile.save')
    } finally {
      this.setData({ saving: false, dirty: false })
    }
  },
})
