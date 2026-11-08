'use strict';

const API_BASE = '/v1/admin';
const TOKEN_KEY = 'kidslock.admin.token';
const USER_KEY = 'kidslock.admin.user';
const LAYOUT_KEY = 'kidslock.admin.layout.v3';
const PAGE_SIZE = 20;

const SUBJECT_LABELS = {
  math: '数学', pinyin: '拼音', english: '英语', poetry: '古诗',
  chinese: '语文', physics: '物理', ethics: '道德与法治',
  history: '历史', geography: '地理', biology: '生物',
};
const GRADE_LABELS = {
  0: '幼儿', 1: '一年级', 2: '二年级', 3: '三年级', 4: '四年级',
  5: '五年级', 6: '六年级', 7: '初一', 8: '初二（八上）', 9: '初三',
};
const DIFFICULTY_LABELS = { easy: '简单', normal: '普通', hard: '较难' };
const ACTOR_LABELS = { admin: '运营', parent: '家长', device: '设备' };
const ORDER_STATUS = {
  pending: { label: '待支付', tone: 'warn' },
  delivered: { label: '已生效', tone: 'ok' },
  closed: { label: '已关闭', tone: 'muted' },
  failed: { label: '支付失败', tone: 'danger' },
  refunded: { label: '已退款', tone: 'info' }
};
const PLAN_LABELS = { monthly: '包月 30 天', yearly: '包年 365 天', free: '免费版' };
const ACTION_LABELS = {
  'admin.login': '管理员登录',
  'admin.login.failed': '登录失败',
  'question.create': '新增题目',
  'question.update': '编辑题目',
  'question.deactivate': '停用题目',
  'device.pair': '绑定设备',
  'device.unbind': '解绑设备',
  'device.config.update': '更新设备配置',
  'device.command': '下发设备指令',
  'device.profile.update': '修改设备名称/备注',
  'app_release.create': '发布客户端版本',
  'app_release.update': '更新客户端版本'
};

const VIEW_META = {
  dashboard: { kicker: 'OPERATIONS / OVERVIEW', title: '总览', sub: '家庭、设备与今日学习数据的整体视图' },
  users: { kicker: 'OPERATIONS / ACCOUNTS', title: '用户', sub: '家长账号、家庭归属与设备规模' },
  families: { kicker: 'OPERATIONS / FAMILIES', title: '家庭', sub: '家庭结构、孩子数量与设备绑定' },
  devices: { kicker: 'OPERATIONS / DEVICES', title: '设备', sub: '绑定状态、在线情况、TV 版本与管控能力体检' },
  releases: { kicker: 'OPERATIONS / APP RELEASES', title: '版本发布', sub: 'TV 客户端版本、强制更新与安装包校验值' },
  questions: { kicker: 'OPERATIONS / QUESTION BANK', title: '题库', sub: '维护内置与运营新增的题目内容' },
  groups: { kicker: 'OPERATIONS / QUESTION GROUPS', title: '题组', sub: '把题目按章节组建成可整体下发的学习单元' },
  ai: { kicker: 'OPERATIONS / AI AUTHORING', title: 'AI 出题', sub: 'DeepSeek 生成并审题，人工确认后才进入题库' },
  study: { kicker: 'OPERATIONS / STUDY PLAN', title: '学习计划', sub: '每日组数、答对比例、累计加练池与间隔重复复习' },
  orders: { kicker: 'OPERATIONS / ORDERS', title: '订单', sub: '支付流水、发货补单与退款处置' },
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
  orderNo: null,
  orderDetail: null,
  pages: { users: 1, families: 1, devices: 1, releases: 1, questions: 1, groups: 1, ai: 1, study: 1, orders: 1, audits: 1 }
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

// 金额一律以「分」在接口里传输，展示时才转成元，避免浮点误差。
function fmtMoney(cents) {
  const n = Number(cents);
  if (!Number.isFinite(n)) return '0.00';
  return (n / 100).toFixed(2);
}

function fmtDateFull(iso) {
  if (!iso) return '—';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return d.toLocaleString('zh-CN', {
    timeZone: 'Asia/Shanghai', year: 'numeric', month: '2-digit', day: '2-digit',
    hour: '2-digit', minute: '2-digit', hour12: false
  }).replace(/\//g, '-');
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
      const profile = item.profile || {};
      const model = [d.brand, d.model].filter(Boolean).join(' ') || '—';
      const version = d.app_version || '未上报';
      const system = d.android_version ? 'Android ' + d.android_version + (d.sdk_int ? ' / SDK ' + d.sdk_int : '') : '未上报';
      const perms = (profile.health && profile.health.permissions) || null;
      let health = badge('未上报', 'muted');
      if (perms) {
        const keys = Object.keys(perms);
        const missing = keys.filter((key) => perms[key] !== true && key !== 'autostart' && key !== 'device_admin');
        health = missing.length ? badge(missing.length + ' 项待处理', 'warn') : badge('正常', 'ok');
        if (profile.health_stale) health += ' ' + badge('状态过期', 'muted');
      }
      return `<tr>
        <td><div class="cell-main"><strong>${esc(d.name || '未命名设备')}</strong><small>${esc(d.client_id)}${profile.note ? ' · ' + esc(profile.note) : ''}</small></div></td>
        <td>${esc(model)}</td>
        <td>${esc(item.family_name || '—')}</td>
        <td>${item.online ? badge('在线', 'ok', true) : badge('离线', 'muted', true)}</td>
        <td><div class="cell-main"><strong>${esc(version)}</strong><small>${esc(system)}</small></div></td>
        <td>${health}</td>
        <td>${badge(d.status === 'bound' ? '已绑定' : '未绑定', d.status === 'bound' ? 'info' : 'muted')}</td>
        <td class="mono">${esc(fmtTime(d.last_seen_at))}</td>
        <td class="mono">${esc(fmtTime(d.created_at))}</td>
      </tr>`;
    }).join('') : emptyRow(9, '暂无设备数据');
    tableDone('devices');
    renderPager('devices', data);
  } catch (err) {
    setTableError('devices', err.message);
    emptyPager('devices');
  }
}

