// 演示数据层：完整模拟家长端所需的全部业务数据，写入 wx.setStorageSync 持久化。
// 页面与真实后端共用 utils/store.js 的方法签名，切换连接方式时页面无需改动。

const { DEFAULT_CONFIG } = require('../config.js');
const fmt = require('./format.js');

const STORAGE_KEY = 'kl_mock_state_v1';

let state = null;

function uid(prefix) {
  return prefix + '_' + Date.now().toString(36) + Math.random().toString(36).slice(2, 7);
}

function isoAt(offsetSeconds) {
  return fmt.nowISO(offsetSeconds || 0);
}

function builtinQuestions() {
  return [
    { id: 'q_b1', source: 'builtin', subject: 'math', grade: 1, type: 'choice', stem: '3 + 4 等于几？', options: ['5', '6', '7', '8'], correct_index: 2, explanation: '3 往后数 4 个数：4、5、6、7。', difficulty: 'easy', status: 'active' },
    { id: 'q_b2', source: 'builtin', subject: 'math', grade: 2, type: 'choice', stem: '12 × 3 等于几？', options: ['26', '36', '32', '46'], correct_index: 1, explanation: '12 × 3 = 12 + 12 + 12 = 36。', difficulty: 'easy', status: 'active' },
    { id: 'q_b3', source: 'builtin', subject: 'math', grade: 3, type: 'choice', stem: '长方形长 8 厘米、宽 5 厘米，周长是多少？', options: ['13 厘米', '26 厘米', '40 厘米', '45 厘米'], correct_index: 1, explanation: '周长 =（长 + 宽）× 2 =（8 + 5）× 2 = 26 厘米。', difficulty: 'normal', status: 'active' },
    { id: 'q_b4', source: 'builtin', subject: 'math', grade: 3, type: 'choice', stem: '下面哪个数是偶数？', options: ['17', '21', '28', '35'], correct_index: 2, explanation: '能被 2 整除的是偶数，28 ÷ 2 = 14。', difficulty: 'easy', status: 'active' },
    { id: 'q_b5', source: 'builtin', subject: 'pinyin', grade: 1, type: 'choice', stem: '「春」的正确读音是？', options: ['chūn', 'cūn', 'chūng', 'qūn'], correct_index: 0, explanation: '声母是翘舌音 ch，韵母是 un，第一声。', difficulty: 'easy', status: 'active' },
    { id: 'q_b6', source: 'builtin', subject: 'pinyin', grade: 1, type: 'choice', stem: '「妈」字的声母是？', options: ['b', 'm', 'n', 'f'], correct_index: 1, explanation: 'mā 的声母是 m。', difficulty: 'easy', status: 'active' },
    { id: 'q_b7', source: 'builtin', subject: 'english', grade: 1, type: 'choice', stem: 'apple 的中文意思是？', options: ['香蕉', '苹果', '橘子', '葡萄'], correct_index: 1, explanation: 'apple = 苹果。', difficulty: 'easy', status: 'active' },
    { id: 'q_b8', source: 'builtin', subject: 'english', grade: 3, type: 'choice', stem: '哪个单词表示「星期四」？', options: ['Tuesday', 'Wednesday', 'Thursday', 'Saturday'], correct_index: 2, explanation: 'Thursday = 星期四。', difficulty: 'normal', status: 'active' },
    { id: 'q_b9', source: 'builtin', subject: 'poetry', grade: 2, type: 'choice', stem: '「床前明月光」的下一句是？', options: ['疑是地上霜', '低头思故乡', '举头望明月', '春眠不觉晓'], correct_index: 0, explanation: '李白《静夜思》：床前明月光，疑是地上霜。', difficulty: 'easy', status: 'active' },
    { id: 'q_b10', source: 'builtin', subject: 'poetry', grade: 3, type: 'choice', stem: '「春眠不觉晓」的作者是？', options: ['李白', '杜甫', '孟浩然', '白居易'], correct_index: 2, explanation: '出自孟浩然《春晓》。', difficulty: 'normal', status: 'active' },
    { id: 'q_b11', source: 'builtin', subject: 'math', grade: 1, type: 'judge', stem: '9 比 6 大。', options: ['正确', '错误'], correct_index: 0, explanation: '9 在 6 的后面，所以 9 更大。', difficulty: 'easy', status: 'active' },
    { id: 'q_b12', source: 'builtin', subject: 'english', grade: 2, type: 'judge', stem: 'cat 的中文意思是「猫」。', options: ['正确', '错误'], correct_index: 0, explanation: 'cat = 猫。', difficulty: 'easy', status: 'active' },
  ];
}

