const store = require('../../utils/store.js');
const fmt = require('../../utils/format.js');

Page({
  data: {
    id: '',
    loading: true,
    error: '',
    view: null,
    configRows: [],
    commands: [],
    pinEnabled: false,
    sheet: { visible: false, pin: '' },
  },

  onLoad(options) {
    this.setData({ id: options.id || '' });
  },

  onShow() {
    this.refresh();
  },

  onPullDownRefresh() {
    this.refresh().then(() => wx.stopPullDownRefresh());
  },

  async refresh() {
    if (!this.data.id) {
      this.setData({ loading: false, error: '缺少设备 ID' });
      return;
    }
    this.setData({ loading: true, error: '' });
    try {
      const device = await store.getDevice(this.data.id);
      const commands = await store.listCommands(this.data.id);
      const pin = await store.getPin();
      const rawState = device.state || {};
      const phase = fmt.phaseInfo(rawState.phase, device.online);
      const child = (device.children || []).find(item => item.id === rawState.child_id);
      const config = device.config;
      const limit = config.daily_limit_minutes;
      const view = {
        id: device.id,
        name: device.name,
        model: device.model || 'Android TV 设备',
        brand: device.brand,
        online: device.online,
        onlineLabel: device.online ? '在线' : '离线',
        onlineTone: device.online ? 'ok' : 'muted',
        phaseLabel: phase.label,
        phaseTone: phase.tone,
        phaseDesc: phase.desc,
        remainingText: phase.key === 'watching' ? fmt.clock(fmt.remainingSeconds(rawState)) : '--:--',
        dailyUsedText: fmt.durationText(rawState.daily_used_seconds || 0),
        dailyLimitText: limit > 0 ? limit + ' 分钟' : '不限',
        lastSeenText: fmt.relativeTime(device.last_seen_at),
        childName: child ? child.name + ' · ' + fmt.gradeName(child.grade) : '未选择档案',
        configVersion: device.config_version,
      };
      this.setData({
        loading: false,
        view,
        pinEnabled: pin.enabled,
        configRows: [
          { key: '单次解锁时长', value: (config.unlock_minutes || 10) + ' 分钟' },
          { key: '每日总时长上限', value: limit > 0 ? limit + ' 分钟' : '不限' },
          { key: '启用科目', value: (config.subjects || []).map(fmt.subjectName).join(' / ') || '未设置' },
          { key: '解锁条件', value: config.required_correct > 0 ? '连续答对 ' + config.required_correct + ' 题' : '答对 1 题' },
          { key: '乱按折减', value: config.wrong_reduction ? '开启（每错 -' + ((config.penalty && config.penalty.minutes_per_wrong) || 2) + ' 分钟）' : '关闭' },
          { key: '答错展示解析', value: config.show_explanation ? '展示' : '不展示' },
          { key: '错题复习 / 冷静期', value: (config.wrong_review ? '开' : '关') + ' / ' + (config.cooldown ? '开' : '关') },
          { key: '剩余时间显示', value: config.show_timer === 'hidden' ? '不显示' : config.show_timer === 'final60' ? '最后 1 分钟' : '始终显示' },
        ],
        commands: commands.map(item => ({
          id: item.id,
          label: fmt.commandLabel(item.type),
          time_text: fmt.relativeTime(item.created_at),
          status_label: item.status === 'acked' ? '已执行'
            : item.status === 'failed' ? (item.failure_text || '设备不支持或执行失败')
              : item.status === 'delivered' ? '已送达'
                : item.status === 'pending' ? '待送达' : '已过期',
          tone: item.status === 'acked' ? 'ok'
            : item.status === 'failed' ? 'danger'
              : item.status === 'pending' ? 'warn' : 'muted',
        })),
      });
    } catch (error) {
      this.setData({ loading: false, error: error.message || '加载失败' });
    }
  },

  goRules() {
    wx.navigateTo({ url: '/pages/rules/rules?id=' + this.data.id });
  },

  openUnbind() {
    this.setData({ sheet: { visible: true, pin: '' } });
  },

  closeSheet() {
    this.setData({ 'sheet.visible': false });
  },

  onPinInput(event) {
    this.setData({ 'sheet.pin': event.detail.value });
  },

  async confirmUnbind() {
    if (!this.data.pinEnabled) {
      // 没有 PIN 时解绑等于「零门槛」，先引导家长补上口令再回来操作。
      wx.showModal({
        title: '请先设置家长 PIN',
        content: '解绑电视需要校验家长 PIN。当前尚未设置，先去「我的 - 家长 PIN」设一个 6 位数字。',
        confirmText: '去设置',
        success: res => {
          if (res.confirm) {
            this.setData({ 'sheet.visible': false });
            wx.switchTab({ url: '/pages/mine/mine' });
          }
        },
      });
      return;
    }
    if (this.data.pinEnabled) {
      try {
        const result = await store.verifyPin(this.data.sheet.pin);
        if (!result.valid) {
          wx.showToast({ title: '家长 PIN 不正确', icon: 'none' });
          return;
        }
      } catch (error) {
        wx.showToast({ title: error.message || '校验失败', icon: 'none' });
        return;
      }
    }
    try {
      await store.unbindDevice(this.data.id);
      this.setData({ 'sheet.visible': false });
      wx.showToast({ title: '设备已解绑', icon: 'success' });
      setTimeout(() => wx.navigateBack(), 700);
    } catch (error) {
      wx.showToast({ title: error.message || '解绑失败', icon: 'none' });
    }
  },
});