/* ---------- app releases（设备管理 / 版本发布） ---------- */

const releaseState = { cache: new Map(), editing: null };

function releaseBody(r) {
  return {
    platform: r.platform || 'tv',
    version: r.version || '',
    version_code: Number(r.version_code) || 0,
    notes: r.notes || '',
    force_update: !!r.force_update,
    download_url: r.download_url || '',
    sha256: r.sha256 || '',
    min_sdk: Number(r.min_sdk) || 0,
    status: r.status || 'published'
  };
}

async function loadReleases() {
  setTableLoading('releases');
  try {
    const platform = ($('#releasesPlatform').value || '').trim();
    const data = await api(`/app-releases?platform=${encodeURIComponent(platform)}&limit=50`);
    const rows = data.items || [];
    releaseState.cache = new Map(rows.map((r) => [r.id, r]));
    $('#releasesBody').innerHTML = rows.length ? rows.map((r) => `<tr>
      <td>${esc(r.platform === 'tv' ? 'TV' : '手机 / 平板')}</td>
      <td><div class="cell-main"><strong>${esc(r.version)}</strong><small>${esc(r.sha256 ? 'SHA-256 已登记' : '无校验值')}</small></div></td>
      <td class="mono">${esc(r.version_code)}</td>
      <td>${badge(r.status === 'published' ? '已发布' : r.status === 'draft' ? '草稿' : '已下线', r.status === 'published' ? 'ok' : r.status === 'draft' ? 'warn' : 'muted')}</td>
      <td>${r.force_update ? badge('强制', 'danger') : badge('否', 'muted')}</td>
      <td class="mono">${esc(r.min_sdk || 0)}</td>
      <td><span class="cell-main"><small>${esc((r.notes || '—').replace(/\n/g, ' / ').slice(0, 60))}</small></span></td>
      <td class="mono">${esc(fmtTime(r.published_at || r.created_at))}</td>
      <td>
        <button type="button" class="btn btn-ghost btn-sm" data-release-edit="${esc(r.id)}">编辑</button>
        <button type="button" class="btn btn-ghost btn-sm" data-release-toggle="${esc(r.id)}">${r.status === 'published' ? '下线' : '发布'}</button>
      </td>
    </tr>`).join('') : emptyRow(9, '尚未发布任何版本');
    tableDone('releases');
    emptyPager('releases');
  } catch (err) {
    setTableError('releases', err.message);
    emptyPager('releases');
  }
}

function openReleaseModal(release) {
  releaseState.editing = release ? release.id : null;
  $('#releaseModalTitle').textContent = release ? '编辑版本' : '发布新版本';
  $('#rPlatform').value = release ? release.platform || 'tv' : 'tv';
  $('#rVersion').value = release ? release.version || '' : '';
  $('#rVersionCode').value = release ? String(release.version_code || 0) : '1';
  $('#rStatus').value = release ? release.status || 'published' : 'published';
  $('#rForce').value = release && release.force_update ? '1' : '0';
  $('#rMinSDK').value = release ? String(release.min_sdk || 0) : '0';
  $('#rUrl').value = release ? release.download_url || '' : '';
  $('#rSha').value = release ? release.sha256 || '' : '';
  $('#rNotes').value = release ? release.notes || '' : '';
  $('#releaseModal').hidden = false;
}

async function saveRelease(event) {
  event.preventDefault();
  const body = releaseBody({
    platform: $('#rPlatform').value,
    version: $('#rVersion').value.trim(),
    version_code: Number($('#rVersionCode').value),
    notes: $('#rNotes').value.trim(),
    force_update: $('#rForce').value === '1',
    download_url: $('#rUrl').value.trim(),
    sha256: $('#rSha').value.trim(),
    min_sdk: Number($('#rMinSDK').value),
    status: $('#rStatus').value
  });
  if (!body.version) { toast('请填写版本号', 'error'); return; }
  try {
    const id = releaseState.editing;
    await api(id ? `/app-releases/${encodeURIComponent(id)}` : '/app-releases', {
      method: id ? 'PUT' : 'POST', body: JSON.stringify(body)
    });
    $('#releaseModal').hidden = true;
    releaseState.editing = null;
    toast(id ? '版本已更新' : '版本已发布');
    await loadReleases();
  } catch (err) { toast(err.message, 'error'); }
}

async function toggleRelease(id) {
  const r = releaseState.cache.get(id);
  if (!r) return;
  const next = Object.assign({}, releaseBody(r), { status: r.status === 'published' ? 'retired' : 'published' });
  try {
    await api(`/app-releases/${encodeURIComponent(id)}`, { method: 'PUT', body: JSON.stringify(next) });
    toast(next.status === 'published' ? '版本已发布' : '版本已下线');
    await loadReleases();
  } catch (err) { toast(err.message, 'error'); }
}

function wireReleases() {
  $('#createReleaseBtn').addEventListener('click', () => openReleaseModal(null));
  $('#releaseForm').addEventListener('submit', saveRelease);
  $('#releasesPlatform').addEventListener('change', () => loadReleases());
  $('#releasesBody').addEventListener('click', (event) => {
    const btn = event.target.closest('button');
    if (!btn) return;
    if (btn.dataset.releaseEdit) openReleaseModal(releaseState.cache.get(btn.dataset.releaseEdit));
    else if (btn.dataset.releaseToggle) toggleRelease(btn.dataset.releaseToggle);
  });
}

document.addEventListener('DOMContentLoaded', wireReleases);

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
      <td>${esc(SUBJECT_LABELS[q.subject] || q.subject)} · ${esc(GRADE_LABELS[q.grade] || (q.grade + ' 年级'))}</td>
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

