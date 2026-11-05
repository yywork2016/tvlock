// 家长端长连接：订阅 /v1/ws/parent 的设备状态、指令回执与内容变更。
// 连接不可用时自动退避重连；页面层仍保留低频轮询作为兜底。

const { KEYS, readConnection } = require('./request.js');

const IGNORED_TYPES = ['hello', 'snapshot', 'pong'];
const MAX_RETRY_DELAY = 20000;

let task = null;
let listener = null;
let retryTimer = null;
let pingTimer = null;
let retryDelay = 2000;
let closedByUser = true;

function wsBase(baseUrl) {
  const url = String(baseUrl || '').trim().replace(/\/+$/, '');
  if (url.indexOf('https://') === 0) return 'wss://' + url.slice(8);
  if (url.indexOf('http://') === 0) return 'ws://' + url.slice(7);
  return '';
}

function readToken() {
  try {
    return wx.getStorageSync(KEYS.token) || '';
  } catch (error) {
    return '';
  }
}

function stopPing() {
  if (pingTimer) clearInterval(pingTimer);
  pingTimer = null;
}

function startPing() {
  stopPing();
  pingTimer = setInterval(() => {
    if (!task) return;
    try {
      task.send({ data: JSON.stringify({ type: 'ping' }), fail: () => {} });
    } catch (error) {
      // 连接已关闭，等待 onClose 重连
    }
  }, 30000);
}

function scheduleRetry() {
  if (closedByUser) return;
  if (retryTimer) clearTimeout(retryTimer);
  const delay = retryDelay;
  retryDelay = Math.min(MAX_RETRY_DELAY, Math.floor(delay * 1.6));
  retryTimer = setTimeout(() => {
    retryTimer = null;
    open();
  }, delay);
}

function handleMessage(raw) {
  let payload = raw;
  if (typeof payload === 'string') {
    try {
      payload = JSON.parse(payload);
    } catch (error) {
      return;
    }
  }
  if (!payload || !payload.type) return;
  if (IGNORED_TYPES.indexOf(payload.type) >= 0) return;
  if (listener) listener(payload.type, payload.data || {});
}

function open() {
  if (closedByUser) return;
  const connection = readConnection();
  if (connection.mode !== 'server') return;
  const base = wsBase(connection.baseUrl);
  if (!base) return;
  const token = readToken();
  if (!token) {
    scheduleRetry();
    return;
  }
  const url = base + '/v1/ws/parent?token=' + encodeURIComponent(token);
  let socketTask = null;
  try {
    socketTask = wx.connectSocket({
      url,
      header: { Authorization: 'Bearer ' + token },
      fail: () => scheduleRetry(),
    });
  } catch (error) {
    scheduleRetry();
    return;
  }
  task = socketTask;

  // 所有回调都绑定到这条连接本身：旧连接延迟触发的 onClose 不能把
  // 已经建立的新连接置空，否则会多开一条连接并反复抖动。
  socketTask.onOpen(() => {
    if (task !== socketTask) return;
    retryDelay = 2000;
    startPing();
  });
  socketTask.onMessage(res => {
    if (task !== socketTask) return;
    handleMessage(res.data);
  });
  socketTask.onError(() => {
    // onClose 紧随其后，统一在那里重连
  });
  socketTask.onClose(() => {
    if (task !== socketTask) return;
    task = null;
    stopPing();
    scheduleRetry();
  });
}

function connect(onEvent) {
  disconnect();
  const connection = readConnection();
  if (connection.mode !== 'server' || !wsBase(connection.baseUrl)) return false;
  listener = typeof onEvent === 'function' ? onEvent : null;
  closedByUser = false;
  retryDelay = 2000;
  open();
  return true;
}

function disconnect() {
  closedByUser = true;
  if (retryTimer) clearTimeout(retryTimer);
  retryTimer = null;
  stopPing();
  listener = null;
  if (task) {
    try {
      task.close({ code: 1000, reason: 'page hidden' });
    } catch (error) {
      // 忽略关闭异常
    }
    task = null;
  }
}

function isConnected() {
  return !!task;
}

module.exports = { connect, disconnect, isConnected };
