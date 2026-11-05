const store = require('../../utils/store.js');

Page({
  data: {
    mode: 'demo',
    baseUrl: '',
    modeChips: [
      { key: 'demo', name: '演示数据（本机）' },
      { key: 'server', name: '连接自建服务器' },
    ],
    testResult: '',
    saving: false,
  },

  onShow() {
    const connection = store.getConnection();
    this.setData({ mode: connection.mode, baseUrl: connection.baseUrl });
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
    if (this.data.mode === 'server') {
      try {
        await store.relogin();
        this.setData({ saving: false, testResult: '登录成功，全部业务数据将来自服务器' });
        wx.showToast({ title: '已连接', icon: 'success' });
      } catch (error) {
        this.setData({ saving: false, testResult: '连接失败：' + (error.message || '未知错误') + '。可切回演示数据继续预览。' });
      }
    } else {
      this.setData({ saving: false, testResult: '已切换到演示数据' });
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
      title: '重置演示数据',
      content: '将清空本机的家庭、设备、题目与错题演示数据，恢复初始状态。',
      confirmText: '重置',
      success: async res => {
        if (!res.confirm) return;
        await store.resetDemo();
        wx.showToast({ title: '已重置', icon: 'success' });
        this.setData({ testResult: '演示数据已恢复初始状态' });
      },
    });
  },
});
