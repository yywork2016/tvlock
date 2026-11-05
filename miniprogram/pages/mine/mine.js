const store = require('../../utils/store.js');
const fmt = require('../../utils/format.js');
const privacy = require('../../utils/privacy.js');

Page({
  data: {
    loading: true,
    error: '',
    badge: '',
    notice: '',
    user: {},
    family: {},
    openidText: '',
    avatarText: '?',
    loginText: '',
    children: [],
    devices: [],
    pinEnabled: false,
    planText: '免费版',
    subscription: null,
    sheet: { visible: false, type: '' },
    pinOldInput: '',
    pinInput: '',
    pinConfirmInput: '',
    confirmInput: '',
    submitting: false,
  },

  onShow() {
    const app = getApp();
    if (app && app.globalData && app.globalData.openSubscription) {
      app.globalData.openSubscription = false;
      this.setData({
        sheet: { visible: true, type: 'subscription' },
        pinOldInput: '', pinInput: '', pinConfirmInput: '', confirmInput: '',
      });
    }
    this.refresh();
  },

  async refresh() {
    this.setData({ loading: true, error: '' });
    try {
      const session = await store.getSession();
      const devices = await store.getDevices();
      const pin = await store.getPin();
      const subscription = await store.getSubscription();
      this.setData({
        loading: false,
        badge: store.getBadge(),
        notice: store.getLocalDataNotice(),
        user: session.user || {},
        family: session.family || {},
        openidText: fmt.maskOpenid(session.user && session.user.wx_openid),
        avatarText: fmt.initials(session.user && session.user.nickname),
        loginText: session.login_mode === 'demo' ? '演示登录（本机）' : session.login_mode === 'dev-login' ? '微信 code → dev-login' : '微信授权登录',
        children: (session.children || []).map(item => ({
          id: item.id,
          name: item.name,
          grade_name: fmt.gradeName(item.grade),
          avatar: item.avatar || '🧒',
        })),
        devices: devices.map(item => ({
          id: item.id,
          name: item.name,
          online: item.online,
          online_label: item.online ? '在线' : '离线',
          online_tone: item.online ? 'ok' : 'muted',
          model: item.model || 'Android TV',
        })),
        pinEnabled: pin.enabled,
        planText: subscription.plan && subscription.plan !== 'free' ? '订阅中' : '免费版',
        subscription,
      });
    } catch (error) {
      this.setData({ loading: false, error: error.message || '加载失败' });
    }
  },

  goPair() {
    wx.navigateTo({ url: '/pages/pair/pair' });
  },

  goDevice(event) {
    wx.navigateTo({ url: '/pages/device/device?id=' + event.currentTarget.dataset.id });
  },

  goChildEdit(event) {
    const id = event.currentTarget.dataset.id || '';
    wx.navigateTo({ url: '/pages/child-edit/child-edit' + (id ? '?id=' + id : '') });
  },

  goSettings() {
    wx.navigateTo({ url: '/pages/settings/settings' });
  },

  openSheet(event) {
    const type = event.currentTarget.dataset.type;
    this.setData({
      sheet: { visible: true, type },
      pinOldInput: '', pinInput: '', pinConfirmInput: '', confirmInput: '',
    });
  },

  closeSheet() {
    this.setData({ 'sheet.visible': false });
  },

  onPinOldInput(event) {
    this.setData({ pinOldInput: event.detail.value });
  },

  onPinInput(event) {
    this.setData({ pinInput: event.detail.value });
  },

  onPinConfirmInput(event) {
    this.setData({ pinConfirmInput: event.detail.value });
  },

  onConfirmInput(event) {
    this.setData({ confirmInput: event.detail.value });
  },

  async savePin() {
    const oldPin = String(this.data.pinOldInput || '').trim();
    const pin = String(this.data.pinInput || '').trim();
    const confirm = String(this.data.pinConfirmInput || '').trim();
    if (!/^\d{6}$/.test(pin)) {
      wx.showToast({ title: '新 PIN 需为 6 位数字', icon: 'none' });
      return;
    }
    if (pin !== confirm) {
      wx.showToast({ title: '两次输入不一致', icon: 'none' });
      return;
    }
    if (this.data.pinEnabled && !/^\d{6}$/.test(oldPin)) {
      wx.showToast({ title: '请输入当前 PIN', icon: 'none' });
      return;
    }
    this.setData({ submitting: true });
    try {
      await store.setPin(pin, oldPin);
      this.setData({ submitting: false, 'sheet.visible': false, pinEnabled: true });
      wx.showToast({ title: '家长 PIN 已保存', icon: 'success' });
    } catch (error) {
      this.setData({ submitting: false });
      wx.showToast({ title: error.message || '设置失败', icon: 'none' });
    }
  },

  // 关闭 PIN 同样要验旧 PIN，避免孩子直接关掉。
  async disablePin() {
    const oldPin = String(this.data.pinOldInput || '').trim();
    if (!/^\d{6}$/.test(oldPin)) {
      wx.showToast({ title: '请输入当前 PIN', icon: 'none' });
      return;
    }
    this.setData({ submitting: true });
    try {
      await store.setPin('', oldPin);
      this.setData({ submitting: false, 'sheet.visible': false, pinEnabled: false });
      wx.showToast({ title: '已关闭家长 PIN', icon: 'success' });
    } catch (error) {
      this.setData({ submitting: false });
      wx.showToast({ title: error.message || '关闭失败', icon: 'none' });
    }
  },

  // 注销账号：输入「注销」+ 现有 PIN，服务端级联删除并解绑全部电视。
  async confirmDeleteAccount() {
    const text = String(this.data.confirmInput || '').trim();
    if (text !== '注销') {
      wx.showToast({ title: '请输入「注销」确认', icon: 'none' });
      return;
    }
    const pin = String(this.data.pinOldInput || '').trim();
    this.setData({ submitting: true });
    try {
      await store.deleteAccount('注销', pin);
      this.setData({ submitting: false, 'sheet.visible': false });
      wx.showToast({ title: '账号已注销', icon: 'success' });
      setTimeout(() => wx.reLaunch({ url: '/pages/index/index' }), 600);
    } catch (error) {
      this.setData({ submitting: false });
      wx.showToast({ title: error.message || '注销失败', icon: 'none' });
    }
  },

  showUpgradeHint() {
    wx.showToast({ title: '微信虚拟支付尚未接入', icon: 'none' });
  },

  openPrivacyContract() {
    privacy.openPrivacyContract();
  },
});
