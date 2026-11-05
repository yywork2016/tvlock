// 统一信封：{ code, message, data, requestId }，与 server/internal/api/response.go 对齐。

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
  return error;
}

function readConnection() {
  try {
    return wx.getStorageSync(KEYS.connection) || {};
  } catch (error) {
    return {};
  }
}

function request(options) {
  const input = options || {};
  const connection = readConnection();
  const base = String(connection.baseUrl || '').trim().replace(/\/+$/, '');
  if (!base) {
    return Promise.reject(makeError('NO_SERVER', '还没有配置服务器地址'));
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

  return new Promise((resolve, reject) => {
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
        if (res.statusCode === 404 || body.code === 40401) {
          reject(makeError('NOT_IMPLEMENTED', '服务端尚未提供该接口', body));
          return;
        }
        if (res.statusCode === 401 || body.code === 40101) {
          try {
            wx.removeStorageSync(KEYS.token);
            wx.removeStorageSync(KEYS.session);
          } catch (error) {
            // 忽略缓存清理失败
          }
          reject(makeError('UNAUTHORIZED', '登录已过期，请重新进入小程序', body));
          return;
        }
        reject(makeError('API_' + (body.code || res.statusCode), body.message || '请求失败（' + res.statusCode + '）', body));
      },
      fail(error) {
        reject(makeError('NETWORK', '连不上服务器，请检查地址与网络', error));
      },
    });
  });
}

module.exports = { request, makeError, readConnection, KEYS };
