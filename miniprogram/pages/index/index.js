const store = require('../../utils/store.js');
const fmt = require('../../utils/format.js');
const realtime = require('../../utils/realtime.js');
const { TEMP_MINUTES } = require('../../config.js');

const ACTIONS = [
  { key: 'lock', label: '立即锁定', emoji: '🔒' },
  { key: 'verify', label: '发起验证', emoji: '📝' },
  { key: 'temp_unlock', label: '临时解锁', emoji: '⏱️' },
  { key: 'release_parent_lock', label: '解除锁定', emoji: '🔓' },
];

const CONFIRM = {
  lock: { title: '立即锁定电视？', desc: '将结束本次观看，电视显示家长暂停遮罩，不出题、不答题，直到你解除。' },
  verify: { title: '发起一次验证？', desc: '电视插入一题并暂停倒计时；答对恢复原剩余时间，答错结束本次观看。' },
  temp_unlock: { title: '临时解锁多久？', desc: '无需答题直接观看，到点自动锁定，可提前结束。' },
  release_parent_lock: { title: '解除家长锁定？', desc: '电视回到普通锁屏答题，不会直接开始观看。想直接观看请使用临时解锁。' },
};

Page({
  data: {
    loading: true,
    error: '',
    badge: '演示数据',
    notice: '',
    hasDevices: false,
    primary: null,
    otherDevices: [],
    actions: [],
    report: null,
    attempts: [],
    commandStateText: '',
    sheet: {
      visible: false,
      key: '',
      title: '',
      desc: '',
      showMinutes: false,
      minutes: 10,
      minuteOptions: TEMP_MINUTES,
    },
  },

  onLoad() {
    this.tickTimer = null;
    this.pollTimer = null;
    this.syncTimer = null;
    this.lastSyncRefreshAt = 0;
  },

  onShow() {
    this.refresh();
    this.startTimer();
    this.startSync();
  },

  onHide() {
    this.stopTimer();
    realtime.disconnect();
  },

  onUnload() {
    this.stopTimer();
    realtime.disconnect();
  },

  startSync() {
    if (store.isDemo()) return;
    const connected = realtime.connect(() => this.onRealtimeEvent());
    this.scheduleSyncPoll(connected ? 45000 : 20000);
  },

  scheduleSyncPoll(delay) {
    if (this.syncTimer) clearTimeout(this.syncTimer);
    this.syncTimer = setTimeout(() => {
      this.refresh();
      this.scheduleSyncPoll(realtime.isConnected() ? 45000 : 20000);
    }, delay);
  },

  onRealtimeEvent() {
    const now = Date.now();
    if (now - (this.lastSyncRefreshAt || 0) < 1200) return;
    this.lastSyncRefreshAt = now;
    this.refresh();
  },

  onPullDownRefresh() {
    this.refresh().then(() => wx.stopPullDownRefresh());
  },

  async refresh() {
    this.setData({ loading: true, error: '' });
    try {
      await store.getSession();
      const devices = await store.getDevices();
      const views = devices.map(device => this.prepareDevice(device));
      const primary = views.length ? views[0] : null;
      const childId = primary && primary.stateChildId ? primary.stateChildId : '';
      const report = await store.todayReport(childId);
      let attempts = [];
      try {
        attempts = await store.recentAttempts(childId, 5);
      } catch (error) {
        attempts = [];
      }
      this.setData({
        loading: false,
        badge: store.getBadge(),
        notice: store.getLocalDataNotice(),
        hasDevices: !!primary,
        primary,
        otherDevices: views.slice(1),
        actions: primary ? this.prepareActions(primary) : [],
        report: {
          answer_count: report.answer_count,
          correct_rate: report.correct_rate + '%',
          watched_text: fmt.durationText(report.watched_seconds),
          unlock_count: report.unlock_count,
        },
        attempts,
      });
    } catch (error) {
      this.setData({ loading: false, error: error.message || '加载失败' });
    }
  },

  prepareDevice(device) {
    const rawState = device.state || {};
    const phase = fmt.phaseInfo(rawState.phase, device.online);
    const remaining = fmt.remainingSeconds(rawState);
    const grantSeconds = (device.config.unlock_minutes || 10) * 60;
    const children = device.children || [];
    const child = children.find(item => item.id === rawState.child_id);
    const usedSeconds = rawState.daily_used_seconds || (device.today_usage && device.today_usage.watched_seconds) || 0;
    const limitMinutes = device.config.daily_limit_minutes || 0;
    return {
      id: device.id,
      name: device.name,
      brand: device.brand,
      model: device.model,
      online: device.online,
      onlineLabel: device.online ? '在线' : '离线',
      onlineTone: device.online ? 'ok' : 'muted',
      lastSeenText: fmt.relativeTime(device.last_seen_at),
      phaseKey: phase.key,
      phaseLabel: phase.label,
      phaseTone: phase.tone,
      phaseDesc: device.online ? phase.desc : '最后状态：' + phase.label + ' · 非实时',
      remainingText: phase.key === 'watching' ? fmt.clock(remaining) : '--:--',
      remainingSeconds: remaining,
      // 原始剩余值与快照时刻：tick 只能用它们扣一次。
      // 之前 tick 拿已扣减过的 remainingSeconds 再按 updated_at 扣一次，每次刷新突跳 10–45 秒。
      baseRemainingSeconds: Math.max(0, Number(rawState.remaining_seconds) || 0),
      snapshotAt: Date.now(),
      updatedAt: rawState.updated_at || '',
      grantSeconds,
      progressWidth: phase.key === 'watching' ? fmt.percent(remaining, grantSeconds) : 0,
      dailyUsedText: fmt.durationText(usedSeconds),
      dailyLimitText: limitMinutes > 0 ? limitMinutes + ' 分钟' : '不限',
      childName: child ? child.name : '未选择档案',
      stateChildId: rawState.child_id || '',
      configVersion: device.config_version,
      unlockMinutes: device.config.unlock_minutes,
    };
  },

  prepareActions(primary) {
    const phase = primary.phaseKey;
    return ACTIONS.map(action => {
      let enabled = true;
      if (action.key === 'verify') enabled = phase === 'watching' && primary.online;
      if (action.key === 'temp_unlock') enabled = phase === 'locked' || phase === 'parent_lock' || phase === 'verify' || phase === 'today_done';
      if (action.key === 'release_parent_lock') enabled = phase === 'parent_lock';
      if (action.key === 'lock') enabled = phase !== 'parent_lock' && phase !== 'offline';
      return Object.assign({}, action, { enabled });
    });
  },

  startTimer() {
    this.stopTimer();
    this.tickTimer = setInterval(() => this.tick(), 1000);
  },

  stopTimer() {
    if (this.tickTimer) clearInterval(this.tickTimer);
    if (this.pollTimer) clearTimeout(this.pollTimer);
    if (this.syncTimer) clearTimeout(this.syncTimer);
    this.tickTimer = null;
    this.pollTimer = null;
    this.syncTimer = null;
  },

  tick() {
    const primary = this.data.primary;
    if (!primary || primary.phaseKey !== 'watching') return;
    // 从快照时刻起按本地相对时间递减，既不重复扣减，也不受手机时钟偏差影响。
    const elapsed = Math.floor((Date.now() - (primary.snapshotAt || Date.now())) / 1000);
    const left = Math.max(0, (primary.baseRemainingSeconds || 0) - elapsed);
    this.setData({
      'primary.remainingText': fmt.clock(left),
      'primary.progressWidth': fmt.percent(left, primary.grantSeconds),
    });
  },

  onActionTap(event) {
    const key = event.currentTarget.dataset.key;
    const action = this.data.actions.find(item => item.key === key);
    if (!action) return;
    if (!action.enabled) {
      wx.showToast({ title: '当前状态不可用', icon: 'none' });
      return;
    }
    const confirm = CONFIRM[key] || { title: '确认下发指令？', desc: '' };
    // 同一次操作（含失败后重试）共用一个幂等键，避免重复下发两条指令。
    this.pendingRequestId = 'cmd_' + Date.now() + '_' + Math.floor(Math.random() * 1000000);
    this.setData({
      sheet: {
        visible: true,
        key,
        title: confirm.title,
        desc: confirm.desc,
        showMinutes: key === 'temp_unlock',
        minutes: 10,
        minuteOptions: TEMP_MINUTES,
      },
    });
  },

  closeSheet() {
    this.setData({ 'sheet.visible': false });
  },

  onMinuteTap(event) {
    this.setData({ 'sheet.minutes': Number(event.currentTarget.dataset.value) });
  },

  async confirmCommand() {
    const sheet = this.data.sheet;
    const deviceId = this.data.primary && this.data.primary.id;
    if (!deviceId) return;
    this.setData({
      'sheet.visible': false,
      commandStateText: '指令下发中…',
    });
    try {
      const payload = sheet.key === 'temp_unlock' ? { minutes: sheet.minutes } : {};
      const result = await store.sendCommand(deviceId, sheet.key, payload, 600, this.pendingRequestId);
      this.pendingRequestId = null;
      this.setData({ commandStateText: '已下发，等待电视回执…' });
      this.pollCommand(result.command_id, 0);
      await this.refresh();
    } catch (error) {
      this.setData({ commandStateText: '下发失败：' + (error.message || '未知错误') });
    }
  },

  pollCommand(commandId, tries) {
    if (tries > 7) {
      this.setData({ commandStateText: '暂未收到回执，可在设备详情查看指令状态' });
      return;
    }
    this.pollTimer = setTimeout(async () => {
      try {
        const command = await store.getCommand(commandId);
        if (command.status === 'acked') {
          this.setData({ commandStateText: '电视已执行 · ' + fmt.relativeTime(command.acked_at) });
          wx.showToast({ title: '已执行', icon: 'success' });
          await this.refresh();
          return;
        }
        if (command.status === 'failed') {
          this.setData({ commandStateText: command.failure_text || '设备不支持或执行失败' });
          wx.showToast({ title: '指令执行失败', icon: 'none' });
          await this.refresh();
          return;
        }
        if (command.status === 'expired') {
          this.setData({ commandStateText: '指令已过期' });
          return;
        }
      } catch (error) {
        // 继续重试
      }
      this.pollCommand(commandId, tries + 1);
    }, 700);
  },

  goPair() {
    wx.navigateTo({ url: '/pages/pair/pair' });
  },

  goDevice(event) {
    const id = event.currentTarget.dataset.id || (this.data.primary && this.data.primary.id);
    if (!id) return;
    wx.navigateTo({ url: '/pages/device/device?id=' + id });
  },

  goSettings() {
    wx.navigateTo({ url: '/pages/settings/settings' });
  },

  switchTab(event) {
    const url = event.currentTarget.dataset.url;
    wx.switchTab({ url });
  },
});
