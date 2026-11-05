const store = require('../../utils/store.js');
const fmt = require('../../utils/format.js');
const { SUBJECTS, DIFFICULTIES, DEFAULT_CONFIG } = require('../../config.js');

function limitLabel(value) {
  if (!value) return '不限';
  return value + ' 分钟';
}

function timerLabel(value) {
  const hit = { always: '始终显示', final60: '最后 1 分钟', hidden: '不显示' };
  return hit[value] || '始终显示';
}

Page({
  data: {
    loading: true,
    error: '',
    badge: '',
    notice: '',
    deviceId: '',
    config: null,
    subjectChips: [],
    difficultyChips: [],
    children: [],
    customQuestions: [],
    builtinCount: 0,
    summary: {},
  },

  onShow() {
    this.refresh();
  },

  onPullDownRefresh() {
    this.refresh().then(() => wx.stopPullDownRefresh());
  },

  async refresh() {
    this.setData({ loading: true, error: '' });
    try {
      const session = await store.getSession();
      const devices = await store.getDevices();
      const device = devices.length ? devices[0] : null;
      const config = Object.assign({}, DEFAULT_CONFIG, device ? device.config : {});
      const custom = await store.listQuestions({ source: 'custom' });
      const builtin = await store.listQuestions({ source: 'builtin' });
      const children = session.children || [];

      this.setData({
        loading: false,
        badge: store.getBadge(),
        notice: store.getLocalDataNotice(),
        deviceId: device ? device.id : '',
        config,
        subjectChips: SUBJECTS.map(item => ({
          key: item.key,
          name: item.emoji + ' ' + item.name,
          on: (config.subjects || []).indexOf(item.key) >= 0,
        })),
        difficultyChips: DIFFICULTIES.map(item => ({
          value: item.value,
          name: item.name,
          on: (config.difficulty || 'normal') === item.value,
        })),
        children: children.map(item => ({
          id: item.id,
          name: item.name,
          grade_name: fmt.gradeName(item.grade),
        })),
        customQuestions: custom.slice(0, 3).map(item => ({
          id: item.id,
          stem: item.stem,
          subject_name: fmt.subjectName(item.subject),
          grade_name: fmt.gradeName(item.grade),
          status: item.status,
          status_label: item.status === 'active' ? '已启用' : '已停用',
        })),
        builtinCount: builtin.length,
        summary: {
          unlock_text: (config.unlock_minutes || 10) + ' 分钟',
          daily_limit_text: limitLabel(config.daily_limit_minutes),
          required_correct_text: config.required_correct > 0 ? '连续答对 ' + config.required_correct + ' 题' : '答对 1 题',
          timer_text: timerLabel(config.show_timer),
          difficulty_text: fmt.difficultyName(config.difficulty),
          explanation_text: config.show_explanation ? '展示' : '不展示',
          version: config.version || 1,
        },
      });
    } catch (error) {
      this.setData({ loading: false, error: error.message || '加载失败' });
    }
  },

  async toggleSubject(event) {
    const key = event.currentTarget.dataset.key;
    const chips = this.data.subjectChips.slice();
    const hit = chips.find(item => item.key === key);
    if (!hit) return;
    if (hit.on && chips.filter(item => item.on).length === 1) {
      wx.showToast({ title: '至少保留一个科目', icon: 'none' });
      return;
    }
    hit.on = !hit.on;
    const subjects = chips.filter(item => item.on).map(item => item.key);
    this.setData({ subjectChips: chips });
    await this.saveConfig({ subjects }, '科目设置已保存');
  },

  async chooseDifficulty(event) {
    const value = event.currentTarget.dataset.value;
    const chips = this.data.difficultyChips.map(item => Object.assign({}, item, { on: item.value === value }));
    this.setData({ difficultyChips: chips });
    await this.saveConfig({ difficulty: value }, '难度已保存');
  },

  async saveConfig(patch, successText) {
    if (!this.data.deviceId) {
      wx.showToast({ title: '请先绑定电视', icon: 'none' });
      return;
    }
    // 乐观锁：带上页面加载时读到的版本，避免与另一位家长的修改互相覆盖。
    const expectedVersion = this.data.config && this.data.config.version;
    try {
      await store.updateConfig(this.data.deviceId, patch, expectedVersion);
      wx.showToast({ title: successText || '已保存', icon: 'success' });
      await this.refresh();
    } catch (error) {
      if (error.code === 'CONFLICT') {
        // 服务端已拒绝写入：刷新到最新版本再让用户确认，不假装保存成功。
        await this.refresh();
        wx.showModal({
          title: '设置已被更新',
          content: '另一位家长刚修改过设置，已为你刷新到最新版本，请确认后再试。',
          showCancel: false,
        });
        return;
      }
      wx.showToast({ title: error.message || '保存失败', icon: 'none' });
    }
  },

  goRules() {
    if (!this.data.deviceId) {
      wx.showToast({ title: '请先绑定电视', icon: 'none' });
      return;
    }
    wx.navigateTo({ url: '/pages/rules/rules?id=' + this.data.deviceId });
  },

  goQuestions(event) {
    const source = event.currentTarget.dataset.source || 'custom';
    wx.navigateTo({ url: '/pages/questions/questions?source=' + source });
  },

  goQuestionEdit(event) {
    const id = event.currentTarget.dataset.id || '';
    wx.navigateTo({ url: '/pages/question-edit/question-edit' + (id ? '?id=' + id : '') });
  },

  goChildEdit() {
    wx.navigateTo({ url: '/pages/child-edit/child-edit' });
  },
});