/* ---------- orders ---------- */

function renderOrderStats(overview, payReady) {
  const el = $('#orderStats');
  if (!el) return;
  const note = $('#ordersPayNote');
  if (note) note.textContent = payReady ? '支付通道已开通' : '支付通道未配置，仅可查询历史订单';
  if (!overview) {
    el.innerHTML = '';
    return;
  }
  const cards = [
    { label: '今日下单', value: fmtNum(overview.today_created), hint: `其中待支付 ${fmtNum(overview.pending)} 笔` },
    { label: '今日实收', value: '¥' + fmtMoney(overview.today_gross_cents), hint: `发货 ${fmtNum(overview.today_delivered)} 笔` },
    { label: '今日退款', value: '¥' + fmtMoney(overview.today_refunded_cents), hint: `累计退款 ${fmtNum(overview.refunded_total)} 笔` },
    {
      label: '需人工处理',
      value: fmtNum(overview.pending_stale),
      hint: '待支付超过 5 分钟',
      warn: overview.pending_stale > 0
    }
  ];
  el.innerHTML = cards.map((c) => `<div class="order-stat${c.warn ? ' is-warn' : ''}">
    <span>${esc(c.label)}</span>
    <strong>${esc(c.value)}</strong>
    <small>${esc(c.hint)}</small>
  </div>`).join('');
}

async function loadOrders(page = 1) {
  state.pages.orders = page;
  setTableLoading('orders');
  try {
    const params = new URLSearchParams();
    params.set('page', String(page));
    params.set('page_size', String(PAGE_SIZE));
    const keyword = ($('#ordersSearch').value || '').trim();
    if (keyword) params.set('q', keyword);
    const status = $('#ordersStatus').value;
    if (status) params.set('status', status);
    const plan = $('#ordersPlan').value;
    if (plan) params.set('plan', plan);
    const from = $('#ordersFrom').value;
    if (from) params.set('from', from);
    const to = $('#ordersTo').value;
    if (to) params.set('to', to);

    const data = await api('/orders?' + params.toString());
    renderOrderStats(data.overview, data.pay_ready);
    const rows = data.items || [];
    $('#ordersBody').innerHTML = rows.length ? rows.map((o) => {
      const meta = ORDER_STATUS[o.status] || { label: o.status, tone: 'muted' };
      return `<tr>
        <td><div class="cell-main"><strong class="mono-strong">${esc(o.out_trade_no)}</strong><small>${esc(o.wx_order_id || shortId(o.id))}</small></div></td>
        <td><div class="cell-main"><strong>${esc(o.family_name || '未命名家庭')}</strong><small>${esc(o.parent_name || shortId(o.user_id))}</small></div></td>
        <td>${esc(PLAN_LABELS[o.plan] || o.plan)}</td>
        <td class="mono">¥${esc(fmtMoney(o.amount_cents))}</td>
        <td>${badge(meta.label, meta.tone, o.status === 'pending')}</td>
        <td class="mono">${esc(fmtTime(o.created_at))}</td>
        <td class="mono">${esc(fmtTime(o.period_end))}</td>
        <td class="col-actions"><button class="btn btn-ghost btn-sm" data-order-detail="${esc(o.out_trade_no)}">详情</button></td>
      </tr>`;
    }).join('') : emptyRow(8, '没有符合条件的订单');
    tableDone('orders');
    renderPager('orders', data);
  } catch (err) {
    setTableError('orders', err.message);
    emptyPager('orders');
  }
}

function detailItem(label, value, mono) {
  return `<div class="detail-item">
    <span>${esc(label)}</span>
    <strong class="${mono ? 'mono' : ''}">${value === '' || value == null ? '—' : value}</strong>
  </div>`;
}