function defaultState() {
  const children = [
    { id: 'c_1', family_id: 'f_1', name: '小明', grade: 3, avatar: '🧒' },
    { id: 'c_2', family_id: 'f_1', name: '小兰', grade: 1, avatar: '👧' },
  ];
  const config = Object.assign({}, DEFAULT_CONFIG, {
    version: 3,
    updated_at: isoAt(-3600),
  });
  return {
    user: { id: 'u_1', wx_openid: 'oxTwE_5Kd8vN2mQ9pLzB7aRc', nickname: '微信用户', status: 'active' },
    family: { id: 'f_1', owner_id: 'u_1', name: '我们的家', created_at: isoAt(-864000) },
    children,
    devices: [
      {
        id: 'd_1',
        name: '客厅电视',
        brand: '小米',
        model: 'Xiaomi TV A Pro 55',
        status: 'bound',
        online: true,
        default_child_id: 'c_1',
        last_seen_at: isoAt(-8),
        config: Object.assign({}, config),
        state: { phase: 'watching', child_id: 'c_1', remaining_seconds: 452, daily_used_seconds: 2280, updated_at: isoAt(0) },
        today_usage: { watched_seconds: 2280, unlock_count: 3, offline_unlock_count: 0 },
      },
      {
        id: 'd_2',
        name: '书房小电视',
        brand: 'TCL',
        model: 'TCL 43V6E',
        status: 'bound',
        online: false,
        default_child_id: 'c_2',
        last_seen_at: isoAt(-7200),
        config: Object.assign({}, config, { unlock_minutes: 5, daily_limit_minutes: 60, version: 2 }),
        state: { phase: 'locked', child_id: 'c_2', remaining_seconds: 0, daily_used_seconds: 900, updated_at: isoAt(-7200) },
        today_usage: { watched_seconds: 900, unlock_count: 1, offline_unlock_count: 1 },
      },
    ],
    questions: builtinQuestions().concat([
      { id: 'q_c1', source: 'custom', subject: 'math', grade: 3, type: 'choice', stem: '妈妈买了 3 盒草莓，每盒 8 颗，一共多少颗？', options: ['18 颗', '24 颗', '32 颗'], correct_index: 1, explanation: '3 × 8 = 24。', difficulty: 'normal', status: 'active', created_at: isoAt(-172800), updated_at: isoAt(-172800) },
      { id: 'q_c2', source: 'custom', subject: 'poetry', grade: 1, type: 'judge', stem: '「鹅鹅鹅」的作者是骆宾王。', options: ['正确', '错误'], correct_index: 0, explanation: '出自骆宾王《咏鹅》。', difficulty: 'easy', status: 'active', created_at: isoAt(-86400), updated_at: isoAt(-86400) },
    ]),
    wrongQuestions: [
      { id: 'w_1', child_id: 'c_1', question_id: 'q_b3', question_source: 'builtin', wrong_count: 2, correct_streak: 0, last_wrong_at: isoAt(-5400), next_review_at: isoAt(82800), status: 'pending', pinned: false },
      { id: 'w_2', child_id: 'c_1', question_id: 'q_b10', question_source: 'builtin', wrong_count: 1, correct_streak: 1, last_wrong_at: isoAt(-90000), next_review_at: isoAt(172800), status: 'pending', pinned: false },
      { id: 'w_3', child_id: 'c_2', question_id: 'q_b5', question_source: 'builtin', wrong_count: 3, correct_streak: 0, last_wrong_at: isoAt(-3600), next_review_at: isoAt(79200), status: 'pending', pinned: true },
      { id: 'w_4', child_id: 'c_1', question_id: 'q_b8', question_source: 'builtin', wrong_count: 2, correct_streak: 2, last_wrong_at: isoAt(-259200), next_review_at: '', status: 'mastered', pinned: false },
    ],
    attempts: [
      { id: 'a_1', device_id: 'd_1', child_id: 'c_1', question_id: 'q_b3', is_correct: false, answered_at: isoAt(-5400), duration_ms: 21000 },
      { id: 'a_2', device_id: 'd_1', child_id: 'c_1', question_id: 'q_b2', is_correct: true, answered_at: isoAt(-5100), duration_ms: 9000 },
      { id: 'a_3', device_id: 'd_1', child_id: 'c_1', question_id: 'q_b9', is_correct: true, answered_at: isoAt(-4200), duration_ms: 12000 },
      { id: 'a_4', device_id: 'd_1', child_id: 'c_1', question_id: 'q_b1', is_correct: true, answered_at: isoAt(-3300), duration_ms: 7000 },
      { id: 'a_5', device_id: 'd_2', child_id: 'c_2', question_id: 'q_b5', is_correct: false, answered_at: isoAt(-3600), duration_ms: 18000 },
      { id: 'a_6', device_id: 'd_2', child_id: 'c_2', question_id: 'q_b6', is_correct: true, answered_at: isoAt(-3300), duration_ms: 11000 },
    ],
    commands: [
      { id: 'cmd_1', device_id: 'd_1', type: 'temp_unlock', payload: { minutes: 10 }, status: 'acked', created_at: isoAt(-1500), acked_at: isoAt(-1495) },
      { id: 'cmd_2', device_id: 'd_1', type: 'verify', payload: {}, status: 'acked', created_at: isoAt(-2400), acked_at: isoAt(-2396) },
      { id: 'cmd_3', device_id: 'd_1', type: 'lock', payload: {}, status: 'acked', created_at: isoAt(-5400), acked_at: isoAt(-5396) },
    ],
    pin: '',
    // 与服务端 /v1/subscriptions/current 保持同一形状，页面不需要分叉处理。
    subscription: {
      plan: 'free',
      status: 'free',
      active: false,
      started_at: '',
      expires_at: '',
      days_left: 0,
      auto_renew: false,
      features: { custom_questions: false, wrong_book: false, full_report: false, remote_capture: false },
      plans: [
        {
          key: 'monthly', name: '月卡', price_cents: 990, price_label: '¥9.9',
          duration_days: 30, per_day_label: '约 0.3 元/天', badge: '先试一个月',
          features: ['自定义题目不限量', '错题本与讲解', '完整学习报告', '远程查看屏幕'],
          available: true,
        },
        {
          key: 'yearly', name: '年卡', price_cents: 9900, price_label: '¥99',
          duration_days: 365, per_day_label: '约 8.3 元/月', badge: '最划算',
          features: ['月卡全部功能', '折合每月更便宜', '到期不自动扣费'],
          available: true,
        },
      ],
      // 本地预览没有支付通道：页面据此显示「开通中」而不是给出假的支付按钮。
      pay_enabled: false,
      pending_order: null,
      orders: [],
    },
  };
}

