// 真实服务端适配层：与 server/internal/api 的 /v1 家长端接口一一对应。
// 页面只依赖 utils/store.js，本文件负责把服务端字段归一化成页面使用的形状。

const { request, KEYS, makeError } = require('./request.js');
const { DEFAULT_CONFIG } = require('../config.js');
const fmt = require('./format.js');

function wxLoginCode() {
  return new Promise((resolve, reject) => {
    wx.login({
      success(res) {
        if (res.code) resolve(res.code);
        else reject(makeError('WX_LOGIN', '微信登录失败，请重试'));
      },
      fail(error) {
        reject(makeError('WX_LOGIN', '微信登录失败，请重试', error));
      },
    });
  });
}

// 指令幂等键：同一次家长操作重试时复用，服务端按 (device_id, client_request_id) 去重。
function newRequestId() {
  return 'cmd_' + Date.now() + '_' + Math.floor(Math.random() * 1000000);
}

// 设备回执里的 unsupported / failed 语义转成家长端可读文案。
function commandFailure(raw) {
  if (!raw) return '';
  let value = raw;
  if (typeof raw === 'string') {
    try {
      value = JSON.parse(raw);
    } catch (error) {
      return '';
    }
  }
  if (!value || typeof value !== 'object') return '';
  if (value.reason) return String(value.reason);
  if (value.unsupported) return '当前电视版本不支持该指令';
  if (value.error) return String(value.error);
  return '';
}

function normalizeCommand(command, fallbackId) {
  const item = command || {};
  return {
    id: item.id || fallbackId || '',
    device_id: item.device_id || '',
    type: item.type || '',
    status: item.status || 'pending',
    created_at: item.created_at || '',
    acked_at: item.acked_at || '',
    failure_text: commandFailure(item.result_json || item.result),
  };
}

function normalizeChild(child, familyId) {
  const source = child || {};
  return {
    id: source.id || '',
    family_id: source.family_id || familyId || '',
    name: source.name || '孩子',
    grade: Number(source.grade) || 0,
    avatar: source.avatar || '',
  };
}

function normalizeSession(data) {
  const session = {
    login_mode: data.login_mode || 'wx-login',
    user: data.user || { id: '', nickname: '微信用户', wx_openid: '' },
    family: data.family || { id: '', name: '我的家庭' },
    children: Array.isArray(data.children) ? data.children : [],
  };
  session.children = session.children.map(child => normalizeChild(child, session.family.id));
  return session;
}

async function login() {
  const code = await wxLoginCode();
  let data;
  try {
    data = await request({
      path: '/v1/auth/wx-login',
      method: 'POST',
      data: { code, nickname: '' },
      auth: false,
    });
  } catch (error) {
    if (['NOT_IMPLEMENTED', 'NOT_FOUND', 'API_40401'].indexOf(error.code) < 0) throw error;
    // 服务端未配置 KIDSLOCK_WX_APPID/SECRET 时，用本机稳定 openid 走 dev-login。
    let openid = '';
    try {
      openid = wx.getStorageSync(KEYS.devOpenid) || '';
    } catch (e) {
      openid = '';
    }
    if (!openid) {
      openid = 'wxdev_' + Date.now() + '_' + Math.floor(Math.random() * 1000000);
      try {
        wx.setStorageSync(KEYS.devOpenid, openid);
      } catch (e) {
        // 忽略
      }
    }
    try {
      data = await request({
        path: '/v1/auth/dev-login',
        method: 'POST',
        data: { openid, nickname: '微信用户' },
        auth: false,
      });
    } catch (fallbackError) {
      if (fallbackError.code === 'FORBIDDEN') {
        throw makeError('LOGIN_UNAVAILABLE', '服务端未配置微信登录且已关闭开发登录，请联系管理员配置 KIDSLOCK_WX_APPID/SECRET', fallbackError.detail);
      }
      throw fallbackError;
    }
    data.login_mode = 'dev-login';
  }
  if (data.access_token) {
    try {
      wx.setStorageSync(KEYS.token, data.access_token);
    } catch (e) {
      // 忽略
    }
  }
  return normalizeSession(data);
}

