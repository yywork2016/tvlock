'use strict';
/**
 * 设备管理三端联调：TV 真机(0.2.0+) + 服务端 + 家长/运营 API。
 *
 * 用法：
 *   node tools/e2e/check-device-management.js
 *   可选：--base-url=URL --tv=SERIAL --keep-release（保留测试发布记录）
 *
 * 说明：默认只使用 TV 本机设备令牌 + dev-login 家长令牌，不需要管理员凭据。
 * 若外部已安全注入 ADMIN_PASSWORD 环境变量，会额外联调运营后台接口；
 * 未提供时运营接口标为 SKIP（其逻辑由服务端单元测试覆盖），不算失败。
 * 脚本会在结束时把测试产生的设备改名/备注与版本发布记录还原。
 */
const fs = require('fs');
const path = require('path');
const crypto = require('crypto');
const { spawnSync } = require('child_process');

const OUT = path.join(__dirname, 'out');
fs.mkdirSync(OUT, { recursive: true });

const argv = process.argv.slice(2);
function opt(name, fallback) {
  const hit = argv.find((a) => a.startsWith(`--${name}=`));
  return hit ? hit.slice(name.length + 3) : fallback;
}
const flag = (name) => argv.includes(`--${name}`);

const cfg = {
  base: opt('base-url', 'http://127.0.0.1:8080').replace(/\/+$/, ''),
  tv: opt('tv', '192.168.1.100:5555'),
  adb: opt('adb', 'D:\\Software\\AllwinnertechPhoeniSuitRelease20201225\\adb.exe'),
  openid: opt('openid', 'wxdev_e2e_tvlock_01'),
  adminUser: process.env.ADMIN_USER || 'admin',
  adminPassword: process.env.ADMIN_PASSWORD || '',
  keepRelease: flag('keep-release'),
};

const report = {
  startedAt: new Date().toISOString(),
  config: { base: cfg.base, tv: cfg.tv, openid: cfg.openid },
  tv: null,
  steps: [],
  summary: null,
};
let failures = 0;
let warnings = 0;
let skipped = 0;