function load() {
  if (state) return state;
  try {
    const saved = wx.getStorageSync(STORAGE_KEY);
    if (saved && saved.user && Array.isArray(saved.devices) && Array.isArray(saved.questions)) {
      state = saved;
      return state;
    }
  } catch (error) {
    // 存储不可用时退回内存态
  }
  state = defaultState();
  persist();
  return state;
}

function persist() {
  try {
    wx.setStorageSync(STORAGE_KEY, state);
  } catch (error) {
    // 忽略存储写入失败
  }
}

function init() {
  load();
}

function findDevice(id) {
  return load().devices.find(item => item.id === id) || null;
}

function publicConfig(device) {
  return Object.assign({}, DEFAULT_CONFIG, device.config || {});
}

function publicDevice(device) {
  const rawState = device.state ? Object.assign({}, device.state) : null;
  return {
    id: device.id,
    name: device.name || '客厅电视',
    brand: device.brand || '',
    model: device.model || '',
    status: device.status,
    online: device.online === true,
    last_seen_at: device.last_seen_at || '',
    default_child_id: device.default_child_id || (rawState ? rawState.child_id : ''),
    config: publicConfig(device),
    config_version: publicConfig(device).version || 1,
    state: rawState,
    today_usage: device.today_usage || null,
    children: load().children.slice(),
    app_version: device.app_version || '0.1.0-m0',
    android_version: device.android_version || 'Android 9',
    sdk_int: device.sdk_int || 28,
    client_id: device.client_id || 'demo-client-' + device.id,
    created_at: device.created_at || isoAt(-864000),
    profile: device.profile || { note: device.note || '', health: null, health_at: '' },
  };
}