function normalizeState(raw) {
  if (!raw) return null;
  return {
    phase: fmt.normalizePhase(raw.phase),
    remaining_seconds: Number(raw.remaining_seconds) || 0,
    daily_used_seconds: Number(raw.daily_used_seconds) || 0,
    child_id: raw.child_id || '',
    updated_at: raw.updated_at || '',
  };
}

function normalizeDevice(payload) {
  const device = payload.device || payload;
  const state = normalizeState(payload.state || device.state);
  return {
    id: device.id || '',
    name: device.name || '客厅电视',
    model: device.model || '',
    status: device.status || 'unbound',
    online: payload.online === true,
    last_seen_at: device.last_seen_at || '',
    default_child_id: device.default_child_id || (state ? state.child_id : ''),
    config: Object.assign({}, DEFAULT_CONFIG, payload.config || {}),
    config_version: payload.config_version || (payload.config && payload.config.version) || 1,
    state,
    today_usage: payload.today_usage || null,
    children: Array.isArray(payload.children) ? payload.children : [],
    // 设备管理：型号/系统/版本/客户端标识与家长维护的档案。
    brand: device.brand || '',
    android_version: device.android_version || '',
    sdk_int: device.sdk_int || 0,
    app_version: device.app_version || '',
    client_id: device.client_id || '',
    created_at: device.created_at || '',
    profile: payload.profile || null,
  };
}

async function listChildren() {
  const data = await request({ path: '/v1/children' });
  return (data.items || []).map(item => normalizeChild(item));
}

async function getDevices() {
  const result = await Promise.all([
    request({ path: '/v1/devices' }),
    listChildren().catch(() => []),
  ]);
  const items = Array.isArray(result[0].items) ? result[0].items : [];
  const children = result[1];
  return items.map(item => normalizeDevice(Object.assign({}, item, { children })));
}

async function getDevice(id) {
  const data = await request({ path: '/v1/devices/' + id });
  const payload = Object.assign({}, data);
  if (!Array.isArray(payload.children) || !payload.children.length) {
    payload.children = await listChildren().catch(() => []);
  } else {
    payload.children = payload.children.map(item => normalizeChild(item));
  }
  return normalizeDevice(payload);
}

function unbindDevice(id) {
  return request({ path: '/v1/devices/' + id, method: 'DELETE' });
}

// ---------------------------------------------------------------------------
// 设备管理（借鉴 StudyOnTV 家长面板：设备档案、管控能力、检查更新、使用记录）
// ---------------------------------------------------------------------------

function updateDeviceProfile(id, patch) {
  return request({ path: '/v1/devices/' + id, method: 'PATCH', data: patch || {} });
}

async function deviceHealth(id) {
  const data = await request({ path: '/v1/devices/' + id + '/health' });
  return data || {};
}

async function deviceUsage(id, days) {
  const data = await request({ path: '/v1/devices/' + id + '/usage', data: { days: days || 7 } });
  return Array.isArray(data.items) ? data.items : [];
}

function latestRelease(current) {
  const query = current ? { current: current } : {};
  return request({ path: '/v1/app-releases/latest', data: query });
}

async function getConfig(id) {
  const data = await request({ path: '/v1/devices/' + id + '/config' });
  return Object.assign({}, DEFAULT_CONFIG, data || {});
}

async function updateConfig(id, patch, expectedVersion) {
  const body = Object.assign({}, patch || {});
  const version = expectedVersion !== undefined && expectedVersion !== null
    ? expectedVersion
    : body.expected_version;
  if (version) body.expected_version = Number(version);
  const data = await request({ path: '/v1/devices/' + id + '/config', method: 'PUT', data: body });
  return Object.assign({}, DEFAULT_CONFIG, data || {});
}