function renderOrderDetail(data) {
  const o = data.order;
  const sub = data.subscription || {};
  const meta = ORDER_STATUS[o.status] || { label: o.status, tone: 'muted' };
  const siblings = (data.family_orders || []).filter((x) => x.out_trade_no !== o.out_trade_no).slice(0, 5);

  const timeline = [
    ['创建订单', o.created_at],
    ['支付成功', o.paid_at],
    ['发货（权益生效）', o.delivered_at],
    ['退款完成', o.refunded_at]
  ].filter(([, t]) => t);

  const rows = siblings.length ? siblings.map((s) => `<tr>
      <td class="mono">${esc(fmtTime(s.created_at))}</td>
      <td class="mono">${esc(s.out_trade_no)}</td>
      <td>${esc(PLAN_LABELS[s.plan] || s.plan)}</td>
      <td class="mono">¥${esc(fmtMoney(s.amount_cents))}</td>
      <td>${badge((ORDER_STATUS[s.status] || {}).label || s.status, (ORDER_STATUS[s.status] || {}).tone || 'muted')}</td>
    </tr>`).join('') : emptyRow(5, '该家庭暂无其他订单');

  $('#orderDetail').innerHTML = `
    <div class="order-hero">
      <div>
        <span class="order-hero-label">实付金额</span>
        <strong>¥${esc(fmtMoney(o.amount_cents))}</strong>
        <small>${esc(PLAN_LABELS[o.plan] || o.plan)} · 数量 ${esc(o.quantity)} · ${esc(o.currency)}</small>
      </div>
      <div class="order-hero-side">
        ${badge(meta.label, meta.tone, true)}
        ${o.env === 1 ? badge('沙箱环境', 'warn') : badge('现网环境', 'muted')}
      </div>
    </div>

    <div class="detail-section">
      <h3>订单信息</h3>
      <div class="detail-grid">
        ${detailItem('订单号', esc(o.out_trade_no), true)}
        ${detailItem('微信单号', esc(o.wx_order_id || ''), true)}
        ${detailItem('商户交易号', esc(o.transaction_id || ''), true)}
        ${detailItem('商品 ID', esc(o.product_id), true)}
        ${detailItem('家庭', esc(o.family_name || '') + ' · ' + esc(shortId(o.family_id)))}
        ${detailItem('家长', esc(o.parent_name || '') + ' · ' + esc(shortId(o.user_id)))}
        ${detailItem('OpenID', esc(o.openid || ''), true)}
        ${detailItem('渠道', esc(o.channel), true)}
      </div>
    </div>

    <div class="detail-section">
      <h3>时间线</h3>
      <div class="order-timeline">
        ${timeline.map(([label, t]) => `<div class="timeline-row"><span class="timeline-dot"></span><span>${esc(label)}</span><strong class="mono">${esc(fmtDateFull(t))}</strong></div>`).join('')}
        <div class="timeline-row"><span class="timeline-dot is-future"></span><span>权益到期</span><strong class="mono">${esc(fmtDateFull(o.period_end))}</strong></div>
      </div>
      ${o.fail_reason ? `<p class="detail-warn">异常记录：${esc(o.fail_reason)}</p>` : ''}
    </div>

    <div class="detail-section">
      <h3>家庭当前权益</h3>
      <div class="detail-grid">
        ${detailItem('套餐', esc(PLAN_LABELS[sub.plan] || sub.plan || '—'))}
        ${detailItem('状态', sub.active ? badge('生效中', 'ok') : badge('未生效', 'muted'))}
        ${detailItem('开通时间', esc(fmtDateFull(sub.started_at)))}
        ${detailItem('到期时间', esc(fmtDateFull(sub.expires_at)))}
        ${detailItem('剩余天数', sub.active ? fmtNum(sub.days_left) + ' 天' : '—')}
        ${detailItem('开通来源', esc(sub.source || '—'), true)}
      </div>
    </div>

    <div class="detail-section">
      <h3>同家庭近期订单</h3>
      <div class="panel table-panel">
        <table class="data-table data-table--compact">
          <thead><tr><th>时间</th><th>订单号</th><th>套餐</th><th>金额</th><th>状态</th></tr></thead>
          <tbody>${rows}</tbody>
        </table>
      </div>
    </div>`;

  const syncBtn = $('#orderSyncBtn');
  const refundBtn = $('#orderRefundBtn');
  const payReady = !!data.pay_ready;
  syncBtn.disabled = !payReady || o.status === 'refunded';
  syncBtn.textContent = o.status === 'delivered' ? '重新查单' : '查单补发';
  refundBtn.disabled = !payReady || o.status !== 'delivered';
  refundBtn.textContent = o.status === 'refunded' ? '已退款' : '退款';
}

async function openOrderDetail(no) {
  state.orderNo = no;
  state.orderDetail = null;
  $('#orderModalTitle').textContent = '订单详情';
  $('#orderModalNo').textContent = no;
  $('#orderDetail').innerHTML = '<div class="table-state"><span class="spinner"></span><span>正在加载…</span></div>';
  $('#orderSyncBtn').disabled = true;
  $('#orderRefundBtn').disabled = true;
  $('#orderModal').hidden = false;
  try {
    const data = await api('/orders/' + encodeURIComponent(no));
    state.orderDetail = data;
    renderOrderDetail(data);
  } catch (err) {
    $('#orderDetail').innerHTML = `<div class="table-state is-error">${esc(err.message)}</div>`;
  }
}

function closeOrderModal() {
  $('#orderModal').hidden = true;
  state.orderNo = null;
  state.orderDetail = null;
}

async function syncOrder() {
  const detail = state.orderDetail;
  if (!detail) return;
  const btn = $('#orderSyncBtn');
  const original = btn.textContent;
  btn.disabled = true;
  btn.textContent = '查单中…';
  try {
    const data = await api('/orders/' + encodeURIComponent(detail.order.out_trade_no) + '/sync', { method: 'POST' });
    toast(data.message || '已向微信查询');
    // 重新拉详情会把按钮文案与可用状态一起刷新，这里不再手工恢复。
    await openOrderDetail(detail.order.out_trade_no);
    loadOrders(state.pages.orders || 1);
  } catch (err) {
    toast(err.message, 'error');
    btn.disabled = false;
    btn.textContent = original;
  }
}

function openRefundModal() {
  const detail = state.orderDetail;
  if (!detail) return;
  const o = detail.order;
  $('#refundSummary').innerHTML = `将退款 <strong>¥${esc(fmtMoney(o.amount_cents))}</strong>` +
    `（${esc(PLAN_LABELS[o.plan] || o.plan)}）。退款后该家庭到期时间会回撤到这笔订单的起算点。`;
  $('#refundConfirm').value = '';
  $('#refundReason').value = '';
  $('#refundModal').hidden = false;
  setTimeout(() => $('#refundConfirm').focus(), 60);
}