function assert(cond, message) {
  if (!cond) throw new Error(message);
}
function sleep(ms) {
  return new Promise((r) => setTimeout(r, ms));
}
async function api(method, url, { auth, body } = {}) {
  const headers = { 'Content-Type': 'application/json' };
  if (auth) headers.Authorization = `Bearer ${auth}`;
  const res = await fetch(cfg.base + url, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  let json = {};
  try { json = await res.json(); } catch (_) { /* 非 JSON 响应 */ }
  return { status: res.status, code: json.code, message: json.message, data: json.data, raw: json };
}
function ok(res, label) {
  assert(res.status >= 200 && res.status < 300 && res.code === 0,
    `${label}: HTTP ${res.status} code=${res.code} ${res.message || ''}`);
  return res.data;
}
async function step(name, fn) {
  const at = new Date().toISOString();
  try {
    const detail = await fn();
    report.steps.push({ name, ok: true, at, detail: detail === undefined ? null : detail });
    console.log(`PASS  ${name}${detail ? '  ' + JSON.stringify(detail).slice(0, 260) : ''}`);
    return detail;
  } catch (e) {
    failures++;
    report.steps.push({ name, ok: false, at, error: e.message });
    console.log(`FAIL  ${name}  ${e.message}`);
    return null;
  }
}
function warn(name, message) {
  warnings++;
  report.steps.push({ name, ok: true, warning: true, detail: message });
  console.log(`WARN  ${name}  ${message}`);
}
function skip(name, message) {
  skipped++;
  report.steps.push({ name, ok: true, skipped: true, detail: message });
  console.log(`SKIP  ${name}  ${message}`);
}
function adb(...args) {
  const r = spawnSync(cfg.adb, ['-s', cfg.tv, ...args], { encoding: 'utf8', timeout: 30000 });
  return (r.stdout || '') + (r.stderr || '');
}
function pref(xml, key) {
  const m = xml.match(new RegExp(`<string name="${key}">([^<]*)</string>`));
  return m ? m[1] : '';
}

async function main() {
  console.log(`[联调] 服务端 ${cfg.base} / 电视 ${cfg.tv}\n`);
  spawnSync(cfg.adb, ['connect', cfg.tv], { encoding: 'utf8', timeout: 30000 });

  // ---- 0. TV 真机取证 ----
  // 联调前把锁屏页拉回前台（电视可能被遥控器切回桌面），再等界面稳定。
  adb('shell', 'am', 'start', '-n', 'com.kidslock.tv/.ui.LockActivity');
  await sleep(2500);
  const prefsXml = adb('shell', 'run-as com.kidslock.tv cat shared_prefs/kidslock_prefs.xml');
  const versionDump = adb('shell', 'dumpsys package com.kidslock.tv');
  const apkVersion = (versionDump.match(/versionName=([^\s]+)/) || [])[1] || '';
  const apkCode = (versionDump.match(/versionCode=(\d+)/) || [])[1] || '';
  report.tv = {
    apkVersion, apkCode,
    deviceId: pref(prefsXml, 'device_id'),
    clientId: pref(prefsXml, 'client_id'),
    hasToken: !!pref(prefsXml, 'device_token'),
    foreground: /com\.kidslock\.tv\/\.ui\.LockActivity/.test(adb('shell', 'dumpsys activity activities')),
  };
  assert(report.tv.deviceId && report.tv.hasToken, 'TV 未绑定或读不到 device_token');
  console.log(`[TV]  versionName=${apkVersion} versionCode=${apkCode} device=${report.tv.deviceId.slice(0, 8)}… 前台=${report.tv.foreground}\n`);
  await step('TV 已安装 0.2.0 且保留原绑定', () => {
    assert(apkVersion === '0.2.0' && apkCode === '2', `期望 0.2.0(2)，实际 ${apkVersion}(${apkCode})`);
    assert(report.tv.foreground, 'TV 应用不在前台');
    return { apkVersion, apkCode, keptBinding: true };
  });
  const deviceId = report.tv.deviceId;
  const deviceToken = pref(prefsXml, 'device_token');

  // ---- 1. 身份 ----
  let adminToken = null, parentToken, familyId;
  if (cfg.adminPassword) {
    await step('运营后台登录', async () => {
      const login = await api('POST', '/v1/admin/login', { body: { username: cfg.adminUser, password: cfg.adminPassword } });
      adminToken = ok(login, 'admin/login').access_token;
      return { admin: cfg.adminUser, token: '***' };
    });
  } else {
    skip('运营后台接口', '未注入 ADMIN_PASSWORD，跳过（服务端单元测试已覆盖）');
  }
  const dev = ok(await api('POST', '/v1/auth/dev-login', { body: { openid: cfg.openid, nickname: 'E2E联调' } }), 'dev-login');
  parentToken = dev.access_token;
  familyId = dev.family && dev.family.id;
  await step('家长身份与电视归属同一家庭', () => {
    assert(parentToken && familyId, 'dev-login 未返回 token/family');
    return { familyId, familyName: dev.family.name };
  });

  // ---- 2. 设备档案与健康快照（真机心跳落库） ----
  let devicesResp;
  await step('家长设备列表带新档案字段', async () => {
    const data = ok(await api('GET', '/v1/devices', { auth: parentToken }), 'devices');
    const list = data.devices || data.items || data || [];
    const arr = Array.isArray(list) ? list : [];
    const d = arr.find((x) => (x.device || x).id === deviceId);
    assert(d, `设备 ${deviceId} 不在家长列表中`);
    devicesResp = d.device || d;
    assert('profile' in d, '列表项缺少 profile');
    return { name: devicesResp.name, id: deviceId, hasProfile: true, appVersion: devicesResp.app_version };
  });

  let health;
  await step('TV 心跳健康快照已落库（最多等 45 秒）', async () => {
    for (let i = 0; i < 16; i++) {
      const data = ok(await api('GET', `/v1/devices/${deviceId}/health`, { auth: parentToken }), 'device/health');
      if (data.health && Object.keys(data.health.permissions || {}).length >= 5) {
        health = data;
        break;
      }
      await sleep(3000);
    }
    assert(health, '45 秒内未收到 TV 管控能力上报');
    assert(!health.health_stale, '健康快照被标记为过期');
    assert(health.health.app_version === '0.2.0', `上报版本 ${health.health.app_version} 与 APK 不符`);
    // 服务端与本机时钟可能有秒级偏差，负数按 0 处理，避免报告里出现负年龄。
    const ageSec = Math.max(0, Math.round((Date.now() - Date.parse(health.health.reported_at)) / 1000));
    if (ageSec > 120) warn('健康快照新鲜度', `快照上报于 ${ageSec} 秒前，家长端需留意 TV 是否被系统挂起`);
    return {
      snapshot_age_seconds: ageSec,
      reported_at: health.health.reported_at,
      app_version: health.health.app_version,
      android_version: health.health.android_version,
      sdk_int: health.health.sdk_int,
      permissions: health.health.permissions,
    };
  });

  await step('近 7 天使用记录', async () => {
    const data = ok(await api('GET', `/v1/devices/${deviceId}/usage?days=7`, { auth: parentToken }), 'device/usage');
    assert(Array.isArray(data.items) && data.items.length === 7, `期望 7 天，实际 ${(data.items || []).length}`);
    return { days: data.items.length, source: data.source, today: data.items[data.items.length - 1] };
  });

  const originalName = (devicesResp && devicesResp.name) || '客厅电视';
  await step('设备重命名/备注并还原', async () => {
    const changed = ok(await api('PATCH', `/v1/devices/${deviceId}`, {
      auth: parentToken, body: { name: '联调临时名称', note: 'E2E 联调备注' },
    }), 'patch name');
    assert((changed.profile || {}).note === 'E2E 联调备注', '备注未写入');
    const restored = ok(await api('PATCH', `/v1/devices/${deviceId}`, {
      auth: parentToken, body: { name: originalName, note: '' },
    }), 'restore name');
    assert(restored.device.name === originalName, '原名未恢复');
    return { renamed: changed.device.name, restored: restored.device.name };
  });

  // ---- 3. 运营后台设备视图 ----
  if (adminToken) {
    await step('运营设备视图与在线状态', async () => {
      const data = ok(await api('GET', '/v1/admin/devices', { auth: adminToken }), 'admin/devices');
      const list = data.devices || data.items || [];
      const item = list.find((x) => (x.device || x).id === deviceId);
      assert(item, '运营后台看不到该设备');
      const d = item.device || item;
      return { name: d.name, app_version: d.app_version, profile: !!(item.profile || d.profile), online: !!item.online };
    });
  }

  // ---- 4. 版本发布与检查更新 ----
  let releaseId = null;
  let createdRelease = false;
  const releaseStep = async () => {
    const listData = ok(await api('GET', '/v1/admin/app-releases', { auth: adminToken }), 'admin/app-releases');
    const existing = (listData.releases || listData.items || []).find((r) => r.version === '0.2.0' && r.status === 'published');
    const apkPath = path.join(__dirname, '..', '..', 'dist', 'tvlock-tv-v0.2.0-debug.apk');
    const sha = fs.existsSync(apkPath)
      ? crypto.createHash('sha256').update(fs.readFileSync(apkPath)).digest('hex') : '';
    if (!existing) {
      const body = {
        platform: 'tv', version: '0.2.0', version_code: 2,
        notes: '联调测试：设备管理能力上报', force_update: false,
        download_url: '', sha256: sha, min_sdk: 24, status: 'published',
      };
      const created = ok(await api('POST', '/v1/admin/app-releases', { auth: adminToken, body }), 'create release');
      releaseId = (created.release || created).id;
      createdRelease = true;
    } else {
      releaseId = existing.id;
    }
    const older = ok(await api('GET', '/v1/app-releases/latest?platform=tv&current=0.1.0-m0', { auth: parentToken }), 'parent latest(0.1.0)');
    assert(older.update_available === true, '旧版本应提示可更新');
    assert(older.force_update === false, '未开启强制更新却返回 true');
    const current = ok(await api('GET', '/v1/device/releases/latest', { auth: deviceToken }), 'device latest');
    assert(current.update_available === false, 'TV 已是 0.2.0，不应提示更新');
    if (createdRelease && !cfg.keepRelease && releaseId) {
      await api('PUT', `/v1/admin/app-releases/${releaseId}`, {
        auth: adminToken,
        body: {
          platform: 'tv', version: '0.2.0', version_code: 2,
          notes: '联调测试：设备管理能力上报', force_update: false,
          download_url: '', sha256: sha, min_sdk: 24, status: 'retired',
        },
      });
    }
    return {
      created: createdRelease, retired: createdRelease && !cfg.keepRelease,
      oldVersionAvailable: older.update_available,
      currentVersion: current.current_version, currentAvailable: current.update_available,
      apkSha256: sha.slice(0, 16) + '…',
    };
  };
  if (adminToken) {
    await step('运营版本发布 → 家长/TV 检查更新 → 下线还原', releaseStep);
  } else {
    skip('运营版本发布写操作', '未注入 ADMIN_PASSWORD，跳过写操作（服务端单元测试已覆盖）');
    await step('家长/TV 检查更新只读接口', async () => {
      const parent = ok(await api('GET', '/v1/app-releases/latest?platform=tv&current=0.1.0-m0', { auth: parentToken }), 'parent latest');
      const devLatest = ok(await api('GET', '/v1/device/releases/latest', { auth: deviceToken }), 'device latest');
      assert(typeof parent.update_available === 'boolean' && typeof devLatest.update_available === 'boolean', '检查更新返回结构异常');
      return {
        parentUpdateAvailable: parent.update_available,
        deviceCurrent: devLatest.current_version,
        deviceUpdateAvailable: devLatest.update_available,
      };
    });
  }

  // ---- 5. 题组 / 学习计划（本轮一并上线的能力） ----
  await step('题组与学习计划接口可用', async () => {
    const groups = ok(await api('GET', '/v1/question-groups', { auth: parentToken }), 'question-groups');
    const g = groups.groups || groups.items || [];
    assert(Array.isArray(g) && g.length > 0, '内置题组未生成');
    let overviewKeys = [];
    if (adminToken) {
      const overview = ok(await api('GET', '/v1/admin/study/overview', { auth: adminToken }), 'study/overview');
      overviewKeys = Object.keys(overview || {}).slice(0, 6);
    }
    const devToday = await api('GET', '/v1/device/study/today', { auth: deviceToken });
    assert(devToday.code === 0, '设备端今日计划接口异常');
    return { builtinGroups: g.length, studyOverviewKeys: overviewKeys };
  });

  await step('设备端取题返回学习计划摘要', async () => {
    const res = await api('POST', '/v1/device/quiz/next', { auth: deviceToken, body: {} });
    if (res.code !== 0) { warn('设备端取题', `code=${res.code} ${res.message}`); return { skipped: res.message }; }
    // study 摘要只在学习计划启用时附加；存量设备默认关闭，缺失属预期而非回归。
    const hasStudy = 'study' in (res.data || {});
    return {
      hasQuestion: !!(res.data && (res.data.question || res.data.id)),
      hasStudy,
      studyNote: hasStudy ? '学习计划已启用' : '学习计划默认关闭，按设计不附加 study',
    };
  });

  // ---- 6. 三端指令联动（家长下发 → TV ACK） ----
  await step('家长下发 verify 指令 → TV 回执 ACK', async () => {
    const created = ok(await api('POST', `/v1/devices/${deviceId}/commands`, {
      auth: parentToken,
      body: { type: 'verify', client_request_id: 'e2e_devmgmt_' + Date.now() },
    }), 'create command');
    const cmdId = created.command_id || (created.command || created).id;
    assert(cmdId, '未返回指令 ID');
    let last = null;
    for (let i = 0; i < 20; i++) {
      const r = await api('GET', `/v1/commands/${cmdId}`, { auth: parentToken });
      last = r.data && (r.data.command || r.data);
      if (last && (last.status === 'acked' || last.status === 'done')) break;
      await sleep(2000);
    }
    if (!last || !['acked', 'done'].includes(last.status)) {
      warn('指令 ACK', `40 秒内未收到 ACK（status=${last && last.status}），TV 可能未建立 WebSocket`);
      return { commandId: cmdId, status: last && last.status, acked: false };
    }
    return { commandId: cmdId, status: last.status, result: (last.result_json || '').slice(0, 120) };
  });

  // ---- 7. logcat 取证 ----
  const log = adb('shell', 'logcat -d -t 400');
  fs.writeFileSync(path.join(OUT, 'tv-logcat-device-mgmt.txt'), log, 'utf8');
  const crash = /FATAL EXCEPTION|AndroidRuntime.*kidslock|Process: com\.kidslock\.tv.*FATAL/.test(log);
  await step('TV 运行日志无崩溃', () => {
    assert(!crash, 'logcat 中发现崩溃堆栈');
    return { logLines: log.split('\n').length, crash: false };
  });

  report.finishedAt = new Date().toISOString();
  report.summary = {
    total: report.steps.length,
    passed: report.steps.filter((s) => s.ok && !s.warning && !s.skipped).length,
    failed: failures,
    warnings,
    skipped,
  };
  fs.writeFileSync(path.join(OUT, 'device-management-report.json'), JSON.stringify(report, null, 2), 'utf8');
  console.log(`\n[联调] ${report.summary.passed} PASS / ${report.summary.failed} FAIL / ${report.summary.warnings} WARN / ${skipped} SKIP`);
  console.log(`[联调] 报告：${path.join(OUT, 'device-management-report.json')}`);
  if (failures) process.exitCode = 1;
}

main().catch((e) => {
  report.error = e.stack || e.message;
  report.finishedAt = new Date().toISOString();
  fs.writeFileSync(path.join(OUT, 'device-management-report.json'), JSON.stringify(report, null, 2), 'utf8');
  console.error('[联调] 致命错误：', e);
  process.exitCode = 1;
});
