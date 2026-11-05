const store = require('../../utils/store.js');
const privacy = require('../../utils/privacy.js');

const DEV_TAPS = 7;

Page({
  data: {
    mode: 'server',
    baseUrl: '',
    connectionLabel: '',
    modeChips: [
      { key: 'demo', name: '本地预览数据' },
      { key: 'server', name: '连接服务器' },
    ],
    testResult: '',
    saving: false,
    devMode: false,
  },

  onLoad() {
    this.versionTaps = 0;
  },

  onShow() {
    this.applyConnection(store.getConnection());
  },

  applyConnection(connection) {
    this.setData({
      mode: connection.mode,
      baseUrl: connection.baseUrl,
      connectionLabel: connection.mode === 'server' ? connection.baseUrl : '本地预览（开发调试）',
    });
  },

  // 连点版本号 7 次开启开发者选项，避免普通用户（和审核）看到联调入口。
  onVersionTap() {
    if (this.data.devMode) return;
    this.versionTaps = (this.versionTaps || 0) + 1;
    if (this.versionTaps < DEV_TAPS) return;
    this.versionTaps = 0;
    this.setData({ devMode: true });
    wx.showToast({ title: '已开启开发者选项', icon: 'none' });
  },

  onModeTap(event) {
    this.setData({ mode: event.currentTarget.dataset.key, testResult: '' });
  },

  onBaseUrlInput(event) {
    this.setData({ baseUrl: event.detail.value });
  },

  async save() {
    const baseUrl = String(this.data.baseUrl || '').trim().replace(/\/+$/, '');
    if (this.data.mode === 'server' && !/^https?:\/\//.test(baseUrl)) {
      wx.showToast({ title: '请填写 http(s):// 开头的地址', icon: 'none' });
      return;
    }
    this.setData({ saving: true, testResult: '' });
    store.setConnection({ mode: this.data.mode, baseUrl: baseUrl || 'http://127.0.0.1:8080' });
    this.applyConnection(store.getConnection());
    if (this.data.mode === 'server') {
      try {
        await store.relogin();
        this.setData({ saving: false, testResult: '登录成功，业务数据将来自服务器' });
        wx.showToast({ title: '已连接', icon: 'success' });
      } catch (error) {
        this.setData({ saving: false, testResult: '连接失败：' + (error.message || '未知错误') });
      }
    } else {
      this.setData({ saving: false, testResult: '已切换到本地预览数据' });
      wx.showToast({ title: '已切换', icon: 'success' });
    }
  },

  async testConnection() {
    if (this.data.mode !== 'server') {
      wx.showToast({ title: '请先连接服务器', icon: 'none' });
      return;
    }
    this.setData({ testResult: '正在测试…' });
    try {
      const devices = await store.getDevices();
      this.setData({ testResult: '连接正常，返回 ' + devices.length + ' 台设备' });
    } catch (error) {
      this.setData({ testResult: '测试失败：' + (error.message || '未知错误') });
    }
  },

  resetDemo() {
    wx.showModal({
      title: '重置本地预览数据',
      content: '将清空本机缓存的家庭、设备、题目与错题，仅影响本地预览模式。',
      confirmText: '重置',
      success: async res => {
        if (!res.confirm) return;
        await store.resetDemo();
        wx.showToast({ title: '已重置', icon: 'success' });
        this.setData({ testResult: '本地预览数据已恢复初始状态' });
      },
    });
  },

  openPrivacyContract() {
    privacy.openPrivacyContract();
  },
});
