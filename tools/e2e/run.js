'use strict';
/**
 * 三端联调编排（方案 A）：TV 真机 + Go 服务端 + 开发者工具模拟器家长端。
 *
 * 设计要点：
 *  - 统一家长身份：脚本用固定 openid 走 dev-login，并把同一个 openid 注入模拟器
 *    storage，模拟器自动登录后与脚本属于同一 family（有断言校验）。
 *  - 家长端动作走真实页面方法（parseScanResult / submit / confirmCommand），
 *    不是脚本绕过 UI 直接打 API；脚本只负责断言与取证。
 *  - TV 侧通过 adb + run-as 读 shared_prefs，不需要 OCR、不需要查服务端 DB。
 *  - IDE CLI 直连内置 Electron（绕过 wechatide.cmd 的 cmd 引号解析），
 *    参数一律走 --args-file（新版已废弃 --args）。
 *
 * 用法：node tools/e2e/run.js [--base-url=...] [--commands=lock,temp_unlock]
 *       [--force-pair] [--cleanup] [--ticket-wait-ms=180000] [--help]
 */
const fs = require('fs');
const path = require('path');
const { spawnSync } = require('child_process');

const HERE = __dirname;
const OUT = path.join(HERE, 'out');
const ARGS_FILE = path.join(OUT, '.args.json');

const DEFAULTS = {
  baseUrl: 'http://127.0.0.1:8080',
  tvDefaultServerUrl: 'http://127.0.0.1:8080',
  project: 'F:\\tvlock\\miniprogram',
  ideRoot: 'D:\\Program Files\\微信web开发者工具',
  adb: 'D:\\Software\\AllwinnertechPhoeniSuitRelease20201225\\adb.exe',
  tv: '192.168.1.100:5555',
  openid: 'wxdev_e2e_tvlock_01',
  nickname: 'E2E联调',
  commands: 'lock,release_parent_lock,temp_unlock,verify',
  ticketWaitMs: 180000,
  ackTimeoutMs: 30000,
  onlineTimeoutMs: 60000,
  boundTimeoutMs: 40000,
  forcePair: false,
  cleanup: false,
};

// ---------------------------------------------------------------------------
// 配置 / 工具函数
// ---------------------------------------------------------------------------
function parseCli(argv) {
  const out = {};
  for (let i = 0; i < argv.length; i++) {
    const raw = argv[i];
    if (!raw.startsWith('--')) continue;
    const key = raw.slice(2);
    const eq = key.indexOf('=');
    if (eq >= 0) {
      out[key.slice(0, eq)] = key.slice(eq + 1);
    } else if (['forcePair', 'cleanup', 'help'].includes(key)) {
      out[key] = true;
    } else if (i + 1 < argv.length && !argv[i + 1].startsWith('--')) {
      out[key] = argv[++i];
    } else {
      out[key] = true;
    }
  }
  return out;
}

function loadConfig() {
  const fileCfg = {};
  const cfgPath = path.join(HERE, 'config.json');
  if (fs.existsSync(cfgPath)) {
    Object.assign(fileCfg, JSON.parse(fs.readFileSync(cfgPath, 'utf8')));
  }
  const cli = parseCli(process.argv.slice(2));
  const cfg = Object.assign({}, DEFAULTS, fileCfg, cli);
  cfg.ticketWaitMs = Number(cfg.ticketWaitMs);
  cfg.ackTimeoutMs = Number(cfg.ackTimeoutMs);
  cfg.onlineTimeoutMs = Number(cfg.onlineTimeoutMs);
  cfg.boundTimeoutMs = Number(cfg.boundTimeoutMs);
  cfg.forcePair = !!cfg.forcePair && cfg.forcePair !== 'false';
  cfg.cleanup = !!cfg.cleanup && cfg.cleanup !== 'false';
  cfg.baseUrl = String(cfg.baseUrl).replace(/\/+$/, '');
  return cfg;
}

const cfg = loadConfig();