function sendCommand(id, type, payload, expiresInSeconds, clientRequestId) {
  const body = {
    type: type,
    payload: payload || {},
    client_request_id: clientRequestId || newRequestId(),
  };
  if (expiresInSeconds) body.expires_in_seconds = expiresInSeconds;
  return request({ path: '/v1/devices/' + id + '/commands', method: 'POST', data: body });
}

async function getCommand(id) {
  const data = await request({ path: '/v1/commands/' + id });
  const command = normalizeCommand(Object.assign({}, data.command || {}, { result: data.result }), id);
  command.device_online = data.device_online === true;
  return command;
}

async function listCommands(deviceId) {
  const data = await request({ path: '/v1/devices/' + deviceId + '/commands', data: { limit: 20 } });
  return (data.items || []).map(item => normalizeCommand(Object.assign({}, item, { device_id: item.device_id || deviceId })));
}

async function pairDevice(payload) {
  const data = await request({ path: '/v1/devices/pair', method: 'POST', data: payload });
  return {
    device: normalizeDevice(Object.assign({}, data, { online: true, children: data.children || [] })),
    child: data.child || null,
  };
}

// ---------------------------------------------------------------------------
// 家庭 / 孩子档案
// ---------------------------------------------------------------------------

async function getFamily() {
  const data = await request({ path: '/v1/family' });
  return data.family || {};
}

function updateFamily(name) {
  return request({ path: '/v1/family', method: 'PUT', data: { name } });
}

function saveChild(payload) {
  const input = payload || {};
  const body = { name: input.name, grade: Number(input.grade) || 0, avatar: input.avatar || '' };
  if (input.id) {
    return request({ path: '/v1/children/' + input.id, method: 'PUT', data: body })
      .then(normalizeChild);
  }
  return request({ path: '/v1/children', method: 'POST', data: body }).then(normalizeChild);
}

function removeChild(id) {
  return request({ path: '/v1/children/' + id, method: 'DELETE' });
}

// ---------------------------------------------------------------------------
// 题库
// ---------------------------------------------------------------------------

function normalizeQuestion(item) {
  const source = item || {};
  return {
    id: source.id || '',
    source: source.source === 'custom' ? 'custom' : 'builtin',
    subject: source.subject || 'math',
    grade: Number(source.grade) || 1,
    type: source.type || 'choice',
    stem: source.stem || '',
    options: Array.isArray(source.options) ? source.options : [],
    correct_index: Number(source.correct_index) || 0,
    explanation: source.explanation || '',
    difficulty: source.difficulty || 'normal',
    status: source.status === 'active' ? 'active' : 'disabled',
    created_at: source.created_at || '',
    updated_at: source.updated_at || '',
  };
}

// 题库分页：返回 { items, total, page, page_size, has_more }。
// 方案内置 2000+ 题，一次性拉全量既慢又占内存，列表页按页取。
async function listQuestions(params) {
  const options = params || {};
  const query = {};
  if (options.source) query.source = options.source;
  if (options.subject) query.subject = options.subject;
  if (options.grade !== undefined && options.grade !== null && options.grade !== '') query.grade = options.grade;
  if (options.keyword) query.keyword = options.keyword;
  if (options.page) query.page = options.page;
  if (options.page_size) query.page_size = options.page_size;
  const data = await request({ path: '/v1/questions', data: query });
  return {
    // 后端 builtin 语义为「所有非家庭自定义题」，页面统一展示为一类。
    items: (data.items || []).map(normalizeQuestion),
    total: typeof data.total === 'number' ? data.total : (data.items || []).length,
    page: data.page || 1,
    page_size: data.page_size || (data.items || []).length,
    has_more: !!data.has_more,
  };
}

async function getQuestion(id) {
  const data = await request({ path: '/v1/questions/' + encodeURIComponent(id) });
  return normalizeQuestion(data);
}