function delay(value) {
  return new Promise(resolve => setTimeout(() => resolve(value), 180));
}

function login() {
  const data = load();
  return Promise.resolve({
    login_mode: 'demo',
    user: Object.assign({}, data.user),
    family: Object.assign({}, data.family),
    children: data.children.map(item => Object.assign({}, item)),
  });
}

function getDevices() {
  const devices = load().devices.slice().sort((a, b) => (a.online === b.online ? 0 : a.online ? -1 : 1));
  return delay(devices.map(publicDevice));
}

function getDevice(id) {
  const device = findDevice(id);
  if (!device) return Promise.reject(new Error('设备不存在或已解绑'));
  return delay(publicDevice(device));
}

function unbindDevice(id) {
  const data = load();
  data.devices = data.devices.filter(item => item.id !== id);
  persist();
  return delay({ device_id: id, status: 'unbound' });
}

function getConfig(id) {
  const device = findDevice(id);
  if (!device) return Promise.reject(new Error('设备不存在或已解绑'));
  return delay(publicConfig(device));
}

function updateConfig(id, patch) {
  const device = findDevice(id);
  if (!device) return Promise.reject(new Error('设备不存在或已解绑'));
  const next = Object.assign({}, publicConfig(device), patch || {});
  next.version = (Number(next.version) || 1) + 1;
  next.updated_at = isoAt(0);
  device.config = next;
  persist();
  return delay(next);
}

// 设备管理的演示实现：与服务端接口同形，方便离线走通交互。
function updateDeviceProfile(id, patch) {
  const device = findDevice(id);
  if (!device) return Promise.reject(new Error('设备不存在或已解绑'));
  const input = patch || {};
  if (input.name !== undefined) device.name = String(input.name).trim() || '客厅电视';
  if (input.note !== undefined) device.note = String(input.note).trim();
  device.profile = Object.assign({}, device.profile || {}, { name: device.name, note: device.note || '' });
  persist();
  return delay({ device: publicDevice(device), profile: device.profile });
}

function deviceHealth(id) {
  const device = findDevice(id);
  if (!device) return Promise.reject(new Error('设备不存在或已解绑'));
  return delay({
    note: device.note || '',
    health_at: isoAt(-8),
    health: {
      app_version: '0.1.0-m0',
      permissions: {
        foreground_service: true,
        overlay: true,
        usage_access: true,
        accessibility: device.online !== false,
        notifications: true,
        battery_optimization_exempt: false,
        device_admin: false,
      },
    },
  });
}

