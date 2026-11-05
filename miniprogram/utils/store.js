// 统一数据入口：页面只依赖本文件。
// demo 模式：全部数据来自 utils/mock.js（本机持久化，可完整走通交互）。
// server 模式：所有业务数据走 utils/api.js 对接自建 Go 服务；
//              设备状态变更另由 utils/realtime.js 的长连接推送，失败时降级为轮询。

const mock = require('./mock.js');
const api = require('./api.js');
const { KEYS } = require('./request.js');

const DEFAULT_CONNECTION = {
  mode: 'demo',
  baseUrl: 'http://127.0.0.1:8080',
};

const REMOTE_METHODS = [
  'getDevices',
  'getDevice',
  'unbindDevice',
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
  'getSubscription',
];

let connection = Object.assign({}, DEFAULT_CONNECTION);
let session = null;
let ready = false;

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
  return getConnection();
}

function getBadge() {
  return isDemo() ? '演示数据' : '已连接服务器';
}

function getLocalDataNotice() {
  return isDemo()
    ? '当前为演示数据，所有操作保存在本机'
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

async function getSession() {
  init();
  if (isDemo()) {
    if (!session || session.login_mode !== 'demo') return saveSession(await mock.login());
    return session;
  }
  if (!session || session.login_mode === 'demo') return saveSession(await api.login());
  return session;
}

async function relogin() {
  session = null;
  try {
    wx.removeStorageSync(KEYS.session);
    wx.removeStorageSync(KEYS.token);
  } catch (error) {
    // 忽略
  }
  return getSession();
}

function call(name) {
  const args = Array.prototype.slice.call(arguments, 1);
  init();
  if (!isDemo() && REMOTE_METHODS.indexOf(name) >= 0) {
    return api[name].apply(api, args);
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
  getConfig: function () { return call('getConfig', arguments[0]); },
  updateConfig: function () { return call('updateConfig', arguments[0], arguments[1]); },
  sendCommand: function () { return call('sendCommand', arguments[0], arguments[1], arguments[2], arguments[3]); },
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
  saveQuestion: function () { return call('saveQuestion', arguments[0]); },
  removeQuestion: function () { return call('removeQuestion', arguments[0]); },
  toggleQuestion: function () { return call('toggleQuestion', arguments[0]); },
  listWrongQuestions: function () { return call('listWrongQuestions', arguments[0]); },
  updateWrongQuestion: function () { return call('updateWrongQuestion', arguments[0], arguments[1]); },
  todayReport: function () { return call('todayReport', arguments[0]); },
  recentAttempts: function () { return call('recentAttempts', arguments[0], arguments[1]); },
  listCommands: function () { return call('listCommands', arguments[0]); },
  getPin: function () { return call('getPin'); },
  setPin: function () { return call('setPin', arguments[0]); },
  verifyPin: function () { return call('verifyPin', arguments[0]); },
  getSubscription: function () { return call('getSubscription'); },
  resetDemo: async function () {
    const result = await call('resetDemo');
    session = null;
    try {
      wx.removeStorageSync(KEYS.session);
    } catch (error) {
      // 忽略
    }
    return result;
  },
};
