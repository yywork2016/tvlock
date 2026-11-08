const store = require('../../utils/store.js');
const fmt = require('../../utils/format.js');

// 与服务端 store.HealthPermissionKeys 顺序一致；逐项展示、逐项给排查建议。
// 借鉴 StudyOnTV 家长面板「设置 → 设备 → 管控能力」的权限清单思路。
const HEALTH_ITEMS = [
  { key: 'foreground_service', name: '管控服务', required: true, tip: '服务未运行，到点可能不弹学习页；确认电视已打开本应用并允许后台运行' },
  { key: 'overlay', name: '显示在其他应用上层', required: true, tip: '缺少悬浮窗权限，锁屏页无法覆盖播放器' },
  { key: 'usage_access', name: '使用情况访问', required: false, tip: '缺少后按亮屏时间计时，且无法准确识别系统设置' },
  { key: 'accessibility', name: '无障碍服务', required: true, tip: '缺少后不能及时识别应用切换与拦截系统设置' },
  { key: 'notifications', name: '通知权限', required: false, tip: 'Android 13+ 未授权时，常驻通知与到点提醒会被系统隐藏' },
  { key: 'battery_optimization_exempt', name: '电池优化豁免', required: false, tip: '未豁免时厂商可能清后台，建议加入电池优化白名单' },
  { key: 'autostart', name: '自启动 / 后台白名单', required: false, tip: '部分机型无法自动检测；开机后建议手动打开一次应用' },
  { key: 'device_admin', name: '设备管理员（防卸载）', required: false, tip: '可选增强项，缺失不影响锁屏，仅少了防卸载' },
];

// StudyOnTV docs/install.md 的 ADB 授权思路；这里只给可复制的排查命令，不代执行。
const ADB_COMMANDS = [
  'adb shell appops set com.kidslock.tv SYSTEM_ALERT_WINDOW allow',
  'adb shell appops set com.kidslock.tv GET_USAGE_STATS allow',
  'adb shell dumpsys deviceidle whitelist +com.kidslock.tv',
  'adb shell settings put secure enabled_accessibility_services com.kidslock.tv/com.kidslock.tv.service.LockAccessibilityService',
].join('\n');

const ACTIONS = [
  { key: 'lock', label: '立即锁定' },
  { key: 'release_parent_lock', label: '恢复管控' },
  { key: 'temp_unlock', label: '临时解锁' },
  { key: 'end_temp_unlock', label: '提前结束' },
  { key: 'switch_child', label: '切换孩子' },
  { key: 'refresh', label: '刷新状态' },
];

function shortId(value) {
  const text = String(value || '');
  if (!text) return '—';
  return text.length <= 14 ? text : text.slice(0, 6) + '…' + text.slice(-6);
}