function deviceUsage(id, days) {
  const device = findDevice(id);
  if (!device) return Promise.reject(new Error('设备不存在或已解绑'));
  const count = Number(days) || 7;
  const items = [];
  for (let i = count - 1; i >= 0; i--) {
    const d = new Date(Date.now() - i * 86400000);
    const key = d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0');
    const seed = (count - i) * 17;
    items.push({
      date: key,
      sessions: i === 0 ? 3 : (i % 3 === 0 ? 2 : 1),
      watched_seconds: i === 0 ? (device.today_usage ? device.today_usage.watched_seconds : 0) : 600 + seed * 30,
      offline_sessions: 0,
    });
  }
  return delay(items);
}

function latestRelease() {
  return delay({
    platform: 'tv',
    latest: { version: '0.1.0-m0', notes: '演示版本', force_update: false, download_url: '' },
    update_available: false,
    force_update: false,
    current_version: '0.1.0-m0',
  });
}

function applyCommand(device, type, payload) {
  const options = payload || {};
  const data = load();
  if (!device.state) {
    device.state = { phase: 'locked', child_id: device.default_child_id || '', remaining_seconds: 0, daily_used_seconds: 0, updated_at: isoAt(0) };
  }
  const current = device.state;
  switch (type) {
    case 'lock':
      current.phase = 'parent_lock';
      current.remaining_seconds = 0;
      break;
    case 'release_parent_lock':
      current.phase = 'locked';
      current.remaining_seconds = 0;
      break;
    case 'verify':
      current.phase = 'verify';
      break;
    case 'temp_unlock':
      current.phase = 'watching';
      current.remaining_seconds = (Number(options.minutes) || 10) * 60;
      device.today_usage.unlock_count = (device.today_usage.unlock_count || 0) + 1;
      break;
    case 'end_temp_unlock':
      current.phase = 'locked';
      current.remaining_seconds = 0;
      break;
    case 'switch_child':
      if (options.child_id) {
        current.child_id = options.child_id;
        device.default_child_id = options.child_id;
      }
      break;
    case 'capture':
      break;
    default:
      break;
  }
  current.updated_at = isoAt(0);
  data.commands = data.commands || [];
  return current;
}

function sendCommand(id, type, payload, ttl) {
  const device = findDevice(id);
  if (!device) return Promise.reject(new Error('设备不存在或已解绑'));
  const data = load();
  const command = {
    id: uid('cmd'),
    device_id: id,
    type,
    payload: payload || {},
    status: device.online ? 'delivered' : 'pending',
    created_at: isoAt(0),
    acked_at: '',
    expires_at: isoAt(ttl || 600),
  };
  data.commands.unshift(command);
  if (device.online) applyCommand(device, type, payload);
  persist();

  if (device.online) {
    setTimeout(() => {
      const current = load();
      const target = current.commands.find(item => item.id === command.id);
      if (target) {
        target.status = 'acked';
        target.acked_at = isoAt(0);
        const d = findDevice(id);
        if (d && d.state && type === 'verify') {
          d.state.phase = 'watching';
          d.state.updated_at = isoAt(0);
        }
        persist();
      }
    }, 1100);
  }
  return delay({
    command_id: command.id,
    type,
    status: command.status,
    expires_at: command.expires_at,
  });
}

function getCommand(id) {
  const data = load();
  const command = data.commands.find(item => item.id === id) || null;
  const device = command ? findDevice(command.device_id) : null;
  return Promise.resolve({
    id: id,
    type: command ? command.type : '',
    status: command ? command.status : 'expired',
    created_at: command ? command.created_at : '',
    acked_at: command ? command.acked_at : '',
    device_online: device ? device.online === true : false,
  });
}

function listCommands(deviceId) {
  const data = load();
  return delay(data.commands.filter(item => !deviceId || item.device_id === deviceId).slice(0, 20));
}

