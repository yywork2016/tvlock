// 微信《小程序用户隐私保护指引》基础接入。
// 采用官方隐私弹窗：不注册 wx.onNeedPrivacyAuthorization，微信会在调用隐私接口时自动弹窗。
// 这里只做「启动时主动询问 + 拒绝后给出协议入口」，低版本基础库自动降级。
// 提审前仍需在公众平台「设置 → 服务内容声明 → 用户隐私保护指引」中声明所采集的信息。

function hasPrivacyApi() {
  return typeof wx.getPrivacySetting === 'function' &&
    typeof wx.requirePrivacyAuthorize === 'function' &&
    typeof wx.openPrivacyContract === 'function';
}

function getSetting() {
  return new Promise(resolve => {
    if (!hasPrivacyApi()) {
      resolve({ needAuthorization: false });
      return;
    }
    wx.getPrivacySetting({
      success: res => resolve(res || { needAuthorization: false }),
      // 未配置隐私指引 / 基础库过低时不阻断正常使用。
      fail: () => resolve({ needAuthorization: false }),
    });
  });
}

function requireAuthorize() {
  return new Promise(resolve => {
    if (typeof wx.requirePrivacyAuthorize !== 'function') {
      resolve({ ok: true, errMsg: '' });
      return;
    }
    wx.requirePrivacyAuthorize({
      success: () => resolve({ ok: true, errMsg: '' }),
      fail: error => resolve({ ok: false, errMsg: (error && error.errMsg) || '' }),
    });
  });
}

function openPrivacyContract() {
  if (typeof wx.openPrivacyContract !== 'function') {
    wx.showToast({ title: '当前微信版本不支持', icon: 'none' });
    return;
  }
  wx.openPrivacyContract({
    fail: () => wx.showToast({ title: '请先在公众平台配置隐私保护指引', icon: 'none' }),
  });
}

async function ensurePrivacy() {
  const setting = await getSetting();
  if (!setting.needAuthorization) return true;
  const result = await requireAuthorize();
  if (result.ok) return true;
  // 平台侧未声明隐私类型时接口会直接报错，这属于配置问题，不能把用户卡死。
  if (result.errMsg.indexOf('not declared') >= 0 || result.errMsg.indexOf('banned') >= 0) {
    console.warn('[家庭电视管控助手] 隐私指引未配置', result.errMsg);
    return true;
  }
  wx.showModal({
    title: '需要先同意隐私政策',
    content: '部分功能需要你阅读并同意《小程序用户隐私保护指引》。可随时在「我的 → 隐私与关于」中查看。',
    confirmText: '查看协议',
    cancelText: '稍后再说',
    success: res => { if (res.confirm) openPrivacyContract(); },
  });
  return false;
}

module.exports = { ensurePrivacy, openPrivacyContract };
