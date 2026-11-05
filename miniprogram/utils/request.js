// 统一信封：{ code, message, data, requestId }，与 server/internal/api/response.go 对齐。
// 业务码：40001 参数错误 / 40101 未登录 / 40301 禁止 / 40302 需要订阅 /
//         40401 资源或功能不存在 / 40901 版本冲突 / 41001 已过期 / 42901 限流。

const KEYS = {
  token: 'kl_token',
  connection: 'kl_connection',
  session: 'kl_session',
  devOpenid: 'kl_dev_openid',
};

function makeError(code, message, detail) {
  const error = new Error(message || '请求失败');
  error.code = code;
  error.detail = detail;
  if (detail && typeof detail === 'object') {
    error.serverCode = detail.code;
    error.serverData = detail.data;
  }
  return error;
}

// 401 时由 store.js 注入「清内存会话 + 重新登录」，request.js 不反向依赖 store/api，
// 避免 require 循环；多个并发 401 共用同一个登录 Promise。
let reauthHandler = null;
let pendingReauth = null;

function setReauthHandler(fn) {
  reauthHandler = typeof fn === 'function' ? fn : null;
}

function clearAuthStorage() {
  try {
    wx.removeStorageSync(KEYS.token);
    wx.removeStorageSync(KEYS.session);
  } catch (error) {
    // 忽略缓存清理失败
  }
}

function runReauth() {
  if (!reauthHandler) return Promise.reject(makeError('UNAUTHORIZED', '登录已过期，请重新进入小程序'));
  if (!pendingReauth) {
    pendingReauth = Promise.resolve()
      .then(() => reauthHandler())
      .then(
        value => { pendingReauth = null; return value; },
        error => { pendingReauth = null; throw error; }
      );
  }
  return pendingReauth;
}

function readConnection() {
  try {
    return wx.getStorageSync(KEYS.connection) || {};
  } catch (error) {
    return {};
  }
}

function isUnauthorized(res, body) {
  return res.statusCode === 401 || (body && body.code === 40101);
}

function classify(res, body) {
  const code = body && body.code;
  const message = (body && body.message) || '';
  if (code === 40302) {
    return makeError('UPGRADE_REQUIRED', '该功能属于订阅版，请升级后使用', body);
  }
  if (code === 40901 || res.statusCode === 409) {
    return makeError('CONFLICT', message || '数据已被其他家长修改，请刷新后重试', body);
  }
  if (code === 42901 || res.statusCode === 429) {
    return makeError('RATE_LIMITED', message || '操作太频繁，请稍后再试', body);
  }
  if (code === 40301 || res.statusCode === 403) {
    return makeError('FORBIDDEN', message || '没有权限执行此操作', body);
  }
  if (code === 40401) {
    // 业务 404 是「资源不存在 / 功能未开放」，不等于服务端没实现该接口。
    return makeError('NOT_IMPLEMENTED', message || '资源不存在或该功能尚未开放', body);
  }
  if (res.statusCode === 404) {
    return makeError('NOT_FOUND', '接口不存在（HTTP 404），请检查服务端版本与地址', body);
  }
  if (code === 41001) {
    return makeError('EXPIRED', message || '内容已过期，请刷新后重试', body);
  }
  return makeError('API_' + (code || res.statusCode), message || '请求失败（' + res.statusCode + '）', body);
}

function doRequest(input, retried) {
  return new Promise((resolve, reject) => {
    const connection = readConnection();
    const base = String(connection.baseUrl || '').trim().replace(/\/+$/, '');
    if (!base) {
      reject(makeError('NO_SERVER', '还没有配置服务器地址'));
      return;
    }
    const header = { 'Content-Type': 'application/json' };
    if (input.auth !== false) {
      let token = '';
      try {
        token = wx.getStorageSync(KEYS.token) || '';
      } catch (error) {
        token = '';
      }
      if (token) header.Authorization = 'Bearer ' + token;
    }

    wx.request({
      url: base + input.path,
      method: input.method || 'GET',
      data: input.data || {},
      header,
      timeout: input.timeout || 8000,
      success(res) {
        const body = res.data && typeof res.data === 'object' ? res.data : {};
        if (res.statusCode >= 200 && res.statusCode < 300 && body.code === 0) {
          resolve(body.data || {});
          return;
        }
        if (isUnauthorized(res, body)) {
          clearAuthStorage();
          // 登录接口本身不重试；普通请求只自动重登并重试一次，避免 401 死循环。
          if (input.auth === false || retried) {
            reject(makeError('UNAUTHORIZED', body.message || '登录已过期，请重新进入小程序', body));
            return;
          }
          runReauth().then(
            () => doRequest(input, true).then(resolve, reject),
            () => reject(makeError('UNAUTHORIZED', '登录已过期，请重新进入小程序', body))
          );
          return;
        }
        reject(classify(res, body));
      },
      fail(error) {
        reject(makeError('NETWORK', '连不上服务器，请检查地址与网络', error));
      },
    });
  });
}

function request(options) {
  return doRequest(options || {}, false);
}

module.exports = { request, makeError, readConnection, setReauthHandler, KEYS };