function pairDevice(payload) {
  const input = payload || {};
  const code = String(input.pairing_code || '').trim();
  const token = String(input.pairing_token || '').trim();
  if (!code && !token) return Promise.reject(new Error('请扫描电视上的二维码或输入 6 位配对码'));
  if (code && !/^\d{6}$/.test(code)) return Promise.reject(new Error('配对码应为 6 位数字'));

  const data = load();
  const child = data.children.find(item => item.id === input.child_id) || data.children[0];
  const device = {
    id: uid('d'),
    name: String(input.device_name || '客厅电视').trim() || '客厅电视',
    brand: 'Android TV',
    model: input.device_model || 'Android TV 设备',
    status: 'bound',
    online: true,
    default_child_id: child ? child.id : '',
    last_seen_at: isoAt(0),
    config: Object.assign({}, DEFAULT_CONFIG, { version: 1, updated_at: isoAt(0) }),
    state: { phase: 'locked', child_id: child ? child.id : '', remaining_seconds: 0, daily_used_seconds: 0, updated_at: isoAt(0) },
    today_usage: { watched_seconds: 0, unlock_count: 0, offline_unlock_count: 0 },
  };
  data.devices.unshift(device);
  persist();
  return delay({ device: publicDevice(device), child: child || null });
}

function listChildren() {
  return delay(load().children.map(item => Object.assign({}, item)));
}

function saveChild(payload) {
  const input = payload || {};
  const name = String(input.name || '').trim();
  if (!name) return Promise.reject(new Error('请填写孩子昵称'));
  const data = load();
  if (input.id) {
    const child = data.children.find(item => item.id === input.id);
    if (!child) return Promise.reject(new Error('孩子档案不存在'));
    child.name = name;
    child.grade = Number(input.grade) || 1;
    child.avatar = input.avatar || child.avatar;
    persist();
    return delay(Object.assign({}, child));
  }
  const child = {
    id: uid('c'),
    family_id: data.family.id,
    name,
    grade: Number(input.grade) || 1,
    avatar: input.avatar || '🧒',
  };
  data.children.push(child);
  persist();
  return delay(Object.assign({}, child));
}

function removeChild(id) {
  const data = load();
  data.children = data.children.filter(item => item.id !== id);
  data.wrongQuestions = data.wrongQuestions.filter(item => item.child_id !== id);
  persist();
  return delay({ id });
}

function listQuestions(params) {
  const options = params || {};
  let items = load().questions.slice();
  if (options.source) items = items.filter(item => item.source === options.source);
  if (options.subject) items = items.filter(item => item.subject === options.subject);
  if (options.grade !== undefined && options.grade !== null && options.grade !== '') {
    items = items.filter(item => Number(item.grade) === Number(options.grade));
  }
  if (options.keyword) {
    const keyword = String(options.keyword).trim();
    items = items.filter(item => item.stem.indexOf(keyword) >= 0);
  }
  items.sort((a, b) => (a.source === b.source ? 0 : a.source === 'custom' ? -1 : 1));
  const total = items.length;
  const pageSize = Number(options.page_size) > 0 ? Number(options.page_size) : total;
  const page = Number(options.page) > 0 ? Number(options.page) : 1;
  const start = (page - 1) * pageSize;
  return delay({
    items: items.slice(start, start + pageSize).map(item => Object.assign({}, item)),
    total,
    page,
    page_size: pageSize,
    has_more: start + pageSize < total,
  });
}

function getQuestion(id) {
  const hit = load().questions.find(item => item.id === id);
  if (!hit) return Promise.reject(new Error('题目不存在或已被删除'));
  return delay(Object.assign({}, hit));
}

