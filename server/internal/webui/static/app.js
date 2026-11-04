'use strict';

const API_BASE = '/v1/admin';
const TOKEN_KEY = 'kidslock.admin.token';
const USER_KEY = 'kidslock.admin.user';
const LAYOUT_KEY = 'kidslock.admin.layout.v2';
const PAGE_SIZE = 20;

const SUBJECT_LABELS = { math: '数学', pinyin: '拼音', english: '英语', poetry: '古诗' };
const DIFFICULTY_LABELS = { easy: '简单', normal: '普通', hard: '较难' };
const ACTOR_LABELS = { admin: '运营', parent: '家长', device: '设备' };
const ACTION_LABELS = {
  'admin.login': '管理员登录',
  'admin.login.failed': '登录失败',
  'question.create': '新增题目',
  'question.update': '编辑题目',
  'question.deactivate': '停用题目',
  'device.pair': '绑定设备',
  'device.unbind': '解绑设备',
  'device.config.update': '更新设备配置',
  'device.command': '下发设备指令'
};

const VIEW_META = {
  dashboard: { kicker: 'OPERATIONS / OVERVIEW', title: '总览', sub: '家庭、设备与今日学习数据的整体视图' },
  users: { kicker: 'OPERATIONS / ACCOUNTS', title: '用户', sub: '家长账号、家庭归属与设备规模' },
  families: { kicker: 'OPERATIONS / FAMILIES', title: '家庭', sub: '家庭结构、孩子数量与设备绑定' },
  devices: { kicker: 'OPERATIONS / DEVICES', title: '设备', sub: '绑定状态、在线情况与最近活跃时间' },
  questions: { kicker: 'OPERATIONS / QUESTION BANK', title: '题库', sub: '维护内置与运营新增的题目内容' },
  audits: { kicker: 'OPERATIONS / AUDIT TRAIL', title: '审计日志', sub: '管理员、家长与设备的近期操作记录' }
};

const state = {
  token: localStorage.getItem(TOKEN_KEY) || '',
  user: localStorage.getItem(USER_KEY) || 'admin',
  view: 'dashboard',
  grid: null,
  clockTimer: null,
  skew: 0,
  questionId: null,
  questionCache: new Map(),
  pages: { users: 1, families: 1, devices: 1, questions: 1, audits: 1 }
};

const $ = (selector, root = document) => root.querySelector(selector);
const $$ = (selector, root = document) => Array.from(root.querySelectorAll(selector));

function esc(value) {
  return String(value == null ? '' : value).replace(/[&<>"']/g, (ch) => ({
    '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
  })[ch]);
}

function fmtNum(value) {
  const n = Number(value);
  return Number.isFinite(n) ? n.toLocaleString('zh-CN') : '—';
}