function dayText(date) {
  const parts = String(date || '').split('-');
  return parts.length === 3 ? parts[1] + '/' + parts[2] : date || '—';
}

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
    edit: { visible: false, name: '', note: '' },
    children: [],
    infoRows: [],
    diagRows: [],
    health: null,
    release: null,
    usage: [],
    usageTotal: '0 分钟',
    actions: ACTIONS,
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
      const [commands, pin, health, usage, release] = await Promise.all([
        store.listCommands(this.data.id).catch(() => []),
        store.getPin().catch(() => ({ enabled: false })),
        store.deviceHealth(this.data.id).catch(() => null),
        store.deviceUsage(this.data.id, 7).catch(() => []),
        store.latestRelease(device.app_version || '').catch(() => null),
      ]);
      const rawState = device.state || {};
      const phase = fmt.phaseInfo(rawState.phase, device.online);
      const child = (device.children || []).find(item => item.id === rawState.child_id);
      const config = device.config || {};
      const limit = config.daily_limit_minutes;
      const profile = device.profile || {};
      const view = {
        id: device.id,
        name: device.name,
        model: device.model || 'Android TV 设备',
        brand: device.brand || '',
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
        note: profile.note || '',
        appVersion: device.app_version || '未上报',
      };
      this.setData({
        loading: false,
        view,
        pinEnabled: !!pin.enabled,
        children: device.children || [],
        infoRows: this.buildInfoRows(device),
        diagRows: this.buildDiagRows(device, health),
        health: this.buildHealth(health),
        release: this.buildRelease(release, device),
        usage: this.buildUsage(usage),
        usageTotal: fmt.durationText((usage || []).reduce((sum, item) => sum + (Number(item.watched_seconds) || 0), 0)),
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
        commands: (commands || []).map(item => ({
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

  buildInfoRows(device) {
    return [
      { key: '设备型号', value: [device.brand, device.model].filter(Boolean).join(' ') || '未上报' },
      { key: '系统版本', value: (device.android_version ? 'Android ' + device.android_version : '未上报') + (device.sdk_int ? '（SDK ' + device.sdk_int + '）' : '') },
      { key: 'TV 客户端', value: device.app_version || '未上报' },
      { key: '客户端标识', value: shortId(device.client_id) },
      { key: '绑定时间', value: device.created_at ? fmt.dateTime(device.created_at) : '—' },
      { key: '备注', value: (device.profile && device.profile.note) || '未填写' },
    ];
  },

  buildDiagRows(device, health) {
    const reported = health && health.health_at ? fmt.relativeTime(health.health_at) : 'TV 端未上报';
    return [
      { key: '连接状态', value: device.online ? '在线（WebSocket 已连接）' : '离线，指令会排队等待送达', tone: device.online ? 'ok' : 'warn' },
      { key: '最后同步', value: fmt.relativeTime(device.last_seen_at) },
      { key: '配置版本', value: 'v' + (device.config_version || 1) },
      { key: '绑定状态', value: device.status === 'bound' ? '已绑定' : (device.status || '未知') },
      { key: '能力快照', value: reported },
    ];
  },

  buildHealth(health) {
    const reported = health && health.health ? health.health : null;
    const permissions = (reported && reported.permissions) || {};
    const stale = !!(health && health.health_stale);
    const items = HEALTH_ITEMS.map(item => {
      const has = Object.prototype.hasOwnProperty.call(permissions, item.key);
      const granted = permissions[item.key] === true;
      return {
        key: item.key,
        name: item.name,
        required: item.required,
        label: !has ? '未上报' : granted ? '已开启' : '未开启',
        tone: !has ? 'muted' : granted ? 'ok' : item.required ? 'danger' : 'warn',
        tip: !has ? 'TV 客户端较旧，升级后会自动上报该项状态' : granted ? '' : item.tip,
        showTip: has && !granted,
      };
    });
    const missing = items.filter(item => item.tone === 'danger' || item.tone === 'warn').length;
    return {
      hasReport: !!reported,
      stale,
      reportedText: health && health.health_at ? fmt.relativeTime(health.health_at) : '',
      items,
      missing,
      summary: !reported ? '这台电视还没有上报管控能力，升级 TV 客户端后自动出现'
        : stale ? '能力快照已超过 10 分钟未更新，状态可能不是最新'
          : missing ? (missing + ' 项需要关注，按下方提示逐项排查') : '全部已开启，管控能力正常',
      summaryTone: !reported || stale ? 'muted' : missing ? 'warn' : 'ok',
    };
  },

  buildRelease(data, device) {
    if (!data || !data.latest) {
      return { hasRelease: false, available: false, text: '运营尚未发布 TV 客户端版本', current: device.app_version || '未上报' };
    }
    const latest = data.latest;
    const available = data.update_available === true;
    return {
      hasRelease: true,
      available,
      force: data.force_update === true,
      version: latest.version || '',
      notes: latest.notes || '暂无更新说明',
      current: data.current_version || device.app_version || '未上报',
      downloadUrl: latest.download_url || '',
      sha256: latest.sha256 || '',
      text: available ? ('发现新版本 ' + (latest.version || '')) : '已是最新版本',
      tone: available ? (data.force_update === true ? 'danger' : 'warn') : 'ok',
    };
  },

  buildUsage(items) {
    const list = Array.isArray(items) ? items : [];
    let max = 600;
    list.forEach(item => {
      const seconds = Number(item.watched_seconds) || 0;
      if (seconds > max) max = seconds;
    });
    return list.map(item => {
      const seconds = Number(item.watched_seconds) || 0;
      return {
        date: dayText(item.date),
        secondsText: fmt.durationText(seconds),
        sessions: Number(item.sessions) || 0,
        offline: Number(item.offline_sessions) || 0,
        width: seconds > 0 ? Math.max(4, Math.round(seconds / max * 100)) : 0,
      };
    });
  },

  goRules() {
    wx.navigateTo({ url: '/pages/rules/rules?id=' + this.data.id });
  },

  openEdit() {
    this.setData({
      edit: {
        visible: true,
        name: this.data.view && this.data.view.name ? this.data.view.name : '',
        note: (this.data.view && this.data.view.note) || '',
      },
    });
  },

  closeEdit() {
    this.setData({ 'edit.visible': false });
  },

  onNameInput(event) {
    this.setData({ 'edit.name': event.detail.value });
  },

  onNoteInput(event) {
    this.setData({ 'edit.note': event.detail.value });
  },

  async saveEdit() {
    const name = String(this.data.edit.name || '').trim();
    if (name.length > 24) {
      wx.showToast({ title: '名称最多 24 个字', icon: 'none' });
      return;
    }
    if (String(this.data.edit.note || '').length > 100) {
      wx.showToast({ title: '备注最多 100 个字', icon: 'none' });
      return;
    }
    try {
      await store.updateDeviceProfile(this.data.id, { name, note: String(this.data.edit.note || '').trim() });
      this.setData({ 'edit.visible': false });
      wx.showToast({ title: '设备信息已保存', icon: 'success' });
      await this.refresh();
    } catch (error) {
      wx.showToast({ title: error.message || '保存失败', icon: 'none' });
    }
  },

  copyAdb() {
    wx.setClipboardData({ data: ADB_COMMANDS });
  },

  copyReleaseUrl() {
    if (!this.data.release || !this.data.release.downloadUrl) return;
    wx.setClipboardData({ data: this.data.release.downloadUrl });
  },

  onActionTap(event) {
    const key = event.currentTarget.dataset.key;
    if (key === 'refresh') {
      this.refresh();
      wx.showToast({ title: '正在刷新', icon: 'none' });
      return;
    }
    if (key === 'switch_child') {
      this.openSwitchChild();
      return;
    }
    if (key === 'temp_unlock') {
      this.sendCommand(key, { minutes: 10 }, '临时解锁');
      return;
    }
    const label = (ACTIONS.find(item => item.key === key) || {}).label || '指令';
    this.sendCommand(key, {}, label);
  },

  openSwitchChild() {
    const children = this.data.children || [];
    if (!children.length) {
      wx.showToast({ title: '还没有孩子档案', icon: 'none' });
      return;
    }
    wx.showActionSheet({
      itemList: children.map(item => item.name || '孩子'),
      success: res => {
        const child = children[res.tapIndex];
        if (child) this.sendCommand('switch_child', { child_id: child.id }, '切换孩子');
      },
      fail: () => {},
    });
  },

  async sendCommand(type, payload, label) {
    wx.showLoading({ title: '下发中…' });
    try {
      const result = await store.sendCommand(this.data.id, type, payload || {}, 600);
      wx.hideLoading();
      const delivered = result && (result.status === 'delivered' || result.status === 'acked');
      wx.showToast({ title: delivered ? label + '已送达' : label + '已排队', icon: 'none' });
      setTimeout(() => this.refresh(), 900);
    } catch (error) {
      wx.hideLoading();
      wx.showToast({ title: error.message || '下发失败', icon: 'none' });
    }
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