function saveQuestion(payload) {
  const input = payload || {};
  const stem = String(input.stem || '').trim();
  if (!stem) return Promise.reject(new Error('请填写题干'));
  if (stem.length > 200) return Promise.reject(new Error('题干不能超过 200 字'));
  const options = Array.isArray(input.options) ? input.options.map(item => String(item).trim()).filter(item => item) : [];
  if (options.length < 2 || options.length > 4) return Promise.reject(new Error('请填写 2–4 个选项'));
  if (options.some(item => item.length > 40)) return Promise.reject(new Error('单个选项不能超过 40 字'));
  const correctIndex = Number(input.correct_index);
  if (!Number.isFinite(correctIndex) || correctIndex < 0 || correctIndex >= options.length) {
    return Promise.reject(new Error('请选择正确答案'));
  }
  const data = load();
  const record = {
    id: input.id || uid('q'),
    source: 'custom',
    subject: input.subject || 'math',
    grade: Number(input.grade) || 1,
    type: input.type || 'choice',
    stem,
    options,
    correct_index: correctIndex,
    explanation: String(input.explanation || '').trim().slice(0, 200),
    difficulty: input.difficulty || 'normal',
    status: input.status || 'active',
    created_at: input.created_at || isoAt(0),
    updated_at: isoAt(0),
  };
  const index = data.questions.findIndex(item => item.id === record.id);
  if (index >= 0) {
    if (data.questions[index].source !== 'custom') return Promise.reject(new Error('内置题目不可编辑'));
    data.questions[index] = Object.assign({}, data.questions[index], record);
  } else {
    data.questions.unshift(record);
  }
  persist();
  return delay(Object.assign({}, record));
}

function removeQuestion(id) {
  const data = load();
  const hit = data.questions.find(item => item.id === id);
  if (!hit) return Promise.reject(new Error('题目不存在'));
  if (hit.source !== 'custom') return Promise.reject(new Error('内置题目不可删除'));
  data.questions = data.questions.filter(item => item.id !== id);
  persist();
  return delay({ id });
}

function toggleQuestion(id) {
  const data = load();
  const hit = data.questions.find(item => item.id === id);
  if (!hit) return Promise.reject(new Error('题目不存在'));
  hit.status = hit.status === 'active' ? 'disabled' : 'active';
  hit.updated_at = isoAt(0);
  persist();
  return delay(Object.assign({}, hit));
}

function decorateWrong(item) {
  const data = load();
  const question = data.questions.find(q => q.id === item.question_id) || null;
  const child = data.children.find(c => c.id === item.child_id) || null;
  return Object.assign({}, item, {
    stem: question ? question.stem : '题目已删除',
    subject: question ? question.subject : '',
    subject_name: question ? fmt.subjectName(question.subject) : '未分类',
    options: question ? question.options : [],
    correct_index: question ? question.correct_index : 0,
    explanation: question ? question.explanation : '',
    grade: question ? question.grade : 0,
    grade_name: question ? fmt.gradeName(question.grade) : '',
    child_name: child ? child.name : '未知',
    last_wrong_text: fmt.relativeTime(item.last_wrong_at),
    next_review_text: item.next_review_at ? fmt.relativeTime(item.next_review_at) : '不再自动回流',
    status_label: item.status === 'mastered' ? '已掌握' : item.status === 'archived' ? '已归档' : '待复习',
  });
}

function listWrongQuestions(params) {
  const options = params || {};
  let items = load().wrongQuestions.slice();
  if (options.child_id) items = items.filter(item => item.child_id === options.child_id);
  if (options.include_archived !== true) items = items.filter(item => item.status !== 'archived');
  if (options.subject) {
    items = items.filter(item => {
      const question = load().questions.find(q => q.id === item.question_id);
      return question && question.subject === options.subject;
    });
  }
  const priority = { pending: 0, mastered: 1, archived: 2 };
  items.sort((a, b) => {
    if (a.pinned !== b.pinned) return a.pinned ? -1 : 1;
    return (priority[a.status] || 0) - (priority[b.status] || 0);
  });
  return delay(items.map(decorateWrong));
}