if (cfg.help) {
  console.log([
    '三端联调（方案 A）用法：',
    '  node tools/e2e/run.js [选项]',
    '',
    '常用选项：',
    '  --base-url=URL          服务端地址（默认 http://127.0.0.1:8080；TV 必须指向同一地址）',
    '  --commands=a,b,c        指令序列（默认 lock,release_parent_lock,temp_unlock,verify）',
    '  --openid=ID             固定 dev-login 家长身份（默认 wxdev_e2e_tvlock_01）',
    '  --tv=SERIAL             TV adb 序列号（默认 192.168.1.100:5555）',
    '  --ide-root=DIR          微信开发者工具安装目录',
    '  --force-pair            即使已绑定也重新走配对链路',
    '  --cleanup               结束后解绑设备（让 TV 回到配对态）',
    '  --ticket-wait-ms=N      等待 TV 刷新过期配对票据的上限（默认 180000）',
    '',
    '产物：tools/e2e/out/report.json、summary.txt、logcat.txt、tv-*.png',
  ].join('\n'));
  process.exit(0);
}

fs.mkdirSync(OUT, { recursive: true });

const report = {
  startedAt: new Date().toISOString(),
  finishedAt: null,
  ok: false,
  config: Object.assign({}, cfg),
  steps: [],
  identity: null,
  device: null,
  commands: [],
  artifacts: {},
  error: null,
};

function log(msg) { console.log('[e2e] ' + msg); }
function assert(cond, msg) { if (!cond) throw new Error(msg); }
function sleep(ms) { return new Promise(r => setTimeout(r, ms)); }
function normUrl(u) { return String(u || '').trim().replace(/\/+$/, ''); }

function rec(name, detail, extra) {
  const entry = Object.assign({ name, ok: true, at: new Date().toISOString(), detail }, extra || {});
  report.steps.push(entry);
  log('OK  ' + name + (detail && typeof detail === 'object' ? ' · ' + JSON.stringify(detail).slice(0, 220) : ''));
}

async function poll(fn, opts) {
  const start = Date.now();
  let last;
  while (Date.now() - start < opts.timeout) {
    try {
      const v = await fn();
      if (v !== undefined && v !== null && v !== false) return v;
    } catch (e) {
      last = e;
      if (opts.rethrow) throw e;
    }
    await sleep(opts.interval || 1500);
  }
  throw new Error('poll timeout [' + opts.label + '] after ' + opts.timeout + 'ms' +
    (last ? ' (last: ' + last.message + ')' : ''));
}

// ---------------------------------------------------------------------------
// HTTP（服务端）
// ---------------------------------------------------------------------------
async function api(method, p, body, token) {
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), 12000);
  try {
    const headers = { 'Content-Type': 'application/json' };
    if (token) headers.Authorization = 'Bearer ' + token;
    const res = await fetch(cfg.baseUrl + p, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
      signal: ctrl.signal,
    });
    const text = await res.text();
    let json;
    try { json = JSON.parse(text); } catch (e) {
      throw new Error(method + ' ' + p + ' 非 JSON 响应 (HTTP ' + res.status + '): ' + text.slice(0, 200));
    }
    if (json.code !== 0) {
      const err = new Error(method + ' ' + p + ' -> code ' + json.code + ': ' + json.message);
      err.apiCode = json.code;
      err.apiData = json.data;
      throw err;
    }
    return json.data;
  } finally {
    clearTimeout(timer);
  }
}

// ---------------------------------------------------------------------------
// IDE（直连内置 Electron，避开 wechatide.cmd 的 cmd 引号解析）
// ---------------------------------------------------------------------------
const BOOTSTRAP =
  "const e=process.argv[1],a=process.argv.slice(2).filter(function(x){return x!=='--electron'});" +
  "if(!process.env.cwd)process.env.cwd=process.cwd();" +
  "process.argv=[process.execPath,e,'--electron'].concat(a);require(e)";