async function submitRefund() {
  const detail = state.orderDetail;
  if (!detail) return;
  const no = detail.order.out_trade_no;
  const confirm = $('#refundConfirm').value.trim();
  if (confirm !== no) {
    toast('请完整输入订单号以确认退款', 'warn');
    return;
  }
  const btn = $('#refundSubmitBtn');
  const original = btn.textContent;
  btn.disabled = true;
  btn.textContent = '退款中…';
  try {
    await api('/orders/' + encodeURIComponent(no) + '/refund', {
      method: 'POST',
      body: JSON.stringify({ confirm, reason: $('#refundReason').value.trim() })
    });
    $('#refundModal').hidden = true;
    toast('退款已受理，会员时长已回撤');
    await openOrderDetail(no);
    loadOrders(state.pages.orders || 1);
  } catch (err) {
    toast(err.message, 'error');
  } finally {
    btn.disabled = false;
    btn.textContent = original;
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
  releases: loadReleases,
  questions: loadQuestions,
  groups: loadGroups,
  ai: loadAI,
  study: loadStudy,
  orders: loadOrders,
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

  ['users', 'families', 'devices', 'orders', 'audits'].forEach((kind) => {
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

  ['ordersStatus', 'ordersPlan', 'ordersFrom', 'ordersTo'].forEach((id) => {
    $(`#${id}`).addEventListener('change', () => loadOrders(1));
  });

  $('#ordersBody').addEventListener('click', (event) => {
    const btn = event.target.closest('[data-order-detail]');
    if (btn) openOrderDetail(btn.dataset.orderDetail);
  });

  $('#orderSyncBtn').addEventListener('click', syncOrder);
  $('#orderRefundBtn').addEventListener('click', openRefundModal);
  $('#refundSubmitBtn').addEventListener('click', submitRefund);
  $('#refundConfirm').addEventListener('keydown', (event) => {
    if (event.key === 'Enter') {
      event.preventDefault();
      submitRefund();
    }
  });

  ['users', 'families', 'devices', 'questions', 'groups', 'ai', 'orders', 'audits'].forEach((kind) => {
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
      if (id === 'orderModal') {
        state.orderNo = null;
        state.orderDetail = null;
      }
    });
  });

  $('#confirmOk').addEventListener('click', () => settleConfirm(true));
  $('#confirmCancel').addEventListener('click', () => settleConfirm(false));

  document.addEventListener('keydown', (event) => {
    if (event.key !== 'Escape') return;
    if (!$('#confirmModal').hidden) settleConfirm(false);
    if (!$('#questionModal').hidden) closeQuestionModal();
    if (!$('#refundModal').hidden) $('#refundModal').hidden = true;
    else if (!$('#orderModal').hidden) closeOrderModal();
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

/* ---------- 题组 ---------- */

const groupState = { editing: null, detail: null, cache: new Map() };

async function loadGroups(page = 1) {
  state.pages.groups = page;
  setTableLoading('groups');
  try {
    const params = new URLSearchParams();
    params.set('page', String(page));
    params.set('page_size', String(PAGE_SIZE));
    const keyword = ($('#groupsSearch').value || '').trim();
    if (keyword) params.set('keyword', keyword);
    const subject = $('#groupsSubject').value;
    if (subject) params.set('subject', subject);
    const grade = $('#groupsGrade').value;
    if (grade) params.set('grade', grade);

    const data = await api('/question-groups?' + params.toString());
    const rows = data.items || [];
    groupState.cache = new Map(rows.map((g) => [g.id, g]));
    $('#groupsBody').innerHTML = rows.length ? rows.map((g) => `<tr>
      <td><div class="cell-main"><strong>${esc(g.name)}</strong><small>${esc(g.chapter || '未分章节')} · ${esc(shortId(g.id))}</small></div></td>
      <td>${esc(SUBJECT_LABELS[g.subject] || '不限')} · ${esc(GRADE_LABELS[g.grade] || (g.grade + ' 年级'))}</td>
      <td class="mono">${fmtNum(g.item_count)}</td>
      <td class="mono">${fmtNum(g.group_size)}</td>
      <td class="mono">${Math.round((g.pass_ratio || 0) * 100)}%</td>
      <td>${badge(g.source === 'builtin' ? '内置' : g.source === 'ai' ? 'AI' : '运营', g.source === 'builtin' ? 'muted' : 'info')}</td>
      <td class="col-actions"><div class="row-actions">
        <button class="btn btn-ghost btn-sm" data-group-detail="${esc(g.id)}">题目</button>
        <button class="btn btn-ghost btn-sm" data-group-edit="${esc(g.id)}">编辑</button>
        <button class="btn btn-danger btn-sm" data-group-delete="${esc(g.id)}">停用</button>
      </div></td>
    </tr>`).join('') : emptyRow(7, '暂无题组，内置题组会在服务启动时按章节自动组建');
    tableDone('groups');
    renderPager('groups', data);
  } catch (err) {
    setTableError('groups', err.message);
    emptyPager('groups');
  }
}

function openGroupModal(group) {
  groupState.editing = group ? group.id : null;
  $('#groupModalTitle').textContent = group ? '编辑题组' : '新建题组';
  $('#gName').value = group ? group.name || '' : '';
  $('#gSubject').value = group ? group.subject || '' : 'math';
  $('#gGrade').value = String(group ? group.grade : 8);
  $('#gChapter').value = group ? group.chapter || '' : '';
  $('#gSize').value = group ? group.group_size || 5 : 5;
  $('#gRatio').value = group ? group.pass_ratio || 0.6 : 0.6;
  $('#gDescription').value = group ? group.description || '' : '';
  $('#groupModal').hidden = false;
}

async function saveGroup(event) {
  event.preventDefault();
  const body = {
    name: $('#gName').value.trim(),
    subject: $('#gSubject').value,
    grade: Number($('#gGrade').value),
    chapter: $('#gChapter').value.trim(),
    group_size: Number($('#gSize').value) || 5,
    pass_ratio: Number($('#gRatio').value) || 0.6,
    description: $('#gDescription').value.trim()
  };
  if (!body.name) { toast('请填写题组名称', 'error'); return; }
  try {
    const id = groupState.editing;
    await api(id ? `/question-groups/${encodeURIComponent(id)}` : '/question-groups', {
      method: id ? 'PUT' : 'POST', body: JSON.stringify(body)
    });
    $('#groupModal').hidden = true;
    groupState.editing = null;
    toast(id ? '题组已更新' : '题组已创建');
    await loadGroups(state.pages.groups);
    await fillAIGroupOptions();
  } catch (err) { toast(err.message, 'error'); }
}

async function openGroupDetail(id) {
  groupState.detail = id;
  try {
    const g = await api(`/question-groups/${encodeURIComponent(id)}`);
    $('#groupDetailTitle').textContent = g.name;
    $('#groupDetailMeta').textContent =
      `${SUBJECT_LABELS[g.subject] || '不限'} · ${GRADE_LABELS[g.grade] || g.grade} · 共 ${g.item_count} 题 · 每组 ${g.group_size} 题 · 答对 ${Math.round((g.pass_ratio || 0) * 100)}% 过关`;
    const items = g.items || [];
    $('#groupItemsBody').innerHTML = items.length ? items.map((q) => `<tr>
      <td><div class="cell-main"><strong class="stem-cell" title="${esc(q.stem)}">${esc(q.stem)}</strong><small>${esc(shortId(q.id))}</small></div></td>
      <td>${esc(SUBJECT_LABELS[q.subject] || q.subject)} · ${esc(GRADE_LABELS[q.grade] || q.grade)}</td>
      <td class="col-actions"><button class="btn btn-danger btn-sm" data-group-remove="${esc(q.id)}">移出</button></td>
    </tr>`).join('') : emptyRow(3, '组内还没有题目，可在上方粘贴题目 ID 添加');
    $('#groupDetailModal').hidden = false;
  } catch (err) { toast(err.message, 'error'); }
}

async function addGroupItems() {
  const id = groupState.detail;
  if (!id) return;
  const ids = ($('#groupAddIds').value || '').split(/[,，\s]+/).map((v) => v.trim()).filter(Boolean);
  if (!ids.length) { toast('请先填写题目 ID', 'error'); return; }
  try {
    const data = await api(`/question-groups/${encodeURIComponent(id)}/items`, {
      method: 'POST', body: JSON.stringify({ question_ids: ids })
    });
    $('#groupAddIds').value = '';
    toast(`已加入 ${data.added} 道题`);
    await openGroupDetail(id);
    await loadGroups(state.pages.groups);
  } catch (err) { toast(err.message, 'error'); }
}

async function deactivateGroup(id) {
  const ok = await confirmDialog({ title: '停用题组', message: '停用后该组不再出现在选择题列表，已下发的答题不受影响。', confirmText: '停用' });
  if (!ok) return;
  try {
    await api(`/question-groups/${encodeURIComponent(id)}`, { method: 'DELETE' });
    toast('题组已停用');
    await loadGroups(state.pages.groups);
    await fillAIGroupOptions();
  } catch (err) { toast(err.message, 'error'); }
}

/* ---------- AI 出题与审题 ---------- */

async function fillAIGroupOptions() {
  const select = $('#aiGroup');
  if (!select) return;
  const current = select.value;
  try {
    const data = await api('/question-groups?page=1&page_size=100');
    select.innerHTML = '<option value="">不加入</option>' + (data.items || []).map((g) =>
      `<option value="${esc(g.id)}">${esc(g.name)}（${fmtNum(g.item_count)} 题）</option>`).join('');
    if (current) select.value = current;
  } catch (err) { /* 状态提示由 loadAI 负责 */ }
}

async function refreshAIStatus() {
  try {
    const s = await api('/ai/status');
    $('#aiStatusBadge').innerHTML = badge(s.configured ? '已配置' : '未配置', s.configured ? 'ok' : 'warn');
    $('#aiModelHint').textContent = s.model ? `模型：${s.model}` : '';
    $('#aiNotice').textContent = (s.notice || '') + (s.configured ? '' :
      ' 当前未配置：请在服务端设置 KIDSLOCK_DEEPSEEK_API_KEY 后重启服务。');
    $('#aiGenerateBtn').disabled = !s.configured;
  } catch (err) {
    $('#aiStatusBadge').innerHTML = badge('状态不可用', 'danger');
    $('#aiNotice').textContent = err.message;
    $('#aiGenerateBtn').disabled = true;
  }
}

function draftPayload(d) {
  if (!d || !d.question) return {};
  if (typeof d.question === 'string') {
    try { return JSON.parse(d.question); } catch (err) { return {}; }
  }
  return d.question;
}

function draftReview(d) {
  if (!d || !d.review) return null;
  if (typeof d.review === 'string') {
    try { return JSON.parse(d.review); } catch (err) { return null; }
  }
  return d.review && d.review.verdict ? d.review : null;
}

async function loadAI(page = 1) {
  state.pages.ai = page;
  setTableLoading('ai');
  await refreshAIStatus();
  await fillAIGroupOptions();
  try {
    const params = new URLSearchParams();
    params.set('page', String(page));
    params.set('page_size', String(PAGE_SIZE));
    const status = $('#aiDraftStatus').value;
    if (status) params.set('status', status);
    const data = await api('/ai/drafts?' + params.toString());
    const rows = data.items || [];
    $('#aiBody').innerHTML = rows.length ? rows.map((d) => {
      const q = draftPayload(d);
      const r = draftReview(d);
      const verdict = r ? (r.verdict === 'pass' ? ['通过', 'ok'] : r.verdict === 'reject' ? ['建议驳回', 'danger'] : ['建议修改', 'warn']) : ['未审题', 'muted'];
      const issues = r && Array.isArray(r.issues) && r.issues.length ? ` · ${esc(r.issues.join('；'))}` : '';
      return `<tr>
        <td><div class="cell-main"><strong class="stem-cell" title="${esc(q.stem || '')}">${esc(q.stem || '（题干缺失）')}</strong><small>${esc(shortId(d.id))} · 批次 ${esc(d.batch_id || '')}</small></div></td>
        <td>${esc(SUBJECT_LABELS[q.subject] || q.subject || '—')} · ${esc(GRADE_LABELS[q.grade] || q.grade || '—')}</td>
        <td>${badge(verdict[0] + (r && r.score ? ` ${r.score}分` : ''), verdict[1])}<small class="form-hint" style="display:block;margin-top:4px;">${issues || esc(r && r.suggestion ? r.suggestion : '')}</small></td>
        <td>${badge(d.status === 'pending' ? '待审核' : d.status === 'approved' ? '已通过' : '已驳回', d.status === 'pending' ? 'warn' : d.status === 'approved' ? 'ok' : 'muted')}</td>
        <td class="col-actions"><div class="row-actions">
          ${d.status === 'pending' ? `<button class="btn btn-ghost btn-sm" data-ai-review="${esc(d.id)}">重审</button>
          <button class="btn btn-primary btn-sm" data-ai-approve="${esc(d.id)}">通过</button>
          <button class="btn btn-danger btn-sm" data-ai-reject="${esc(d.id)}">驳回</button>` : '—'}
        </div></td>
      </tr>`;
    }).join('') : emptyRow(5, '暂无草稿，配置好 AI 后可在上方生成');
    tableDone('ai');
    renderPager('ai', data);
  } catch (err) {
    setTableError('ai', err.message);
    emptyPager('ai');
  }
}

async function generateAIDrafts() {
  const btn = $('#aiGenerateBtn');
  const body = {
    subject: $('#aiSubject').value,
    grade: Number($('#aiGrade').value),
    chapter: $('#aiChapter').value.trim(),
    topic: $('#aiTopic').value.trim(),
    count: Number($('#aiCount').value) || 5,
    difficulty: $('#aiDifficulty').value,
    review: $('#aiReview').value === '1',
    group_id: $('#aiGroup').value || ''
  };
  btn.disabled = true;
  btn.textContent = '生成中…';
  try {
    const data = await api('/ai/generate', { method: 'POST', body: JSON.stringify(body) });
    toast(`已生成 ${data.count} 道待审草稿`);
    if (data.warnings && data.warnings.length) toast(data.warnings.slice(0, 2).join('；'), 'warn');
    $('#aiDraftStatus').value = 'pending';
    await loadAI(1);
  } catch (err) { toast(err.message, 'error'); }
  finally {
    btn.textContent = '生成草稿';
    btn.disabled = false;
  }
}

async function actOnDraft(id, action) {
  try {
    if (action === 'review') {
      await api('/ai/review', { method: 'POST', body: JSON.stringify({ draft_ids: [id] }) });
      toast('审题完成');
    } else if (action === 'approve') {
      await api(`/ai/drafts/${encodeURIComponent(id)}/approve`, {
        method: 'POST', body: JSON.stringify({ group_id: $('#aiGroup').value || '' })
      });
      toast('已入库并生效');
      await loadGroups(state.pages.groups);
    } else {
      await api(`/ai/drafts/${encodeURIComponent(id)}/reject`, { method: 'POST', body: '{}' });
      toast('已驳回');
    }
    await loadAI(state.pages.ai);
  } catch (err) { toast(err.message, 'error'); }
}

/* ---------- study plan ---------- */

const studyState = { deviceId: '', childId: '', plan: null };

const STUDY_MODE_LABELS = { free: '自由练习', streak: '连续答对', group: '按组闯关' };

function fillStudyForm(plan) {
  const p = plan || {};
  $('#studyMode').value = p.mode || 'free';
  $('#studyDailyGroups').value = p.daily_groups || 3;
  $('#studyGroupSize').value = p.group_size || 5;
  $('#studyPassRatio').value = p.pass_ratio || 0.6;
  $('#studyWrongThreshold').value = p.practice_wrong_threshold || 0;
  $('#studyAddCount').value = p.practice_add_count || 1;
  $('#studyGroupReward').value = p.group_reward_minutes || 0;
  $('#studySpaced').checked = !!p.spaced_repeat;
  $('#studyStarReward').checked = !!p.star_reward_enabled;
  $('#studyEnforce').checked = !!p.enforce_daily_groups;
  const stars = p.star_minutes || [1, 2, 3, 4, 5];
  for (let i = 0; i < 5; i++) $('#studyStar' + (i + 1)).value = stars[i] || 0;
}

function readStudyForm() {
  const num = (id, fallback) => {
    const n = Number($('#' + id).value);
    return Number.isFinite(n) ? n : fallback;
  };
  return {
    mode: $('#studyMode').value,
    daily_groups: num('studyDailyGroups', 3),
    group_size: num('studyGroupSize', 5),
    pass_ratio: num('studyPassRatio', 0.6),
    practice_wrong_threshold: num('studyWrongThreshold', 0),
    practice_add_count: num('studyAddCount', 1),
    group_reward_minutes: num('studyGroupReward', 10),
    star_reward_enabled: $('#studyStarReward').checked,
    star_minutes: [1, 2, 3, 4, 5].map((i) => num('studyStar' + i, i)),
    spaced_repeat: $('#studySpaced').checked,
    enforce_daily_groups: $('#studyEnforce').checked
  };
}

function renderStudySummary(data) {
  const today = data.today;
  if (!today) {
    $('#studySummary').innerHTML = '<p class="form-hint">暂无孩子档案，请先在家长端添加孩子。</p>';
    $('#studyDate').textContent = '';
    return;
  }
  const task = today.current_task;
  const rows = [
    ['今日完成组数', `${today.day.groups_done} / ${today.day.groups_target}`],
    ['今日答题 / 答对', `${today.day.questions_answered} / ${today.day.questions_correct}`],
    ['当前组进度', task ? `${task.answered} / ${task.size} 题，需答对 ${task.required_correct}` : '无进行中任务'],
    ['加练池待做', `${today.practice_pending} 道${today.practice_gate ? ' · 先清池' : ''}`],
    ['到期复习题', `${today.review_due} 道`],
    ['可领奖励', today.reward_ready ? `${today.reward_minutes} 分钟` : '—']
  ];
  $('#studySummary').innerHTML = rows.map(([label, value]) => `<div class="panel" style="padding:12px 14px; margin:0;">
    <small class="form-hint">${esc(label)}</small>
    <div style="font-size:17px; font-weight:600; margin-top:6px;">${esc(value)}</div>
  </div>`).join('');
  $('#studyModeBadge').innerHTML = badge(STUDY_MODE_LABELS[today.mode] || today.mode,
    today.enabled ? 'ok' : 'muted', true);
  $('#studyDate').textContent = today.date || '';
  $('#studyMeta').textContent = `设备 ${shortId(data.device_id)} · 配置 v${data.config_version || 0}`;
}

async function loadStudyReviews() {
  if (!studyState.childId) {
    $('#studyReviewBody').innerHTML = emptyRow(5, '请选择孩子');
    return;
  }
  try {
    const data = await api('/study/reviews?child_id=' + encodeURIComponent(studyState.childId));
    const rows = data.items || [];
    $('#studyReviewBody').innerHTML = rows.length ? rows.map((r) => `<tr>
      <td class="mono">${esc(shortId(r.question_id))}</td>
      <td class="mono">Lv.${esc(r.level)}</td>
      <td class="mono">${esc(r.due_at)}</td>
      <td class="mono">${esc(r.review_count)}</td>
      <td>${badge(r.last_correct ? '答对' : '答错', r.last_correct ? 'ok' : 'warn')}</td>
    </tr>`).join('') : emptyRow(5, '暂无复习记录，开启间隔重复并答题后生成');
    $('#studyReviewState').hidden = true;
  } catch (err) {
    $('#studyReviewBody').innerHTML = emptyRow(5, err.message);
  }
}

async function loadStudy() {
  const params = new URLSearchParams();
  if (studyState.deviceId) params.set('device_id', studyState.deviceId);
  if (studyState.childId) params.set('child_id', studyState.childId);
  try {
    const data = await api('/study/overview?' + params.toString());
    const devices = data.devices || [];
    $('#studyDevice').innerHTML = '<option value="">选择设备</option>' + devices.map((d) =>
      `<option value="${esc(d.id)}">${esc(d.name || d.client_id || shortId(d.id))}${d.family_name ? ' · ' + esc(d.family_name) : ''}</option>`).join('');
    const children = data.children || [];
    $('#studyChild').innerHTML = '<option value="">选择孩子</option>' + children.map((c) =>
      `<option value="${esc(c.id)}">${esc(c.name)} · ${esc(GRADE_LABELS[c.grade] || (c.grade + ' 年级'))}</option>`).join('');
    studyState.deviceId = data.device_id || '';
    studyState.childId = data.child_id || '';
    $('#studyDevice').value = studyState.deviceId;
    $('#studyChild').value = studyState.childId;
    studyState.plan = data.plan || null;
    fillStudyForm(studyState.plan);
    renderStudySummary(data);
    await loadStudyReviews();
  } catch (err) {
    toast(err.message, 'error');
    $('#studySummary').innerHTML = `<p class="form-hint">${esc(err.message)}</p>`;
  }
}

async function saveStudy(event) {
  event.preventDefault();
  if (!studyState.deviceId) {
    toast('请先选择设备', 'error');
    return;
  }
  try {
    await api('/study/plan?device_id=' + encodeURIComponent(studyState.deviceId), {
      method: 'PUT',
      body: JSON.stringify(readStudyForm())
    });
    toast('学习计划已保存并推送给设备');
    await loadStudy();
  } catch (err) {
    toast(err.message, 'error');
  }
}

function wireStudy() {
  $('#studyForm').addEventListener('submit', saveStudy);
  $('#studyResetBtn').addEventListener('click', () => fillStudyForm(studyState.plan));
  $('#studyDevice').addEventListener('change', () => {
    studyState.deviceId = $('#studyDevice').value;
    loadStudy();
  });
  $('#studyChild').addEventListener('change', () => {
    studyState.childId = $('#studyChild').value;
    loadStudy();
  });
}

document.addEventListener('DOMContentLoaded', wireStudy);

function wireGroupsAI() {
  $('#createGroupBtn').addEventListener('click', () => openGroupModal(null));
  $('#groupForm').addEventListener('submit', saveGroup);
  $('#groupsSearch').addEventListener('keydown', (event) => {
    if (event.key === 'Enter') { event.preventDefault(); loadGroups(1); }
  });
  ['groupsSubject', 'groupsGrade'].forEach((id) => {
    $(`#${id}`).addEventListener('change', () => loadGroups(1));
  });
  $('#groupsBody').addEventListener('click', (event) => {
    const target = event.target.closest('button');
    if (!target) return;
    if (target.dataset.groupDetail) openGroupDetail(target.dataset.groupDetail);
    else if (target.dataset.groupEdit) openGroupModal(groupState.cache.get(target.dataset.groupEdit));
    else if (target.dataset.groupDelete) deactivateGroup(target.dataset.groupDelete);
  });
  $('#groupAddBtn').addEventListener('click', addGroupItems);
  $('#groupRefreshBtn').addEventListener('click', () => openGroupDetail(groupState.detail));
  $('#groupItemsBody').addEventListener('click', async (event) => {
    const btn = event.target.closest('[data-group-remove]');
    if (!btn || !groupState.detail) return;
    try {
      await api(`/question-groups/${encodeURIComponent(groupState.detail)}/items/${encodeURIComponent(btn.dataset.groupRemove)}`, { method: 'DELETE' });
      await openGroupDetail(groupState.detail);
      await loadGroups(state.pages.groups);
    } catch (err) { toast(err.message, 'error'); }
  });

  $('#aiGenerateBtn').addEventListener('click', generateAIDrafts);
  $('#aiDraftStatus').addEventListener('change', () => loadAI(1));
  $('#aiBody').addEventListener('click', (event) => {
    const btn = event.target.closest('button');
    if (!btn) return;
    if (btn.dataset.aiReview) actOnDraft(btn.dataset.aiReview, 'review');
    else if (btn.dataset.aiApprove) actOnDraft(btn.dataset.aiApprove, 'approve');
    else if (btn.dataset.aiReject) actOnDraft(btn.dataset.aiReject, 'reject');
  });
}

document.addEventListener('DOMContentLoaded', wireGroupsAI);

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