function updateWrongQuestion(id, action) {
  const data = load();
  const item = data.wrongQuestions.find(entry => entry.id === id);
  if (!item) return Promise.reject(new Error('错题不存在'));
  if (action === 'pin') item.pinned = !item.pinned;
  else if (action === 'mastered') {
    item.status = 'mastered';
    item.next_review_at = '';
    item.pinned = false;
  } else if (action === 'archive') {
    item.status = 'archived';
    item.next_review_at = '';
    item.pinned = false;
  } else if (action === 'restore') {
    item.status = 'pending';
    item.next_review_at = isoAt(86400);
  } else return Promise.reject(new Error('不支持的操作'));
  persist();
  return delay(decorateWrong(item));
}

function todayReport(childId) {
  const data = load();
  const attempts = data.attempts.filter(item => !childId || item.child_id === childId);
  const correct = attempts.filter(item => item.is_correct).length;
  const devices = data.devices.filter(item => !childId || (item.state && item.state.child_id === childId));
  const watched = devices.reduce((sum, item) => sum + (item.today_usage ? item.today_usage.watched_seconds || 0 : 0), 0);
  const unlocks = devices.reduce((sum, item) => sum + (item.today_usage ? item.today_usage.unlock_count || 0 : 0), 0);
  return delay({
    answer_count: attempts.length,
    correct_count: correct,
    correct_rate: fmt.percent(correct, attempts.length),
    watched_seconds: watched,
    unlock_count: unlocks,
  });
}

function recentAttempts(childId, limit) {
  const data = load();
  const children = data.children;
  const questions = data.questions;
  return data.attempts
    .filter(item => !childId || item.child_id === childId)
    .sort((a, b) => Date.parse(b.answered_at) - Date.parse(a.answered_at))
    .slice(0, limit || 5)
    .map(item => {
      const child = children.find(entry => entry.id === item.child_id);
      const question = questions.find(entry => entry.id === item.question_id);
      return {
        id: item.id,
        child_name: child ? child.name : '孩子',
        stem: question ? question.stem : '一道题目',
        subject_name: question ? fmt.subjectName(question.subject) : '',
        is_correct: item.is_correct,
        time_text: fmt.relativeTime(item.answered_at),
      };
    });
}

function getPin() {
  const data = load();
  return delay({ enabled: !!data.pin, length: 6 });
}

function setPin(pin, oldPin) {
  const value = String(pin || '').trim();
  if (value && !/^\d{6}$/.test(value)) return Promise.reject(new Error('家长 PIN 应为 6 位数字'));
  const data = load();
  if (data.pin && data.pin !== String(oldPin || '').trim()) {
    return Promise.reject(new Error('原 PIN 不正确'));
  }
  if (!data.pin && value) {
    // 首次设置，直接写入
  }
  data.pin = value;
  persist();
  return delay({ enabled: !!value });
}

function verifyPin(pin) {
  const data = load();
  if (!data.pin) return Promise.resolve({ valid: true, skipped: true });
  return delay({ valid: data.pin === String(pin || '').trim(), skipped: false });
}

function deleteAccount() {
  const data = load();
  data.pin = '';
  data.devices = [];
  data.children = [];
  data.attempts = [];
  data.wrongQuestions = [];
  persist();
  return delay({ status: 'deleted' });
}

function getSubscription() {
  return delay(Object.assign({}, load().subscription));
}

function listPlans() {
  const data = load();
  return delay({ plans: data.subscription.plans, pay_enabled: false, channel: 'wechat_virtual' });
}

// 演示环境不模拟支付：给出明确原因，避免开发者误以为流程已通。
function createOrder() {
  return Promise.reject(new Error('本地预览未接入微信支付，请连接正式服务器后开通'));
}

function queryOrder() {
  return Promise.reject(new Error('本地预览未接入微信支付'));
}

function listOrders() {
  return delay([]);
}

function cancelSubscription() {
  return delay({ canceled: false, auto_renew: false, message: '当前为一次性购买，到期后不会自动扣费。' });
}

function resetDemo() {
  state = defaultState();
  persist();
  return delay({ ok: true });
}

module.exports = {
  init,
  login,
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
  resetDemo,
};