function ide(tool, params) {
  const exe = path.join(cfg.ideRoot, '微信开发者工具.exe');
  const cli = path.join(cfg.ideRoot, 'resources', 'app.asar.unpacked', 'js', 'common', 'cli', 'skill-index.js');
  const argv = ['-e', BOOTSTRAP, cli, '-c', 'WorkBuddy', tool];
  for (const [k, v] of Object.entries(params || {})) {
    if (v === undefined || v === null) continue;
    argv.push('--' + k, String(v));
  }
  const r = spawnSync(exe, argv, {
    cwd: cfg.ideRoot,
    env: Object.assign({}, process.env, { ELECTRON_RUN_AS_NODE: '1', ELECTRON: '' }),
    encoding: 'utf8', timeout: 120000, windowsHide: true, maxBuffer: 8 * 1024 * 1024,
  });
  const out = String(r.stdout || '').trim();
  let parsed;
  try { parsed = JSON.parse(out); } catch (e) {
    throw new Error('IDE 工具 ' + tool + ' 输出无法解析: ' + out.slice(0, 300) +
      ' | stderr: ' + String(r.stderr || '').slice(0, 200));
  }
  if (!parsed.ok) {
    const err = new Error('IDE 工具 ' + tool + ' 失败: ' + (parsed.message || JSON.stringify(parsed).slice(0, 300)));
    err.ide = parsed;
    throw err;
  }
  return parsed.result === undefined ? parsed : parsed.result;
}

function argsFile(args) {
  fs.mkdirSync(OUT, { recursive: true });
  fs.writeFileSync(ARGS_FILE, JSON.stringify(args || []), 'utf8');
  return ARGS_FILE;
}

function evalRaw(fnSource, args) {
  const r = ide('automation_evaluate', {
    project: cfg.project,
    'fn-source': fnSource,
    'args-file': argsFile(args || []),
  });
  const inner = r && r.result;
  if (!inner || inner.result === undefined) {
    throw new Error('evaluate 无返回值: ' + JSON.stringify(r).slice(0, 300));
  }
  return inner.result;
}

async function evalJs(fnSource, args) {
  try {
    return await evalRaw(fnSource, args);
  } catch (e) {
    if (!/timeout waiting for automator/i.test(e.message)) throw e;
    log('automator 超时，刷新模拟器运行时后重试一次…');
    try { ide('simulator_refresh', { project: cfg.project }); } catch (e2) { /* 忽略 */ }
    await sleep(5000);
    return evalRaw(fnSource, args);
  }
}

// ---------------------------------------------------------------------------
// TV（adb）
// ---------------------------------------------------------------------------
function adbRaw(args, opts) {
  const o = opts || {};
  spawnSync(cfg.adb, ['connect', cfg.tv], {
    encoding: 'utf8', timeout: 20000, windowsHide: true, maxBuffer: 2 * 1024 * 1024,
  });
  const r = spawnSync(cfg.adb, ['-s', cfg.tv].concat(args), {
    encoding: o.buffer ? 'buffer' : 'utf8',
    timeout: o.timeout || 60000,
    windowsHide: true,
    maxBuffer: 20 * 1024 * 1024,
  });
  if (r.status !== 0 && !o.allowFail) {
    throw new Error('adb ' + args.join(' ') + ' 失败: ' +
      String(r.stderr || r.stdout || '').slice(0, 300));
  }
  return r.stdout;
}

function decode(s) {
  return s.replace(/&quot;/g, '"').replace(/&apos;/g, "'")
    .replace(/&lt;/g, '<').replace(/&gt;/g, '>').replace(/&amp;/g, '&');
}

