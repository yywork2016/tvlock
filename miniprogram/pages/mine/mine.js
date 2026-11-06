const store = require('../../utils/store.js');
const fmt = require('../../utils/format.js');
const privacy = require('../../utils/privacy.js');
const { SUBSCRIPTION_ENABLED } = require('../../config.js');

const ORDER_STATUS = {
  pending: '待支付',
  delivered: '已生效',
  closed: '已关闭',
  refunded: '已退款',
  failed: '支付失败',
};

// 服务端返回的订阅状态整理成模板可直接用的字段。
function decorateSubscription(subscription) {
  const sub = subscription || {};
  const plans = (sub.plans || []).map(item => {
    const owned = !!sub.active && sub.plan === item.key;
    return Object.assign({}, item, {
      button_text: owned ? '续费' : '立即开通',
      disabled: item.available === false,
    });
  });
  let statusText = '免费版';
  if (sub.active) {
    const end = String(sub.expires_at || '').slice(0, 10);
    statusText = end ? '订阅中 · ' + end + ' 到期' : '订阅中';
  } else if (sub.status === 'expired') {
    statusText = '已过期 · 续费后可恢复';
  }
  return Object.assign({}, sub, { plans, status_text: statusText });
}

// 列表页只显示一行摘要。
function planSummary(subscription) {
  if (!subscription) return '免费版';
  if (subscription.active) {
    const days = Number(subscription.days_left) || 0;
    return days > 0 ? '订阅中 · 剩 ' + days + ' 天' : '订阅中';
  }
  return subscription.status === 'expired' ? '已过期' : '免费版';
}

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
    subscriptionEnabled: SUBSCRIPTION_ENABLED,
    planText: '免费版',
    subscription: null,
    sheet: { visible: false, type: '' },
    pinOldInput: '',
    pinInput: '',
    pinConfirmInput: '',
    confirmInput: '',
    submitting: false,
    paying: '',
    orderList: [],
  },

  onShow() {
    const app = getApp();
    if (app && app.globalData && app.globalData.openSubscription) {
      app.globalData.openSubscription = false;
      if (SUBSCRIPTION_ENABLED) {
        this.setData({
          sheet: { visible: true, type: 'subscription' },
          pinOldInput: '', pinInput: '', pinConfirmInput: '', confirmInput: '',
        });
      }
    }
    this.refresh();
  },

  async refresh() {
    this.setData({ loading: true, error: '' });
    try {
      const session = await store.getSession();
      const devices = await store.getDevices();
      const pin = await store.getPin();
      const subscription = SUBSCRIPTION_ENABLED ? await store.getSubscription() : null;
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
        planText: planSummary(subscription),
        subscription: decorateSubscription(subscription),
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
    if (type === 'subscription' && !SUBSCRIPTION_ENABLED) return;
    this.setData({
      sheet: { visible: true, type },
      pinOldInput: '', pinInput: '', pinConfirmInput: '', confirmInput: '',
    });
    if (type === 'subscription') this.loadOrders();
  },

  // 订单流水：让家长能自己核对「付了钱到底有没有开通」。
  async loadOrders() {
    try {
      const orders = await store.listOrders();
      this.setData({
        orderList: (orders || []).map(item => ({
          out_trade_no: item.out_trade_no,
          plan_name: item.plan === 'yearly' ? '年卡' : '月卡',
          amount_label: item.amount_label || '',
          created_text: String(item.created_at || '').slice(0, 16).replace('T', ' '),
          status_label: ORDER_STATUS[item.status] || item.status,
          tone: item.status === 'delivered' ? 'ok' : item.status === 'pending' ? 'warn' : 'muted',
        })),
      });
    } catch (error) {
      this.setData({ orderList: [] });
    }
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

  // 下单 → 拉起微信虚拟支付 → 轮询订单确认发货。
  // 发货以服务端回调为准：前端 success 只代表用户付完了，不代表权益已生效。
  async payNow(event) {
    const plan = event.currentTarget.dataset.plan;
    const sub = this.data.subscription || {};
    if (this.data.paying) return;
    if (!sub.pay_enabled) {
      wx.showModal({
        title: '支付通道开通中',
        content: '微信虚拟支付还在开通审核，开通后这里会直接调起支付。当前可以先免费使用基础功能。',
        showCancel: false,
      });
      return;
    }
    if (typeof wx.requestVirtualPayment !== 'function') {
      wx.showModal({
        title: '微信版本过低',
        content: '当前微信不支持小程序虚拟支付，请升级到最新版本（基础库 3.4.0 以上）后再试。',
        showCancel: false,
      });
      return;
    }
    this.setData({ paying: plan });
    let outTradeNo = '';
    try {
      const result = await store.createOrder(plan);
      const pay = (result && result.pay) || {};
      outTradeNo = result && result.order ? result.order.out_trade_no : '';
      await new Promise((resolve, reject) => {
        wx.requestVirtualPayment({
          mode: pay.mode || 'short_series_goods',
          signData: pay.sign_data,
          paySig: pay.pay_sig,
          signature: pay.signature,
          success: resolve,
          fail: reject,
        });
      });
    } catch (error) {
      this.setData({ paying: '' });
      const text = (error && (error.errMsg || error.message)) || '';
      if (text.indexOf('cancel') >= 0) {
        wx.showToast({ title: '已取消支付', icon: 'none' });
        return;
      }
      wx.showToast({ title: (error && error.message) || '支付未完成', icon: 'none' });
      return;
    }

    wx.showLoading({ title: '确认开通结果…', mask: true });
    const delivered = await this.pollOrder(outTradeNo);
    wx.hideLoading();
    this.setData({ paying: '' });
    this.loadOrders();
    if (delivered) {
      wx.showToast({ title: '已开通', icon: 'success' });
      this.refresh();
      return;
    }
    // 推送可能比前端回调慢：如实告诉用户去订单里确认，不假装成功。
    wx.showModal({
      title: '支付已提交',
      content: '微信侧已受理支付，开通结果还在确认中，通常 1 分钟内到账。可在下方订单记录里查看状态。',
      showCancel: false,
    });
  },

  // 轮询订单：前 2 次快一点，之后放慢，总时长约 10 秒。
  async pollOrder(outTradeNo) {
    if (!outTradeNo) return null;
    for (let i = 0; i < 8; i += 1) {
      await new Promise(resolve => setTimeout(resolve, i < 2 ? 700 : 1300));
      try {
        const order = await store.queryOrder(outTradeNo);
        if (order && order.status === 'delivered') return order;
      } catch (error) {
        // 网络抖动继续轮询，不打断流程
      }
    }
    return null;
  },

  openPrivacyContract() {
    privacy.openPrivacyContract();
  },
});