function fmtTime(iso) {
  if (!iso) return '—';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString('zh-CN', {
    timeZone: 'Asia/Shanghai', month: '2-digit', day: '2-digit',
    hour: '2-digit', minute: '2-digit', hour12: false
  }).replace(/\//g, '-');
}

function fmtClockOf(iso) {
  if (!iso) return '—';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '—';
  return d.toLocaleTimeString('zh-CN', { timeZone: 'Asia/Shanghai', hour: '2-digit', minute: '2-digit', hour12: false });
}

function shortId(value) {
  const s = String(value || '');
  return s.length > 12 ? s.slice(0, 8) + '…' : s || '—';
}

function badge(text, tone = 'muted', withDot = false) {
  return `<span class="badge badge--${tone}">${withDot ? '<span class="badge-dot"></span>' : ''}${esc(text)}</span>`;
}

async function api(path, options = {}) {
  const headers = Object.assign(
    options.body ? { 'Content-Type': 'application/json' } : {},
    state.token ? { Authorization: 'Bearer ' + state.token } : {},
    options.headers || {}
  );
  const res = await fetch(API_BASE + path, Object.assign({}, options, { headers }));
  let payload = null;
  const text = await res.text();
  if (text) {
    try { payload = JSON.parse(text); } catch (err) { payload = null; }
  }
  if (res.status === 401 && path !== '/login') {
    expireSession();
    throw new Error('登录已过期，请重新登录');
  }
  if (!res.ok || (payload && payload.code !== 0)) {
    throw new Error((payload && payload.message) || `请求失败（HTTP ${res.status}）`);
  }
  return payload ? payload.data : null;
}

function toast(message, type = 'info') {
  const stack = $('#toastStack');
  const el = document.createElement('div');
  el.className = 'toast' + (type === 'error' ? ' toast--error' : type === 'warn' ? ' toast--warn' : '');
  el.textContent = message;
  stack.appendChild(el);
  setTimeout(() => {
    el.style.opacity = '0';
    el.style.transform = 'translateY(6px)';
    el.style.transition = 'all .25s ease';
    setTimeout(() => el.remove(), 260);
  }, 3200);
}

/* ---------- session ---------- */

function openConsole() {
  $('#loginScreen').hidden = true;
  $('#consoleScreen').hidden = false;
  $('#whoUser').textContent = state.user || 'admin';
}

function showLogin() {
  $('#loginScreen').hidden = false;
  $('#consoleScreen').hidden = true;
  stopClock();
  setTimeout(() => $('#loginUser') && $('#loginUser').focus(), 40);
}

function expireSession() {
  state.token = '';
  localStorage.removeItem(TOKEN_KEY);
  localStorage.removeItem(USER_KEY);
  showLogin();
}

function startClock() {
  stopClock();
  updateClock();
  state.clockTimer = setInterval(updateClock, 1000);
}

function stopClock() {
  if (state.clockTimer) {
    clearInterval(state.clockTimer);
    state.clockTimer = null;
  }
}

function updateClock() {
  const d = new Date(Date.now() + state.skew);
  const clock = $('#serverClock');
  if (clock) {
    clock.textContent = d.toLocaleTimeString('zh-CN', { timeZone: 'Asia/Shanghai', hour12: false });
  }
  const sys = $('#sysTime');
  if (sys) {
    sys.textContent = d.toLocaleTimeString('zh-CN', {
      timeZone: 'Asia/Shanghai', hour: '2-digit', minute: '2-digit', hour12: false
    });
  }
}

/* ---------- grid ---------- */

function currentColumns() {
  const width = window.innerWidth;
  if (width <= 720) return 1;
  if (width <= 1180) return 6;
  return 12;
}

function escapeSelector(value) {
  if (window.CSS && typeof window.CSS.escape === 'function') return window.CSS.escape(value);
  return String(value).replace(/["\\]/g, '\\$&');
}

function readLayout() {
  try {
    const raw = localStorage.getItem(LAYOUT_KEY);
    if (!raw) return null;
    const parsed = JSON.parse(raw);
    return parsed && Array.isArray(parsed.items) ? parsed : null;
  } catch (err) {
    return null;
  }
}

function restoreLayoutAttrs() {
  const saved = readLayout();
  if (!saved || saved.column !== currentColumns()) return;
  saved.items.forEach((item) => {
    if (!item || !item.id) return;
    const el = document.querySelector(`.grid-stack-item[gs-id="${escapeSelector(item.id)}"]`);
    if (!el) return;
    ['x', 'y', 'w', 'h'].forEach((key) => {
      if (Number.isInteger(item[key])) el.setAttribute('gs-' + key, item[key]);
    });
  });
}

function persistLayout() {
  if (!state.grid) return;
  if (state.grid.getColumn() !== 12) return;
  const items = state.grid.save(false)
    .map((node) => ({ id: node.id || '', x: node.x, y: node.y, w: node.w, h: node.h }))
    .filter((node) => node.id);
  if (!items.length) return;
  try {
    localStorage.setItem(LAYOUT_KEY, JSON.stringify({ column: 12, items }));
  } catch (err) { /* 本地存储不可用时静默忽略 */ }
}

function ensureGrid() {
  if (state.grid || typeof window.GridStack === 'undefined') return;
  restoreLayoutAttrs();
  state.grid = GridStack.init({
    column: 12,
    cellHeight: 92,
    margin: 8,
    float: false,
    animate: true,
    handleClass: 'drag-handle',
    draggable: { handle: '.drag-handle', scroll: true },
    resizable: { handles: 'se' },
    columnOpts: {
      breakpointForWindow: true,
      breakpoints: [
        { w: 1180, c: 6, layout: 'moveScale' },
        { w: 720, c: 1, layout: 'list' }
      ]
    }
  }, '#dashboardGrid');
  state.grid.on('change', persistLayout);
}

/* ---------- dashboard ---------- */

async function loadDashboard() {
  try {
    const data = await api('/stats');
    state.skew = Date.parse(data.server_time) - Date.now();
    paintDashboard(data);
  } catch (err) {
    setSystemOffline();
    toast(err.message, 'error');
  }
}

function setSystemOffline() {
  const api = $('#sysApi');
  if (api) {
    api.textContent = '异常';
    api.className = 'warn-text';
  }
}

function paintDashboard(data) {
  const today = data.today || {};
  const devices = data.devices || {};
  $('#statUsers').textContent = fmtNum(data.users);
  $('#statFamilies').textContent = fmtNum(data.families);
  $('#statChildren').textContent = fmtNum(data.children);
  $('#statBound').textContent = fmtNum(devices.bound);
  $('#statDevicesTotal').textContent = fmtNum(devices.total);
  $('#statOnline').textContent = fmtNum(devices.online);
  $('#statWatch').textContent = fmtNum(Math.round((today.watched_seconds || 0) / 60));
  $('#statUnlock').textContent = fmtNum(today.unlock_count);
  $('#statAccuracy').textContent = today.attempts ? `${today.accuracy}%` : '—';
  $('#accuracyBar').style.width = Math.min(100, today.accuracy || 0) + '%';
  $('#statWrong').textContent = fmtNum(data.wrong_pending);
  $('#statPendingCmd').textContent = fmtNum(data.pending_commands);
  $('#statAttempts').textContent = fmtNum(today.attempts);
  $('#sysDate').textContent = data.date || '—';
  $('#sysOnline').textContent = fmtNum(devices.online);
  const api = $('#sysApi');
  api.textContent = '在线';
  api.className = 'ok-text';
  updateClock();
  renderAuditFeed(data.recent_audits || []);
}

function renderAuditFeed(items) {
  const feed = $('#auditFeed');
  if (!items.length) {
    feed.innerHTML = '<div class="feed-empty">暂无操作记录</div>';
    return;
  }
  feed.innerHTML = items.map((item) => {
    const actorTone = item.actor_type === 'admin' ? 'admin' : item.actor_type === 'parent' ? 'parent' : 'device';
    const action = ACTION_LABELS[item.action] || item.action;
    const actor = ACTOR_LABELS[item.actor_type] || item.actor_type;
    const target = item.target ? ' · ' + shortId(item.target) : '';
    return `<div class="feed-row">
      <span class="feed-dot feed-dot--${esc(actorTone)}"></span>
      <div class="feed-main">
        <div class="feed-action">${esc(action)}</div>
        <div class="feed-meta">${esc(actor)} · ${esc(shortId(item.actor_id))}${esc(target)}</div>
      </div>
      <span class="feed-time">${esc(fmtClockOf(item.created_at))}</span>
    </div>`;
  }).join('');
}

/* ---------- table helpers ---------- */

function setTableLoading(kind) {
  const stateEl = $(`#${kind}State`);
  const body = $(`#${kind}Body`);
  if (body) body.innerHTML = '';
  if (stateEl) {
    stateEl.hidden = false;
    stateEl.className = 'table-state';
    stateEl.innerHTML = '<span class="spinner"></span><span>正在加载…</span>';
  }
}

function setTableError(kind, message) {
  const stateEl = $(`#${kind}State`);
  if (!stateEl) return;
  stateEl.hidden = false;
  stateEl.className = 'table-state is-error';
  stateEl.textContent = message;
}

function tableDone(kind) {
  const stateEl = $(`#${kind}State`);
  if (stateEl) stateEl.hidden = true;
}

function renderPager(kind, data) {
  const el = $(`#${kind}Pager`);
  if (!el) return;
  const pageSize = data.page_size || PAGE_SIZE;
  const total = data.total || 0;
  const page = data.page || 1;
  const pages = Math.max(1, Math.ceil(total / pageSize));
  el.innerHTML = `<span class="pager-info">共 ${fmtNum(total)} 条 · 第 ${page} / ${pages} 页</span>
    <div class="pager-actions">
      <button class="btn btn-ghost btn-sm" data-page="${page - 1}" ${page <= 1 ? 'disabled' : ''}>上一页</button>
      <button class="btn btn-ghost btn-sm" data-page="${page + 1}" ${page >= pages ? 'disabled' : ''}>下一页</button>
    </div>`;
}

function emptyRow(colspan, text) {
  return `<tr><td colspan="${colspan}" class="empty-cell">${esc(text)}</td></tr>`;
}

function emptyPager(kind) {
  const el = $(`#${kind}Pager`);
  if (el) el.innerHTML = '<span class="pager-info">—</span>';
}

/* ---------- users ---------- */

async function loadUsers(page = 1) {
  state.pages.users = page;
  setTableLoading('users');
  try {
    const keyword = ($('#usersSearch').value || '').trim();
    const data = await api(`/users?page=${page}&page_size=${PAGE_SIZE}&q=${encodeURIComponent(keyword)}`);
    const rows = data.items || [];
    $('#usersBody').innerHTML = rows.length ? rows.map((u) => `<tr>
      <td><div class="cell-main"><strong>${esc(u.nickname || '未命名家长')}</strong><small>${esc(shortId(u.id))}</small></div></td>
      <td class="mono">${esc(u.wx_openid || '—')}</td>
      <td>${esc(u.family_name || '—')}</td>
      <td class="mono">${fmtNum(u.children_count)}</td>
      <td class="mono">${fmtNum(u.device_count)}</td>
      <td>${badge(u.status === 'active' ? '正常' : '停用', u.status === 'active' ? 'ok' : 'muted')}</td>
      <td class="mono">${esc(fmtTime(u.created_at))}</td>
    </tr>`).join('') : emptyRow(7, '暂无用户数据');
    tableDone('users');
    renderPager('users', data);
  } catch (err) {
    setTableError('users', err.message);
    emptyPager('users');
  }
}

/* ---------- families ---------- */

async function loadFamilies(page = 1) {
  state.pages.families = page;
  setTableLoading('families');
  try {
    const keyword = ($('#familiesSearch').value || '').trim();
    const data = await api(`/families?page=${page}&page_size=${PAGE_SIZE}&q=${encodeURIComponent(keyword)}`);
    const rows = data.items || [];
    $('#familiesBody').innerHTML = rows.length ? rows.map((f) => `<tr>
      <td><div class="cell-main"><strong>${esc(f.name)}</strong><small>${esc(shortId(f.id))}</small></div></td>
      <td>${esc(f.owner_nickname || '—')}</td>
      <td class="mono">${fmtNum(f.children_count)}</td>
      <td class="mono">${fmtNum(f.device_count)}</td>
      <td class="mono">${esc(shortId(f.owner_id))}</td>
      <td class="mono">${esc(fmtTime(f.created_at))}</td>
    </tr>`).join('') : emptyRow(6, '暂无家庭数据');
    tableDone('families');
    renderPager('families', data);
  } catch (err) {
    setTableError('families', err.message);
    emptyPager('families');
  }
}

/* ---------- devices ---------- */

async function loadDevices(page = 1) {
  state.pages.devices = page;
  setTableLoading('devices');
  try {
    const keyword = ($('#devicesSearch').value || '').trim();
    const data = await api(`/devices?page=${page}&page_size=${PAGE_SIZE}&q=${encodeURIComponent(keyword)}`);
    const rows = data.items || [];
    $('#devicesBody').innerHTML = rows.length ? rows.map((item) => {
      const d = item.device || {};
      const model = [d.brand, d.model].filter(Boolean).join(' ') || '—';
      return `<tr>
        <td><div class="cell-main"><strong>${esc(d.name || '未命名设备')}</strong><small>${esc(d.client_id)}</small></div></td>
        <td>${esc(model)}</td>
        <td>${esc(item.family_name || '—')}</td>
        <td>${item.online ? badge('在线', 'ok', true) : badge('离线', 'muted', true)}</td>
        <td>${badge(d.status === 'bound' ? '已绑定' : '未绑定', d.status === 'bound' ? 'info' : 'muted')}</td>
        <td class="mono">${esc(fmtTime(d.last_seen_at))}</td>
        <td class="mono">${esc(fmtTime(d.created_at))}</td>
      </tr>`;
    }).join('') : emptyRow(7, '暂无设备数据');
    tableDone('devices');
    renderPager('devices', data);
  } catch (err) {
    setTableError('devices', err.message);
    emptyPager('devices');
  }
}

/* ---------- questions ---------- */

async function loadQuestions(page = 1) {
  state.pages.questions = page;
  setTableLoading('questions');
  try {
    const params = new URLSearchParams();
    params.set('page', String(page));
    params.set('page_size', String(PAGE_SIZE));
    const keyword = ($('#questionsSearch').value || '').trim();
    if (keyword) params.set('q', keyword);
    const subject = $('#questionsSubject').value;
    if (subject) params.set('subject', subject);
    const grade = $('#questionsGrade').value;
    if (grade) params.set('grade', grade);
    const status = $('#questionsStatus').value;
    if (status) params.set('status', status);

    const data = await api('/questions?' + params.toString());
    const rows = data.items || [];
    state.questionCache = new Map(rows.map((q) => [q.id, q]));
    $('#questionsBody').innerHTML = rows.length ? rows.map((q) => `<tr>
      <td><div class="cell-main"><strong class="stem-cell" title="${esc(q.stem)}">${esc(q.stem)}</strong><small>${esc(shortId(q.id))}</small></div></td>
      <td>${esc(SUBJECT_LABELS[q.subject] || q.subject)} · ${esc(q.grade)} 年级</td>
      <td>${badge(DIFFICULTY_LABELS[q.difficulty] || '未设置', 'muted')}</td>
      <td>${badge(q.status === 'active' ? '启用' : '停用', q.status === 'active' ? 'ok' : 'muted')}</td>
      <td><span class="badge badge--muted">${esc(q.source === 'builtin' ? '内置' : q.source || 'admin')}</span></td>
      <td class="col-actions"><div class="row-actions">
        <button class="btn btn-ghost btn-sm" data-edit-question="${esc(q.id)}">编辑</button>
        <button class="btn btn-danger btn-sm" data-delete-question="${esc(q.id)}" ${q.status === 'inactive' ? 'disabled' : ''}>停用</button>
      </div></td>
    </tr>`).join('') : emptyRow(6, '暂无题目数据');
    tableDone('questions');
    renderPager('questions', data);
  } catch (err) {
    setTableError('questions', err.message);
    emptyPager('questions');
  }
}

/* ---------- audits ---------- */

async function loadAudits(page = 1) {
  state.pages.audits = page;
  setTableLoading('audits');
  try {
    const keyword = ($('#auditsSearch').value || '').trim();
    const data = await api(`/audits?page=${page}&page_size=${PAGE_SIZE}&q=${encodeURIComponent(keyword)}`);
    const rows = data.items || [];
    $('#auditsBody').innerHTML = rows.length ? rows.map((a) => {
      const detailRaw = a.payload && a.payload !== 'null' ? String(a.payload) : '';
      const detail = detailRaw.length > 56 ? detailRaw.slice(0, 56) + '…' : detailRaw || '—';
      return `<tr>
        <td class="mono">${esc(fmtTime(a.created_at))}</td>
        <td>${badge(ACTOR_LABELS[a.actor_type] || a.actor_type, a.actor_type === 'admin' ? 'ok' : a.actor_type === 'parent' ? 'info' : 'muted', true)} ${esc(shortId(a.actor_id))}</td>
        <td>${esc(ACTION_LABELS[a.action] || a.action)}</td>
        <td class="mono">${esc(shortId(a.target))}</td>
        <td class="mono">${esc(a.ip || '—')}</td>
        <td class="mono" title="${esc(detailRaw)}">${esc(detail)}</td>
      </tr>`;
    }).join('') : emptyRow(6, '暂无审计记录');
    tableDone('audits');
    renderPager('audits', data);
  } catch (err) {
    setTableError('audits', err.message);
    emptyPager('audits');
  }
}

const loaders = {
  users: loadUsers,
  families: loadFamilies,
  devices: loadDevices,
  questions: loadQuestions,
  audits: loadAudits
};

/* ---------- navigation ---------- */

async function switchView(view) {
  const meta = VIEW_META[view];
  if (!meta) return;
  state.view = view;
  $$('.nav-item').forEach((btn) => btn.classList.toggle('is-active', btn.dataset.view === view));
  $$('.view').forEach((section) => { section.hidden = section.id !== 'view-' + view; });
  $('#pageKicker').textContent = meta.kicker;
  $('#pageTitle').textContent = meta.title;
  $('#pageSub').textContent = meta.sub;

  if (view === 'dashboard') {
    ensureGrid();
    if (state.grid && typeof state.grid.onResize === 'function') state.grid.onResize();
    await loadDashboard();
  } else if (loaders[view]) {
    loaders[view](1);
  }
}

/* ---------- question modal ---------- */

function readOptionRows() {
  return $$('#qOptions .option-row').map((row) => ({
    value: row.querySelector('.opt-input').value,
    checked: row.querySelector('input[type="radio"]').checked
  }));
}

function renderOptionRows(values, correctIndex) {
  const list = $('#qOptions');
  const options = values && values.length ? values : ['', ''];
  list.innerHTML = options.map((value, index) => `<div class="option-row">
    <span class="option-index">${String.fromCharCode(65 + index)}</span>
    <input type="text" class="opt-input" value="${esc(value)}" placeholder="选项 ${index + 1}" maxlength="80">
    <label class="option-radio"><input type="radio" name="qCorrect" value="${index}" ${index === correctIndex ? 'checked' : ''}>正确</label>
    <button type="button" class="option-remove" data-remove-option="${index}" ${options.length <= 2 ? 'disabled' : ''} aria-label="删除选项">×</button>
  </div>`).join('');
}

function openQuestionModal(question) {
  state.questionId = question ? question.id : null;
  $('#questionModalTitle').textContent = question ? '编辑题目' : '新建题目';
  $('#qSubject').value = (question && question.subject) || 'math';
  $('#qGrade').value = String((question && question.grade) || 1);
  $('#qDifficulty').value = (question && question.difficulty) || 'normal';
  $('#qStatus').value = (question && question.status) || 'active';
  $('#qStem').value = (question && question.stem) || '';
  $('#qExplanation').value = (question && question.explanation) || '';
  renderOptionRows((question && question.options) || ['', '', '', ''], (question && question.correct_index) || 0);
  $('#questionModal').hidden = false;
  setTimeout(() => $('#qStem').focus(), 60);
}

function closeQuestionModal() {
  $('#questionModal').hidden = true;
  state.questionId = null;
}

/* ---------- confirm dialog ---------- */

let confirmResolve = null;

function confirmDialog(options) {
  const opts = Object.assign({ title: '确认操作', message: '', confirmText: '确认', danger: false }, options);
  return new Promise((resolve) => {
    confirmResolve = resolve;
    $('#confirmTitle').textContent = opts.title;
    $('#confirmMessage').textContent = opts.message;
    const ok = $('#confirmOk');
    ok.textContent = opts.confirmText;
    ok.className = opts.danger ? 'btn btn-danger' : 'btn btn-primary';
    $('#confirmModal').hidden = false;
  });
}

function settleConfirm(value) {
  $('#confirmModal').hidden = true;
  if (confirmResolve) {
    const resolve = confirmResolve;
    confirmResolve = null;
    resolve(value);
  }
}

/* ---------- events ---------- */

function wireEvents() {
  $('#loginForm').addEventListener('submit', async (event) => {
    event.preventDefault();
    const btn = $('#loginBtn');
    const original = btn.textContent;
    btn.disabled = true;
    btn.textContent = '正在验证…';
    try {
      const data = await api('/login', {
        method: 'POST',
        body: JSON.stringify({
          username: $('#loginUser').value.trim(),
          password: $('#loginPass').value
        })
      });
      state.token = data.access_token;
      state.user = (data.admin && data.admin.username) || 'admin';
      localStorage.setItem(TOKEN_KEY, state.token);
      localStorage.setItem(USER_KEY, state.user);
      $('#loginPass').value = '';
      openConsole();
      ensureGrid();
      await switchView('dashboard');
      startClock();
      toast('登录成功，已进入控制台');
    } catch (err) {
      toast(err.message, 'error');
    } finally {
      btn.disabled = false;
      btn.textContent = original;
    }
  });

  $('#logoutBtn').addEventListener('click', () => {
    expireSession();
    toast('已退出登录');
  });

  $('#nav').addEventListener('click', (event) => {
    const btn = event.target.closest('[data-view]');
    if (btn) switchView(btn.dataset.view);
  });

  $('#refreshBtn').addEventListener('click', () => {
    if (state.view === 'dashboard') {
      loadDashboard();
    } else if (loaders[state.view]) {
      loaders[state.view](state.pages[state.view] || 1);
    }
  });

  $$('[data-reload]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const kind = btn.dataset.reload;
      if (loaders[kind]) loaders[kind](1);
    });
  });

  ['users', 'families', 'devices', 'audits'].forEach((kind) => {
    const input = $(`#${kind}Search`);
    if (input) {
      input.addEventListener('keydown', (event) => {
        if (event.key === 'Enter') {
          event.preventDefault();
          loaders[kind](1);
        }
      });
    }
  });

  $('#questionsSearch').addEventListener('keydown', (event) => {
    if (event.key === 'Enter') {
      event.preventDefault();
      loadQuestions(1);
    }
  });

  ['questionsSubject', 'questionsGrade', 'questionsStatus'].forEach((id) => {
    $(`#${id}`).addEventListener('change', () => loadQuestions(1));
  });

  ['users', 'families', 'devices', 'questions', 'audits'].forEach((kind) => {
    const pager = $(`#${kind}Pager`);
    if (!pager) return;
    pager.addEventListener('click', (event) => {
      const btn = event.target.closest('[data-page]');
      if (!btn || btn.disabled) return;
      loaders[kind](Number(btn.dataset.page));
    });
  });

  $('#createQuestionBtn').addEventListener('click', () => openQuestionModal(null));

  $('#questionsBody').addEventListener('click', async (event) => {
    const editBtn = event.target.closest('[data-edit-question]');
    if (editBtn) {
      const question = state.questionCache.get(editBtn.dataset.editQuestion);
      if (question) openQuestionModal(question);
      return;
    }
    const deleteBtn = event.target.closest('[data-delete-question]');
    if (!deleteBtn || deleteBtn.disabled) return;
    const question = state.questionCache.get(deleteBtn.dataset.deleteQuestion);
    const ok = await confirmDialog({
      title: '停用题目',
      message: '停用后设备将不再抽到这道题，历史作答记录会保留。确定继续吗？',
      confirmText: '停用题目',
      danger: true
    });
    if (!ok) return;
    try {
      await api('/questions/' + encodeURIComponent(deleteBtn.dataset.deleteQuestion), { method: 'DELETE' });
      toast('题目已停用');
      loadQuestions(state.pages.questions || 1);
    } catch (err) {
      toast(err.message, 'error');
    }
  });

  $('#addOptionBtn').addEventListener('click', () => {
    const rows = readOptionRows();
    if (rows.length >= 6) {
      toast('最多支持 6 个选项', 'warn');
      return;
    }
    const correct = rows.findIndex((row) => row.checked);
    rows.push({ value: '', checked: false });
    renderOptionRows(rows.map((row) => row.value), correct);
  });

  $('#qOptions').addEventListener('click', (event) => {
    const btn = event.target.closest('[data-remove-option]');
    if (!btn || btn.disabled) return;
    const rows = readOptionRows();
    if (rows.length <= 2) {
      toast('至少保留 2 个选项', 'warn');
      return;
    }
    const removeIndex = Number(btn.dataset.removeOption);
    const correct = rows.findIndex((row) => row.checked);
    rows.splice(removeIndex, 1);
    let nextCorrect = 0;
    if (correct >= 0 && correct !== removeIndex) nextCorrect = correct > removeIndex ? correct - 1 : correct;
    renderOptionRows(rows.map((row) => row.value), nextCorrect);
  });

  $('#questionForm').addEventListener('submit', async (event) => {
    event.preventDefault();
    const rows = readOptionRows();
    const options = rows.map((row) => row.value.trim());
    if (options.some((value) => !value)) {
      toast('请填写所有选项', 'warn');
      return;
    }
    const correct = rows.findIndex((row) => row.checked);
    if (correct < 0) {
      toast('请勾选正确答案', 'warn');
      return;
    }
    const payload = {
      subject: $('#qSubject').value,
      grade: Number($('#qGrade').value),
      type: 'choice',
      stem: $('#qStem').value.trim(),
      options: options,
      correct_index: correct,
      explanation: $('#qExplanation').value.trim(),
      difficulty: $('#qDifficulty').value,
      status: $('#qStatus').value
    };
    if (!payload.stem) {
      toast('请填写题干', 'warn');
      return;
    }
    const btn = $('#questionSaveBtn');
    const original = btn.textContent;
    btn.disabled = true;
    btn.textContent = '保存中…';
    try {
      if (state.questionId) {
        await api('/questions/' + encodeURIComponent(state.questionId), { method: 'PUT', body: JSON.stringify(payload) });
        toast('题目已更新');
      } else {
        await api('/questions', { method: 'POST', body: JSON.stringify(payload) });
        toast('题目已创建');
      }
      closeQuestionModal();
      loadQuestions(state.pages.questions || 1);
    } catch (err) {
      toast(err.message, 'error');
    } finally {
      btn.disabled = false;
      btn.textContent = original;
    }
  });

  $$('[data-close]').forEach((el) => {
    el.addEventListener('click', () => {
      const id = el.dataset.close;
      if (id === 'confirmModal') {
        settleConfirm(false);
        return;
      }
      const modal = $('#' + id);
      if (modal) modal.hidden = true;
      if (id === 'questionModal') state.questionId = null;
    });
  });

  $('#confirmOk').addEventListener('click', () => settleConfirm(true));
  $('#confirmCancel').addEventListener('click', () => settleConfirm(false));

  document.addEventListener('keydown', (event) => {
    if (event.key !== 'Escape') return;
    if (!$('#confirmModal').hidden) settleConfirm(false);
    if (!$('#questionModal').hidden) closeQuestionModal();
  });

  $('#resetLayoutBtn').addEventListener('click', async () => {
    const ok = await confirmDialog({
      title: '重置总览布局',
      message: '将清除本机保存的卡片位置并恢复默认布局。题目与业务数据不受影响。',
      confirmText: '恢复默认'
    });
    if (!ok) return;
    localStorage.removeItem(LAYOUT_KEY);
    location.reload();
  });

  $$('[data-jump]').forEach((btn) => {
    btn.addEventListener('click', () => switchView(btn.dataset.jump));
  });

  window.addEventListener('resize', () => {
    if (state.grid && typeof state.grid.onResize === 'function') state.grid.onResize();
  });
}

async function boot() {
  wireEvents();
  if (!state.token) {
    showLogin();
    return;
  }
  state.user = localStorage.getItem(USER_KEY) || 'admin';
  openConsole();
  ensureGrid();
  await switchView('dashboard');
  startClock();
}

document.addEventListener('DOMContentLoaded', boot);
