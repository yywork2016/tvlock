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
    pinInput: '',
  },

  onShow() {
    const app = getApp();
    if (app && app.globalData && app.globalData.openSubscription) {
      app.globalData.openSubscription = false;
      this.setData({ sheet: { visible: true, type: 'subscription' }, pinInput: '' });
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
    this.setData({ sheet: { visible: true, type }, pinInput: '' });
  },

  closeSheet() {
    this.setData({ 'sheet.visible': false });
  },

  onPinInput(event) {
    this.setData({ pinInput: event.detail.value });
  },

  async savePin() {
    try {
      await store.setPin(this.data.pinInput);
      this.setData({ 'sheet.visible': false, pinEnabled: true });
      wx.showToast({ title: '家长 PIN 已设置', icon: 'success' });
    } catch (error) {
      wx.showToast({ title: error.message || '设置失败', icon: 'none' });
    }
  },

  showUpgradeHint() {
    wx.showToast({ title: '微信虚拟支付尚未接入', icon: 'none' });
  },

  openPrivacyContract() {
    privacy.openPrivacyContract();
  },
});