// 题组：把若干道题打包成一个可整体下发的学习单元。
// 家长端只读内置题组与本家庭自建题组，服务端按 family_id 做隔离。
// 学习计划：读取孩子今日的按组进度、加练池、到期复习与可领奖励。
// 计划本身在管理后台配置（家长端也可以改 device config），这里只做展示。
async function studyToday(params) {
  const options = params || {};
  const query = {};
  if (options.child_id) query.child_id = options.child_id;
  if (options.device_id) query.device_id = options.device_id;
  const data = await request({ path: '/v1/study/today', data: query });
  return {
    today: data.today || null,
    plan: data.plan || null,
    config_version: data.config_version || 0,
  };
}

async function listQuestionGroups(params) {
  const options = params || {};
  const query = {};
  if (options.subject) query.subject = options.subject;
  if (options.grade !== undefined && options.grade !== null && options.grade !== '') query.grade = options.grade;
  if (options.keyword) query.keyword = options.keyword;
  if (options.page) query.page = options.page;
  if (options.page_size) query.page_size = options.page_size;
  const data = await request({ path: '/v1/question-groups', data: query });
  return {
    items: data.items || [],
    total: typeof data.total === 'number' ? data.total : (data.items || []).length,
    page: data.page || 1,
    page_size: data.page_size || (data.items || []).length,
  };
}

async function getQuestionGroup(id) {
  return request({ path: '/v1/question-groups/' + encodeURIComponent(id) });
}

function questionBody(payload) {
  const input = payload || {};
  return {
    subject: input.subject || 'math',
    grade: Number(input.grade) || 1,
    type: input.type || 'choice',
    stem: input.stem,
    options: input.options || [],
    correct_index: Number(input.correct_index) || 0,
    explanation: input.explanation || '',
    difficulty: input.difficulty || 'normal',
    status: input.status === 'disabled' || input.status === 'inactive' ? 'disabled' : 'active',
  };
}

function saveQuestion(payload) {
  const input = payload || {};
  const body = questionBody(input);
  const target = input.id
    ? request({ path: '/v1/custom-questions/' + input.id, method: 'PUT', data: body })
    : request({ path: '/v1/custom-questions', method: 'POST', data: body });
  return target.then(normalizeQuestion);
}

function removeQuestion(id) {
  return request({ path: '/v1/custom-questions/' + id, method: 'DELETE' });
}

function toggleQuestion(id) {
  return request({ path: '/v1/custom-questions/' + id + '/toggle', method: 'POST', data: {} })
    .then(normalizeQuestion);
}

// ---------------------------------------------------------------------------
// 错题本
// ---------------------------------------------------------------------------

function normalizeWrong(item) {
  const source = item || {};
  const status = source.status || 'pending';
  return {
    id: source.id || '',
    child_id: source.child_id || '',
    question_id: source.question_id || '',
    question_source: source.question_source || 'builtin',
    wrong_count: Number(source.wrong_count) || 0,
    correct_streak: Number(source.correct_streak) || 0,
    last_wrong_at: source.last_wrong_at || '',
    next_review_at: source.next_review_at || '',
    status,
    pinned: !!source.pinned,
    stem: source.stem || '题目已删除',
    subject: source.subject || '',
    subject_name: source.subject ? fmt.subjectName(source.subject) : '未分类',
    grade: Number(source.grade) || 0,
    grade_name: fmt.gradeName(source.grade),
    options: Array.isArray(source.options) ? source.options : [],
    correct_index: Number(source.correct_index) || 0,
    explanation: source.explanation || '',
    difficulty: source.difficulty || '',
    child_name: source.child_name || '未知',
    last_wrong_text: fmt.relativeTime(source.last_wrong_at),
    next_review_text: source.next_review_at ? fmt.relativeTime(source.next_review_at) : '不再自动回流',
    status_label: status === 'mastered' ? '已掌握' : status === 'archived' ? '已归档' : '待复习',
  };
}

