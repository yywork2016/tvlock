'use strict';
/**
 * 小程序「设备管理」数据层与真实服务端的契约联调。
 *
 * 不依赖微信开发者工具：在 Node 里模拟 wx.request / wx.getStorageSync，
 * 直接加载 miniprogram/utils/api.js，验证新增的 4 个方法与 normalizeDevice
 * 能正确处理线上真实响应。用于 IDE 自动化不可用时的数据层回归。
 *
 * 用法：node tools/e2e/check-miniprogram-device-api.js [--base-url=URL]
 */
const fs = require('fs');
const path = require('path');

const OUT = path.join(__dirname, 'out');
fs.mkdirSync(OUT, { recursive: true });
const argv = process.argv.slice(2);
const base = (argv.find((a) => a.startsWith('--base-url=')) || '').slice(11) || 'http://127.0.0.1:8080';
const BASE = base.replace(/\/+$/, '');
const OPENID = 'wxdev_e2e_tvlock_01';

const report = { startedAt: new Date().toISOString(), base: BASE, steps: [], summary: null };
let token = '';
let failures = 0;

function assert(cond, msg) { if (!cond) throw new Error(msg); }
async function step(name, fn) {
  try {
    const detail = await fn();
    report.steps.push({ name, ok: true, detail });
    console.log(`PASS  ${name}  ${JSON.stringify(detail).slice(0, 240)}`);
    return detail;
  } catch (e) {
    failures++;
    report.steps.push({ name, ok: false, error: e.message });
    console.log(`FAIL  ${name}  ${e.message}`);
    return null;
  }
}

// ---- 模拟微信运行时 ----
global.wx = {
  getStorageSync(key) {
    if (key === 'kl_connection') return { baseUrl: BASE };
    if (key === 'kl_token') return token;
    return '';
  },
  setStorageSync() {},
  removeStorageSync() {},
  request({ url, method = 'GET', data = {}, header = {}, success, fail }) {
    let target = url;
    const verb = method.toUpperCase();
    if (verb === 'GET' && data && Object.keys(data).length) {
      target += (target.includes('?') ? '&' : '?') + new URLSearchParams(data).toString();
    }
    fetch(target, {
      method: verb,
      headers: header,
      body: verb === 'GET' ? undefined : JSON.stringify(data || {}),
    })
      .then(async (r) => ({ statusCode: r.status, data: await r.json().catch(() => ({})) }))
      .then(success)
      .catch((e) => fail(e));
  },
};

async function main() {
  console.log(`[小程序契约] ${BASE}\n`);
  const loginRes = await fetch(`${BASE}/v1/auth/dev-login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ openid: OPENID, nickname: 'E2E联调' }),
  });
  const login = await loginRes.json();
  assert(login.code === 0 && login.data.access_token, 'dev-login 失败');
  token = login.data.access_token;
  console.log('[小程序契约] 家长身份就绪\n');

  const api = require(path.join(__dirname, '..', '..', 'miniprogram', 'utils', 'api.js'));
  let deviceId = '';

  await step('getDevices 归一化新档案字段', async () => {
    const list = await api.getDevices();
    assert(Array.isArray(list) && list.length > 0, '设备列表为空');
    const d = list[0];
    deviceId = d.id;
    assert(d.app_version === '0.2.0', `app_version=${d.app_version}`);
    assert(d.android_version && d.client_id, '缺少系统版本或客户端标识');
    assert(d.profile && typeof d.profile === 'object', '缺少 profile');
    return { id: d.id.slice(0, 8) + '…', name: d.name, app_version: d.app_version, android_version: d.android_version, hasProfile: true };
  });

  await step('getDevice 详情带健康档案', async () => {
    const d = await api.getDevice(deviceId);
    assert(d.id === deviceId, '详情 ID 不一致');
    assert(d.profile !== null, '详情缺少 profile');
    return { app_version: d.app_version, sdk_int: d.sdk_int, profileKeys: Object.keys(d.profile || {}) };
  });

  await step('deviceHealth 返回 TV 能力快照', async () => {
    const h = await api.deviceHealth(deviceId);
    const p = (h.health && h.health.permissions) || {};
    assert(Object.keys(p).length >= 5, `能力项不足：${JSON.stringify(p)}`);
    assert(h.health.app_version === '0.2.0', '上报版本不符');
    return { reported_at: h.health.reported_at, permissionKeys: Object.keys(p), stale: !!h.health_stale };
  });

  await step('deviceUsage 返回 7 天记录', async () => {
    const items = await api.deviceUsage(deviceId, 7);
    assert(Array.isArray(items) && items.length === 7, `期望 7 天，实际 ${items.length}`);
    return { days: items.length, last: items[items.length - 1] };
  });

  await step('latestRelease 归一化检查更新结果', async () => {
    const r = await api.latestRelease('0.1.0-m0');
    assert(typeof r.update_available === 'boolean', '缺少 update_available');
    return { update_available: r.update_available, latest: r.latest ? r.latest.version : null };
  });

  await step('updateDeviceProfile 写入并还原', async () => {
    const original = (await api.getDevice(deviceId)).name;
    const changed = await api.updateDeviceProfile(deviceId, { name: '联调临时', note: '契约测试' });
    assert((changed.profile || {}).note === '契约测试', '备注未写入');
    const restored = await api.updateDeviceProfile(deviceId, { name: original, note: '' });
    assert(restored.device.name === original, '原名未恢复');
    return { renamed: changed.device.name, restored: restored.device.name };
  });

  await step('getConfig 贯通学习/题组配置', async () => {
    const c = await api.getConfig(deviceId);
    assert(c && typeof c === 'object', '配置读取失败');
    return { keys: Object.keys(c).slice(0, 12), hasStudyPlan: 'study_plan' in c };
  });

  report.finishedAt = new Date().toISOString();
  report.summary = { total: report.steps.length, passed: report.steps.length - failures, failed: failures };
  fs.writeFileSync(path.join(OUT, 'miniprogram-device-api-report.json'), JSON.stringify(report, null, 2), 'utf8');
  console.log(`\n[小程序契约] ${report.summary.passed} PASS / ${report.summary.failed} FAIL`);
  console.log(`[小程序契约] 报告：${path.join(OUT, 'miniprogram-device-api-report.json')}`);
  if (failures) process.exitCode = 1;
}

main().catch((e) => {
  report.error = e.stack || e.message;
  report.finishedAt = new Date().toISOString();
  fs.writeFileSync(path.join(OUT, 'miniprogram-device-api-report.json'), JSON.stringify(report, null, 2), 'utf8');
  console.error('[小程序契约] 致命错误：', e);
  process.exitCode = 1;
});
