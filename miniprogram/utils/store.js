// 统一数据入口：页面只依赖本文件。
// demo 模式：全部数据来自 utils/mock.js（本机持久化，可完整走通交互）。
// server 模式：所有业务数据走 utils/api.js 对接自建 Go 服务；
//              设备状态变更另由 utils/realtime.js 的长连接推送，失败时降级为轮询。

const mock = require('./mock.js');
const api = require('./api.js');
const { KEYS, setReauthHandler } = require('./request.js');

// 默认直连正式服务端：演示数据只作为开发调试开关，藏在「关于与诊断」里，
// 避免提审包一打开就是本地假家庭/假设备（方案 §07 提审要求）。
const DEFAULT_CONNECTION = {
  mode: 'server',
  baseUrl: 'http://127.0.0.1:8080',
};

const REMOTE_METHODS = [
  'getDevices',
  'getDevice',
  'unbindDevice',
  'updateDeviceProfile',
  'deviceHealth',
  'deviceUsage',
  'latestRelease',
  'getConfig',
  'updateConfig',
  'sendCommand',
  'getCommand',
  'listCommands',
  'pairDevice',
  'listChildren',
  'saveChild',
  'removeChild',
  'listQuestions',
  'getQuestion',
  'studyToday',
  'listQuestionGroups',
  'getQuestionGroup',
  'saveQuestion',
  'removeQuestion',
  'toggleQuestion',
  'listWrongQuestions',
  'updateWrongQuestion',
  'todayReport',
  'recentAttempts',
  'getPin',
  'setPin',
  'verifyPin',
  'deleteAccount',
  'getSubscription',
  'listPlans',
  'createOrder',
  'queryOrder',
  'listOrders',
  'cancelSubscription',
];

// 只读方法遇到 40302 时只向上抛错，不弹升级弹窗。
// 首页每 20–45 秒会拉一次报表，如果读接口也弹模态，开启门禁后会变成骚扰。
const SILENT_UPGRADE_METHODS = [
  'getDevices',
  'getDevice',
  'deviceHealth',
  'deviceUsage',
  'latestRelease',
  'getConfig',
  'listChildren',
  'listQuestions',
  'studyToday',
  'listQuestionGroups',
  'getQuestionGroup',
  'listWrongQuestions',
  'todayReport',
  'recentAttempts',
  'getSubscription',
  'listPlans',
  'queryOrder',
  'listOrders',
  'getPin',
  'listCommands',
  'getCommand',
];

let connection = Object.assign({}, DEFAULT_CONNECTION);
let session = null;
let ready = false;
let loginPromise = null;
let upgradePrompting = false;

// 服务端 40302 统一提示，避免每个页面各写一遍「需要订阅版」。
function showUpgrade(feature) {
  if (upgradePrompting) return;
  upgradePrompting = true;
  wx.showModal({
    title: '需要订阅版',
    content: (feature || '该功能') + '属于订阅版权益，可在「订阅与权益」里查看价格并开通。',
    confirmText: '查看权益',
    cancelText: '知道了',
    success(res) {
      if (res.confirm) {
        const app = typeof getApp === 'function' ? getApp() : null;
        if (app && app.globalData) app.globalData.openSubscription = true;
        wx.switchTab({ url: '/pages/mine/mine' });
      }
    },
    complete() {
      upgradePrompting = false;
    },
  });
}

function init() {
  if (ready) return;
  ready = true;
  try {
    const saved = wx.getStorageSync(KEYS.connection);
    if (saved && (saved.mode === 'demo' || saved.mode === 'server')) {
      connection = Object.assign({}, DEFAULT_CONNECTION, saved);
    }
  } catch (error) {
    connection = Object.assign({}, DEFAULT_CONNECTION);
  }
  try {
    const cached = wx.getStorageSync(KEYS.session);
    session = cached && cached.user ? cached : null;
  } catch (error) {
    session = null;
  }
  mock.init();
}

function getConnection() {
  init();
  return Object.assign({}, connection);
}

function isDemo() {
  init();
  return connection.mode !== 'server';
}

function setConnection(next) {
  init();
  const mode = next && next.mode === 'server' ? 'server' : 'demo';
  const baseUrl = String((next && next.baseUrl) || DEFAULT_CONNECTION.baseUrl).trim().replace(/\/+$/, '');
  connection = { mode, baseUrl };
  try {
    wx.setStorageSync(KEYS.connection, connection);
    wx.removeStorageSync(KEYS.session);
    wx.removeStorageSync(KEYS.token);
  } catch (error) {
    // 忽略
  }
  session = null;
  loginPromise = null;
  return getConnection();
}

function getBadge() {
  return isDemo() ? '本地预览' : '已连接服务器';
}

function getLocalDataNotice() {
  return isDemo()
    ? '当前为本地预览数据，仅用于开发调试'
    : '设备、题库、错题与报表均来自服务器，状态变更实时推送';
}

function saveSession(value) {
  session = value;
  try {
    wx.setStorageSync(KEYS.session, value);
  } catch (error) {
    // 忽略
  }
  return value;
}