async function listWrongQuestions(params) {
  const options = params || {};
  const query = {};
  if (options.child_id) query.child_id = options.child_id;
  if (options.subject) query.subject = options.subject;
  if (options.include_archived === true) query.include_archived = 'true';
  const data = await request({ path: '/v1/wrong-questions', data: query });
  return (data.items || []).map(normalizeWrong);
}

function updateWrongQuestion(id, action) {
  return request({ path: '/v1/wrong-questions/' + id + '/actions', method: 'POST', data: { action } })
    .then(normalizeWrong);
}

// ---------------------------------------------------------------------------
// 报表 / PIN / 订阅
// ---------------------------------------------------------------------------

function todayReport(childId) {
  const query = childId ? { child_id: childId } : {};
  return request({ path: '/v1/reports/today', data: query });
}

async function recentAttempts(childId, limit) {
  const query = { limit: limit || 5 };
  if (childId) query.child_id = childId;
  const data = await request({ path: '/v1/reports/recent-attempts', data: query });
  return (data.items || []).map(item => ({
    id: item.id || '',
    child_name: item.child_name || '孩子',
    stem: item.stem || '一道题目',
    subject_name: item.subject ? fmt.subjectName(item.subject) : '',
    is_correct: !!item.is_correct,
    time_text: fmt.relativeTime(item.answered_at),
  }));
}

// 订阅与支付：价格与可售状态全部来自服务端，客户端不参与定价。
async function listPlans() {
  return request({ path: '/v1/subscriptions/plans' });
}

// 下单：服务端返回 sign_data / pay_sig / signature，前端直接交给 wx.requestVirtualPayment。
async function createOrder(plan) {
  return request({ path: '/v1/subscriptions/create', method: 'POST', data: { plan } });
}

// 查单：支付成功后轮询它，等发货推送把权益写进库。
async function queryOrder(outTradeNo) {
  return request({ path: '/v1/subscriptions/orders/' + encodeURIComponent(outTradeNo) });
}

async function listOrders() {
  const data = await request({ path: '/v1/subscriptions/orders' });
  return data.items || [];
}

// 当前渠道是一次性购买，没有自动续费；接口如实返回语义，不假装取消成功。
async function cancelSubscription() {
  return request({ path: '/v1/subscriptions/cancel', method: 'POST' });
}

function getPin() {
  return request({ path: '/v1/family/pin' });
}

function setPin(pin, oldPin) {
  const data = { pin };
  if (oldPin) data.old_pin = oldPin;
  return request({ path: '/v1/family/pin', method: 'PUT', data });
}

function verifyPin(pin) {
  return request({ path: '/v1/family/pin/verify', method: 'POST', data: { pin } });
}

// 注销账号：二次确认文案 + 现有 PIN，服务端级联清理并解绑全部设备。
function deleteAccount(confirmText, pin) {
  return request({ path: '/v1/account', method: 'DELETE', data: { confirm: confirmText, pin: pin || '' } });
}

function getSubscription() {
  return request({ path: '/v1/subscription' });
}

module.exports = {
  login,
  getFamily,
  updateFamily,
  getDevices,
  getDevice,
  unbindDevice,
  updateDeviceProfile,
  deviceHealth,
  deviceUsage,
  latestRelease,
  getConfig,
  updateConfig,
  sendCommand,
  getCommand,
  listCommands,
  pairDevice,
  listChildren,
  saveChild,
  removeChild,
  listQuestions,
  getQuestion,
  studyToday,
  listQuestionGroups,
  getQuestionGroup,
  saveQuestion,
  removeQuestion,
  toggleQuestion,
  listWrongQuestions,
  updateWrongQuestion,
  todayReport,
  recentAttempts,
  getPin,
  setPin,
  verifyPin,
  deleteAccount,
  getSubscription,
  listPlans,
  createOrder,
  queryOrder,
  listOrders,
  cancelSubscription,
};
