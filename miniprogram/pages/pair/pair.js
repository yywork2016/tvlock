const store = require('../../utils/store.js');
const fmt = require('../../utils/format.js');

Page({
  data: {
    code: '',
    token: '',
    deviceName: '客厅电视',
    children: [],
    childId: '',
    scannedText: '',
    pairing: false,
    error: '',
  },

  async onLoad() {
    try {
      const session = await store.getSession();
      const children = (session.children || []).map(item => ({
        id: item.id,
        name: item.name,
        grade_name: fmt.gradeName(item.grade),
      }));
      this.setData({ children, childId: children.length ? children[0].id : '' });
    } catch (error) {
      this.setData({ error: error.message || '登录失败' });
    }
  },

  scan() {
    wx.scanCode({
      onlyFromCamera: false,
      success: res => this.parseScanResult(res.result),
      fail: error => {
        const message = error && error.errMsg && error.errMsg.indexOf('cancel') >= 0 ? '' : '扫码未成功，可手动输入 6 位配对码';
        if (message) wx.showToast({ title: message, icon: 'none' });
      },
    });
  },

  parseScanResult(result) {
    const raw = String(result || '').trim();
    if (!raw) return;
    let code = '';
    let token = '';
    try {
      const payload = JSON.parse(raw);
      token = String(payload.token || payload.pairing_token || '').trim();
      code = String(payload.code || payload.pairing_code || '').trim();
    } catch (error) {
      if (/^\d{6}$/.test(raw)) code = raw;
      else token = raw;
    }
    if (!code && !token) {
      wx.showToast({ title: '不是有效的配对二维码', icon: 'none' });
      return;
    }
    this.setData({
      code,
      token,
      scannedText: '已读取电视配对凭证' + (code ? '（配对码 ' + code + '）' : ''),
      error: '',
    });
  },

  onCodeInput(event) {
    this.setData({ code: event.detail.value });
  },

  onNameInput(event) {
    this.setData({ deviceName: event.detail.value });
  },

  onChildTap(event) {
    this.setData({ childId: event.currentTarget.dataset.id });
  },

  async submit() {
    const code = String(this.data.code || '').trim();
    const token = String(this.data.token || '').trim();
    if (!code && !token) {
      this.setData({ error: '请先扫描电视上的二维码，或输入 6 位配对码' });
      return;
    }
    if (code && !/^\d{6}$/.test(code)) {
      this.setData({ error: '配对码应为 6 位数字' });
      return;
    }
    this.setData({ pairing: true, error: '' });
    try {
      await store.pairDevice({
        pairing_code: code,
        pairing_token: token,
        child_id: this.data.childId,
        device_name: this.data.deviceName || '客厅电视',
      });
      this.setData({ pairing: false });
      // 绑定完成即提示设置家长 PIN：不设 PIN 时，解绑与改规则都不受保护。
      const pin = await store.getPin().catch(() => ({ enabled: true }));
      if (!pin.enabled) {
        wx.showModal({
          title: '绑定成功',
          content: '建议立即设置 6 位家长 PIN：解绑电视、修改规则时都要校验，手机与电视共用同一套。',
          confirmText: '去设置',
          cancelText: '稍后',
          success: res => {
            if (res.confirm) wx.switchTab({ url: '/pages/mine/mine' });
            else wx.switchTab({ url: '/pages/index/index' });
          },
        });
        return;
      }
      wx.showToast({ title: '绑定成功', icon: 'success' });
      setTimeout(() => wx.switchTab({ url: '/pages/index/index' }), 700);
    } catch (error) {
      this.setData({ pairing: false, error: error.message || '绑定失败' });
    }
  },
});