// 多个页面 onShow 同时触发、或 401 自动重登时只发一次登录请求。
function ensureLogin(doLogin) {
  if (loginPromise) return loginPromise;
  loginPromise = Promise.resolve()
    .then(doLogin)
    .then(value => {
      loginPromise = null;
      return saveSession(value);
    }, error => {
      loginPromise = null;
      throw error;
    });
  return loginPromise;
}

function clearSession() {
  session = null;
  try {
    wx.removeStorageSync(KEYS.session);
    wx.removeStorageSync(KEYS.token);
  } catch (error) {
    // 忽略
  }
}

async function getSession() {
  init();
  if (isDemo()) {
    if (!session || session.login_mode !== 'demo') return ensureLogin(() => mock.login());
    return session;
  }
  if (!session || session.login_mode === 'demo') return ensureLogin(() => api.login());
  return session;
}

async function relogin() {
  clearSession();
  loginPromise = null;
  return ensureLogin(() => api.login());
}

// 401 时清掉内存里的 session（只清 storage 会导致 getSession 继续返回旧会话）。
setReauthHandler(() => relogin());

function call(name) {
  const args = Array.prototype.slice.call(arguments, 1);
  init();
  if (!isDemo() && REMOTE_METHODS.indexOf(name) >= 0) {
    return api[name].apply(api, args).catch(error => {
      if (error && error.code === 'UPGRADE_REQUIRED' && SILENT_UPGRADE_METHODS.indexOf(name) < 0) {
        const data = error.serverData || {};
        showUpgrade(data.feature_name || '该功能');
      }
      throw error;
    });
  }
  if (typeof mock[name] !== 'function') {
    return Promise.reject(new Error('未实现的数据方法：' + name));
  }
  return mock[name].apply(mock, args);
}

module.exports = {
  init,
  getConnection,
  setConnection,
  isDemo,
  getBadge,
  getLocalDataNotice,
  getSession,
  relogin,

  getDevices: function () { return call('getDevices', arguments[0]); },
  getDevice: function () { return call('getDevice', arguments[0]); },
  unbindDevice: function () { return call('unbindDevice', arguments[0]); },
  updateDeviceProfile: function () { return call('updateDeviceProfile', arguments[0], arguments[1]); },
  deviceHealth: function () { return call('deviceHealth', arguments[0]); },
  deviceUsage: function () { return call('deviceUsage', arguments[0], arguments[1]); },
  latestRelease: function () { return call('latestRelease', arguments[0]); },
  getConfig: function () { return call('getConfig', arguments[0]); },
  updateConfig: function () { return call('updateConfig', arguments[0], arguments[1], arguments[2]); },
  sendCommand: function () { return call('sendCommand', arguments[0], arguments[1], arguments[2], arguments[3], arguments[4]); },
  getCommand: function () { return call('getCommand', arguments[0]); },
  pairDevice: function () { return call('pairDevice', arguments[0]); },

  listChildren: function () { return call('listChildren'); },
  saveChild: async function () {
    const child = await call('saveChild', arguments[0]);
    const children = await call('listChildren');
    if (session) saveSession(Object.assign({}, session, { children }));
    return child;
  },
  removeChild: async function () {
    const result = await call('removeChild', arguments[0]);
    const children = await call('listChildren');
    if (session) saveSession(Object.assign({}, session, { children }));
    return result;
  },
  listQuestions: function () { return call('listQuestions', arguments[0]); },
  getQuestion: function () { return call('getQuestion', arguments[0]); },
  studyToday: function () { return call('studyToday', arguments[0]); },
  listQuestionGroups: function () { return call('listQuestionGroups', arguments[0]); },
  getQuestionGroup: function () { return call('getQuestionGroup', arguments[0]); },
  saveQuestion: function () { return call('saveQuestion', arguments[0]); },
  removeQuestion: function () { return call('removeQuestion', arguments[0]); },
  toggleQuestion: function () { return call('toggleQuestion', arguments[0]); },
  listWrongQuestions: function () { return call('listWrongQuestions', arguments[0]); },
  updateWrongQuestion: function () { return call('updateWrongQuestion', arguments[0], arguments[1]); },
  todayReport: function () { return call('todayReport', arguments[0]); },
  recentAttempts: function () { return call('recentAttempts', arguments[0], arguments[1]); },
  listCommands: function () { return call('listCommands', arguments[0]); },
  getPin: function () { return call('getPin'); },
  setPin: function () { return call('setPin', arguments[0], arguments[1]); },
  verifyPin: function () { return call('verifyPin', arguments[0]); },
  deleteAccount: async function () {
    const result = await call('deleteAccount', arguments[0], arguments[1]);
    session = null;
    loginPromise = null;
    try {
      wx.removeStorageSync(KEYS.session);
    } catch (error) {
      // 忽略
    }
    return result;
  },
  getSubscription: function () { return call('getSubscription'); },
  listPlans: function () { return call('listPlans'); },
  createOrder: function (plan) { return call('createOrder', plan); },
  queryOrder: function (no) { return call('queryOrder', no); },
  listOrders: function () { return call('listOrders'); },
  cancelSubscription: function () { return call('cancelSubscription'); },
  resetDemo: async function () {
    const result = await call('resetDemo');
    session = null;
    loginPromise = null;
    try {
      wx.removeStorageSync(KEYS.session);
    } catch (error) {
      // 忽略
    }
    return result;
  },
};