function parsePrefs(xml) {
  const out = {};
  let m;
  const reStr = /<string name="([^"]+)">([^<]*)<\/string>/g;
  while ((m = reStr.exec(xml))) out[m[1]] = decode(m[2]);
  const reNum = /<(?:long|int|float) name="([^"]+)" value="([^"]*)"/g;
  while ((m = reNum.exec(xml))) out[m[1]] = Number(m[2]);
  const reBool = /<boolean name="([^"]+)" value="([^"]*)"/g;
  while ((m = reBool.exec(xml))) out[m[1]] = m[2] === 'true';
  return out;
}

function tvPrefs() {
  return parsePrefs(String(adbRaw(['shell', 'run-as com.kidslock.tv cat shared_prefs/kidslock_prefs.xml'])));
}

function tvScreenshot(name) {
  try {
    const remote = '/sdcard/kidslock_e2e.png';
    adbRaw(['shell', 'screencap -p ' + remote]);
    const dest = path.join(OUT, name);
    const r = spawnSync(cfg.adb, ['-s', cfg.tv, 'pull', remote, dest], {
      encoding: 'utf8', timeout: 60000, windowsHide: true,
    });
    return r.status === 0 ? dest : null;
  } catch (e) {
    return null;
  }
}

function tvLogcat() {
  try {
    const txt = String(adbRaw(['logcat', '-d', '-t', '400'], { timeout: 90000 }));
    const dest = path.join(OUT, 'logcat.txt');
    fs.writeFileSync(dest, txt, 'utf8');
    return dest;
  } catch (e) {
    return null;
  }
}

// ---------------------------------------------------------------------------
// 注入 / 读取用的页面脚本
// ---------------------------------------------------------------------------
const FN_INJECT =
  "function(a){ wx.setStorageSync('kl_dev_openid', a.openid);" +
  "wx.setStorageSync('kl_connection', {mode:'server', baseUrl:a.baseUrl});" +
  "wx.removeStorageSync('kl_session'); wx.removeStorageSync('kl_token'); return true; }";

const FN_SESSION =
  "function(){ var s=wx.getStorageSync('kl_session'); var t=wx.getStorageSync('kl_token');" +
  "var c=wx.getStorageSync('kl_connection'); return {s:s,t:t,c:c}; }";

const FN_PARSE_QR =
  "function(a){ var ps=getCurrentPages(); var p=ps[ps.length-1]; p.parseScanResult(a);" +
  "return {code:p.data.code, token:p.data.token, scanned:p.data.scannedText}; }";

const FN_SUBMIT =
  "function(){ var ps=getCurrentPages(); var p=ps[ps.length-1]; p.submit(); return true; }";

const FN_INDEX =
  "function(){ var ps=getCurrentPages(); var p=ps[ps.length-1];" +
  "return {route:p.route, primary:p.data.primary, text:p.data.commandStateText, badge:p.data.badge}; }";

const FN_TAP =
  "function(a){ var ps=getCurrentPages(); var p=ps[ps.length-1];" +
  "p.onActionTap({currentTarget:{dataset:{key:a.key}}});" +
  "return {visible:p.data.sheet.visible, key:p.data.sheet.key}; }";

const FN_FORCE_SHEET =
  "function(a){ var ps=getCurrentPages(); var p=ps[ps.length-1];" +
  "p.setData({sheet:{visible:true,key:a.key,title:'',desc:'',showMinutes:a.key==='temp_unlock'," +
  "minutes:a.minutes,minuteOptions:[5,10,15,20,30]}}); return true; }";

const FN_CONFIRM =
  "function(a){ var ps=getCurrentPages(); var p=ps[ps.length-1];" +
  "p.pendingRequestId=a.rid; p.confirmCommand(); return true; }";

// ---------------------------------------------------------------------------
// 主流程
// ---------------------------------------------------------------------------
async function run() {
  let token = null;
  let deviceId = null;

  // 0. 前置：三端可达 + 地址一致
  const health = await api('GET', '/v1/health');
  rec('后端健康检查', { status: health.status, serverTime: health.server_time });

  const model = String(adbRaw(['shell', 'getprop ro.product.model'])).trim();
  const focus = String(adbRaw(['shell', 'dumpsys window | grep mCurrentFocus'])).trim();
  rec('TV 真机在线', { serial: cfg.tv, model, focus });

  const pages = await evalJs('function(){return getCurrentPages().map(function(p){return p.route;});}');
  assert(Array.isArray(pages) && pages.length > 0, '模拟器没有页面栈');
  rec('模拟器运行时就绪', { pages });

  const prefs0 = tvPrefs();
  const tvUrl = prefs0.server_base_url || cfg.tvDefaultServerUrl;
  assert(normUrl(tvUrl) === normUrl(cfg.baseUrl),
    'TV 服务器地址(' + tvUrl + ') 与脚本(' + cfg.baseUrl + ') 不一致，三端会连到不同后端');
  rec('三端指向同一后端', { baseUrl: cfg.baseUrl, tvUrl });

  // 1. 统一家长身份
  const login = await api('POST', '/v1/auth/dev-login', {
    openid: cfg.openid, nickname: cfg.nickname,
  });
  token = login.access_token;
  report.identity = {
    openid: cfg.openid,
    userId: login.user.id,
    familyId: login.family.id,
    familyName: login.family.name,
    children: (login.children || []).map(c => ({ id: c.id, name: c.name })),
    isNew: login.is_new,
  };
  assert(token && login.family.id, 'dev-login 未返回 token/family');
  assert((login.children || []).length > 0, '家庭没有孩子档案，无法绑定');
  rec('家长身份（脚本侧）', report.identity);

  // 2. 注入模拟器并重启运行时，断言两端同一家庭
  await evalJs(FN_INJECT, [{ openid: cfg.openid, baseUrl: cfg.baseUrl }]);
  ide('simulator_refresh', { project: cfg.project });
  await sleep(4500);
  const sess = await poll(async () => {
    const v = await evalJs(FN_SESSION);
    if (v && v.s && v.s.user && v.s.user.wx_openid === cfg.openid && v.t) return v;
    return false;
  }, { timeout: 35000, interval: 2000, label: '模拟器 dev-login 完成' });
  assert(sess.s.family.id === login.family.id,
    '模拟器家庭(' + sess.s.family.id + ') 与脚本家庭(' + login.family.id + ') 不一致');
  rec('家长身份统一（模拟器）', {
    loginMode: sess.s.login_mode,
    familyId: sess.s.family.id,
    connection: sess.c,
    tokenPresent: !!sess.t,
  });

  // 3. TV 配对票据
  let prefs = tvPrefs();
  let ticket = null;
  if (prefs.device_token) {
    deviceId = prefs.device_id;
    rec('TV 已持有设备令牌', { deviceId });
  } else {
    ticket = {
      token: prefs.pairing_token,
      qr: prefs.pairing_qr_payload,
      code: prefs.server_pairing_code,
      expires: Number(prefs.pairing_token_expires) || 0,
      clientId: prefs.client_id,
      deviceId: prefs.device_id,
    };
    if (!ticket.token || ticket.expires <= Date.now() + 30000) {
      log('配对票据即将/已经过期，等待 TV 自动刷新（服务端有 1 次/分钟限流，可能需等待）…');
      const fresh = await poll(async () => {
        const p = tvPrefs();
        if (p.pairing_token && p.pairing_token !== ticket.token &&
          Number(p.pairing_token_expires) > Date.now() + 60000) return p;
        return false;
      }, { timeout: cfg.ticketWaitMs, interval: 3000, label: 'TV 刷新配对票据' });
      ticket = {
        token: fresh.pairing_token,
        qr: fresh.pairing_qr_payload,
        code: fresh.server_pairing_code,
        expires: Number(fresh.pairing_token_expires),
        clientId: fresh.client_id,
        deviceId: fresh.device_id,
      };
    }
    assert(ticket.qr && ticket.code, 'TV 配对二维码/配对码缺失');
    rec('TV 配对票据', {
      code: ticket.code, deviceId: ticket.deviceId, clientId: ticket.clientId,
      expiresAt: new Date(ticket.expires).toISOString(),
    });
  }

  // 4. 家长端 UI 发起绑定
  const listNow = await api('GET', '/v1/devices', undefined, token);
  const targetId = deviceId || (ticket && ticket.deviceId);
  const already = (listNow.items || []).find(it =>
    it.device && it.device.id === targetId && it.device.status === 'bound');

  if (already && !cfg.forcePair) {
    deviceId = already.device.id;
    rec('设备已绑定，跳过配对（可加 --force-pair 强制重跑）', { deviceId, name: already.device.name });
  } else {
    assert(ticket, '设备未绑定且没有可用配对票据');
    ide('automation_navigate', { project: cfg.project, action: 'navigateTo', url: '/pages/pair/pair' });
    await sleep(1500);
    const parsed = await evalJs(FN_PARSE_QR, [ticket.qr]);
    assert(parsed.code === ticket.code,
      '家长端解析配对码不符：得到 ' + parsed.code + '，期望 ' + ticket.code);
    rec('家长端 UI 解析电视二维码', { code: parsed.code, scanned: parsed.scanned });

    await evalJs(FN_SUBMIT);
    const boundDevice = await poll(async () => {
      const d = await api('GET', '/v1/devices', undefined, token);
      const it = (d.items || []).find(x => x.device && x.device.id === ticket.deviceId &&
        x.device.status === 'bound');
      return it ? it.device : false;
    }, { timeout: 30000, interval: 2000, label: '服务端绑定完成' });
    deviceId = boundDevice.id;
    rec('家长端 UI 发起绑定成功', { deviceId, name: boundDevice.name, status: boundDevice.status });
  }

  report.device = { id: deviceId };

  // 5. TV 领取令牌 + WS 上线
  if (!prefs.device_token) {
    const got = await poll(async () => {
      const p = tvPrefs();
      return p.device_token ? p : false;
    }, { timeout: cfg.boundTimeoutMs, interval: 2500, label: 'TV 领取 device_token' });
    rec('TV 领取长期设备令牌', { deviceId: got.device_id });
  }
  const deviceInfo = await poll(async () => {
    const d = await api('GET', '/v1/devices/' + deviceId, undefined, token);
    return d.online === true ? d : false;
  }, { timeout: cfg.onlineTimeoutMs, interval: 2500, label: 'TV WebSocket 上线' });
  report.device.online = true;
  report.device.name = (deviceInfo.device || {}).name;
  rec('TV WebSocket 在线', { online: true, name: report.device.name });

  report.artifacts['tv-bound.png'] = tvScreenshot('tv-bound.png');

  // 6. 家长端 UI 下发指令 → 服务端 → TV 执行 → 回执 → UI 展示
  const types = String(cfg.commands).split(',').map(s => s.trim()).filter(Boolean);
  for (const type of types) {
    ide('automation_navigate', { project: cfg.project, action: 'reLaunch', url: '/pages/index/index' });
    await poll(async () => {
      const v = await evalJs(FN_INDEX);
      return v && v.primary && v.primary.id ? v : false;
    }, { timeout: 25000, interval: 1500, label: '首页加载到设备' });

    const before = await api('GET', '/v1/devices/' + deviceId + '/commands?limit=20', undefined, token);
    const known = new Set((before.items || []).map(x => x.id));

    const tap = await evalJs(FN_TAP, [{ key: type }]);
    const realTap = !!(tap && tap.visible);
    if (!realTap) {
      await evalJs(FN_FORCE_SHEET, [{ key: type, minutes: 10 }]);
      log('指令 ' + type + ' 的按钮当前不可用，降级为注入 sheet 后调用同一页面方法');
    }
    await evalJs(FN_CONFIRM, [{ rid: 'e2e_' + Date.now() + '_' + type }]);

    const cmd = await poll(async () => {
      const d = await api('GET', '/v1/devices/' + deviceId + '/commands?limit=20', undefined, token);
      return (d.items || []).find(x => !known.has(x.id)) || false;
    }, { timeout: 20000, interval: 1200, label: '指令 ' + type + ' 入库' });

    const final = await poll(async () => {
      const d = await api('GET', '/v1/commands/' + cmd.id, undefined, token);
      const st = (d.command || {}).status;
      return (st === 'acked' || st === 'failed' || st === 'expired') ? d : false;
    }, { timeout: cfg.ackTimeoutMs, interval: 1500, label: '指令 ' + type + ' 回执' });

    const status = final.command.status;
    const uiText = await poll(async () => {
      const v = await evalJs(FN_INDEX);
      return v && v.text && v.text.indexOf('电视已执行') >= 0 ? v.text : false;
    }, { timeout: 9000, interval: 900, label: '家长端 UI 回执文案' }).catch(() => null);

    const shot = tvScreenshot('tv-' + type + '.png');
    report.commands.push({
      type, commandId: cmd.id, status, result: final.result || null,
      uiTap: realTap, uiText: uiText || null, screenshot: shot,
    });
    assert(status === 'acked',
      '指令 ' + type + ' 未成功执行：' + status + ' ' + JSON.stringify(final.result || ''));
    rec('三端指令闭环 ' + type, { status, uiTap: realTap, uiText: uiText || '(未捕获到 UI 文案)' });
    await sleep(1500);
  }

  // 7. 可选清理
  if (cfg.cleanup && deviceId) {
    await api('DELETE', '/v1/devices/' + deviceId, undefined, token);
    rec('清理：解绑设备，TV 回到配对态', { deviceId });
  }
}

function buildSummary(r) {
  const lines = [
    '三端联调报告（方案 A：TV 真机 + 服务端 + 模拟器家长端）',
    '开始: ' + r.startedAt,
    '结束: ' + r.finishedAt,
    '结果: ' + (r.ok ? 'PASS' : 'FAIL'),
    '后端: ' + r.config.baseUrl,
    'TV  : ' + r.config.tv,
    '',
  ];
  if (r.identity) {
    lines.push('家长身份: ' + r.identity.openid + ' / family ' + r.identity.familyId);
  }
  if (r.device) {
    lines.push('设备: ' + r.device.id + ' online=' + !!r.device.online);
  }
  lines.push('', '步骤:');
  for (const s of r.steps) {
    lines.push('  [' + (s.ok ? 'OK' : 'NG') + '] ' + s.name +
      (s.detail ? ' · ' + JSON.stringify(s.detail).slice(0, 160) : ''));
  }
  lines.push('', '指令闭环:');
  for (const c of r.commands) {
    lines.push('  ' + c.type + ' -> ' + c.status + '  (uiTap=' + c.uiTap + ', ui=' + (c.uiText || '-') + ')');
  }
  if (r.error) lines.push('', '错误: ' + r.error);
  lines.push('', '产物目录: ' + OUT);
  lines.push('注意: 使用线上共享库时会写入一个独立 dev 测试家庭，如需清除可加 --cleanup 或在 admin 后台删除。');
  return lines.join('\n') + '\n';
}

(async function main() {
  try {
    log('启动三端联调，后端 ' + cfg.baseUrl + '，TV ' + cfg.tv);
    await run();
    report.ok = true;
  } catch (e) {
    report.ok = false;
    report.error = e && e.message ? e.message : String(e);
    report.steps.push({ name: '中断', ok: false, at: new Date().toISOString(), detail: report.error });
    log('FAIL ' + report.error);
  } finally {
    report.finishedAt = new Date().toISOString();
    report.artifacts.logcat = tvLogcat();
    try {
      fs.writeFileSync(path.join(OUT, 'report.json'), JSON.stringify(report, null, 2), 'utf8');
      fs.writeFileSync(path.join(OUT, 'summary.txt'), buildSummary(report), 'utf8');
    } catch (e) {
      log('报告写入失败: ' + e.message);
    }
    log('报告: ' + path.join(OUT, 'summary.txt'));
    log('总体结果: ' + (report.ok ? 'PASS' : 'FAIL'));
    process.exit(report.ok ? 0 : 1);
  }
})();
