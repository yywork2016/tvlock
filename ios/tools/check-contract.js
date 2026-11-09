#!/usr/bin/env node
/**
 * 原生端契约自检：在 Windows 上就能跑，用真实接口逐个验证 Swift 模型依赖的字段。
 *
 * 为什么需要它：这台机器没有 Xcode，写出来的 Swift 只能到 Mac 上才发现解码失败。
 * 这里把 App 会发的每个请求原样打一遍，按「模型字段 → 服务端 JSON 路径」逐条断言。
 *
 * 用法：node ios/tools/check-contract.js [--base=http://127.0.0.1:8080]
 * 只读为主；唯一写操作是把设备备注写成原值（幂等，不改数据）。
 */
'use strict';

const BASE = (process.argv.find((a) => a.startsWith('--base=')) || '').split('=')[1] || 'http://127.0.0.1:8080';
const OPENID = (process.argv.find((a) => a.startsWith('--openid=')) || '').split('=')[1] || 'wxdev_e2e_tvlock_01';

let pass = 0;
const failures = [];

function ok(name, detail) {
  pass += 1;
  console.log(`PASS  ${name}${detail ? '  ' + detail : ''}`);
}

function bad(name, message) {
  failures.push({ name, message });
  console.log(`FAIL  ${name}  ${message}`);
}

async function call(method, path, { token, body, query } = {}) {
  const url = new URL(BASE.replace(/\/$/, '') + path);
  if (query) for (const [k, v] of Object.entries(query)) url.searchParams.set(k, v);
  const headers = { 'Content-Type': 'application/json' };
  if (token) headers.Authorization = `Bearer ${token}`;
  const res = await fetch(url, { method, headers, body: body ? JSON.stringify(body) : undefined });
  const json = await res.json().catch(() => ({}));
  return { status: res.status, code: json.code, message: json.message, data: json.data };
}

function has(root, path, label) {
  const value = path.split('.').reduce((acc, key) => (acc == null ? undefined : acc[key]), root);
  if (value === undefined) {
    bad(label, `缺少字段 ${path}`);
    return undefined;
  }
  return value;
}

function hasType(root, path, expected, label) {
  const value = has(root, path, label);
  if (value === undefined) return;
  const actual = Array.isArray(value) ? 'array' : typeof value;
  if (actual !== expected) bad(label, `${path} 期望 ${expected}，实际 ${actual}`);
}

(async () => {
  console.log(`[contract] 目标 ${BASE}\n`);

  // 0. 未带令牌必须是 40101，App 靠它判断要重新登录
  const anon = await call('GET', '/v1/devices');
  if (anon.code === 40101) ok('未登录 → 40101');
  else bad('未登录 → 40101', `实际 code=${anon.code} status=${anon.status}`);

  // 1. 登录
  const login = await call('POST', '/v1/auth/dev-login', { body: { openid: OPENID, nickname: 'iOS自检' } });
  const token = login.data && login.data.access_token;
  if (login.code === 0 && token) ok('POST /v1/auth/dev-login', `family=${login.data.family && login.data.family.name}`);
  else {
    bad('POST /v1/auth/dev-login', `code=${login.code} ${login.message}`);
    process.exit(1);
  }
  hasType(login.data, 'family.name', 'string', '登录响应');
  hasType(login.data, 'children', 'array', '登录响应');
  hasType(login.data, 'user.id', 'string', '登录响应');

  // 2. 设备列表（首页卡片）
  const list = await call('GET', '/v1/devices', { token });
  if (list.code !== 0) { bad('GET /v1/devices', list.message); process.exit(1); }
  const items = list.data.items;
  if (!Array.isArray(items) || items.length === 0) { bad('GET /v1/devices', '没有设备，首页会是空态'); process.exit(1); }
  ok('GET /v1/devices', `${items.length} 台设备`);
  const first = items[0];
  for (const path of ['device.id', 'device.client_id', 'device.status']) has(first, path, '设备列表项');
  has(first, 'online', '设备列表项');
  if (!('state' in first)) bad('设备列表项', '缺少 state（首页剩余时间要它）');
  if (!('config' in first)) bad('设备列表项', '缺少 config（规则摘要要它）');
  hasType(first, 'device.created_at', 'string', '设备列表项');

  const deviceID = first.device.id;

  // 3. 设备详情
  const detail = await call('GET', `/v1/devices/${deviceID}`, { token });
  if (detail.code !== 0) bad('GET /v1/devices/:id', detail.message);
  else {
    ok('GET /v1/devices/:id');
    for (const path of ['device.id', 'config.unlock_minutes', 'config.daily_limit_minutes', 'config.required_correct', 'config.version']) {
      has(detail.data, path, '设备详情');
    }
    if (!('children' in detail.data)) bad('设备详情', '缺少 children（切换孩子要它）');

    // 答题解锁时段：iOS 的 DeviceConfig 直接吃这三个字段
    const cfg = detail.data.config || {};
    hasType(cfg, 'schedule_enabled', 'boolean', '设备详情');
    hasType(cfg, 'schedule_start', 'string', '设备详情');
    hasType(cfg, 'schedule_end', 'string', '设备详情');
    if (typeof cfg.schedule_start === 'string' && !/^\d{2}:\d{2}$/.test(cfg.schedule_start)) {
      bad('时段字段', `schedule_start 不是 HH:MM：${cfg.schedule_start}`);
    }
    if (typeof cfg.schedule_end === 'string' && !/^\d{2}:\d{2}$/.test(cfg.schedule_end)) {
      bad('时段字段', `schedule_end 不是 HH:MM：${cfg.schedule_end}`);
    }
    ok('时段字段齐全', `enabled=${cfg.schedule_enabled} ${cfg.schedule_start}-${cfg.schedule_end}`);
  }

  // 4. 管控能力
  const health = await call('GET', `/v1/devices/${deviceID}/health`, { token });
  if (health.code !== 0) bad('GET /v1/devices/:id/health', health.message);
  else {
    ok('GET /v1/devices/:id/health', `health_at=${health.data.health_at || '(空)'}`);
    if (!('note' in health.data)) bad('健康快照', '缺少 note');
    const perms = health.data.health && health.data.health.permissions;
    if (!perms) bad('健康快照', '缺少 health.permissions（能力清单要它）');
    else {
      const required = ['overlay', 'accessibility', 'usage_access', 'notifications',
        'battery_optimization_exempt', 'device_admin', 'foreground_service'];
      const missing = required.filter((k) => !(k in perms));
      if (missing.length) bad('能力清单', `缺少键 ${missing.join(',')}`);
      else ok('能力清单 7 项齐全', `accessibility=${perms.accessibility} usage=${perms.usage_access}`);
    }
  }

  // 5. 近 7 天用量
  const usage = await call('GET', `/v1/devices/${deviceID}/usage`, { token, query: { days: '7' } });
  if (usage.code !== 0) bad('GET /v1/devices/:id/usage', usage.message);
  else if (!Array.isArray(usage.data.items) || usage.data.items.length !== 7) {
    bad('近 7 天用量', `期望 7 天，实际 ${usage.data.items && usage.data.items.length}`);
  } else {
    ok('GET /v1/devices/:id/usage', `${usage.data.items.length} 天`);
    for (const path of ['date', 'sessions', 'watched_seconds']) has(usage.data.items[0], path, '用量项');
  }

  // 6. 版本检查
  const release = await call('GET', '/v1/app-releases/latest', {
    token,
    query: { platform: 'tv', current: '0.2.0' },
  });
  if (release.code !== 0) bad('GET /v1/app-releases/latest', release.message);
  else {
    ok('GET /v1/app-releases/latest', `version=${release.data.version} update=${release.data.update_available}`);
    if (!('update_available' in release.data)) bad('版本视图', '缺少 update_available');
    if (!('current_version' in release.data)) bad('版本视图', '缺少 current_version');
  }

  // 7. 学习计划
  const childID = (login.data.children && login.data.children[0] && login.data.children[0].id) || '';
  const study = await call('GET', '/v1/study/today', { token, query: childID ? { child_id: childID } : {} });
  if (study.code !== 0) bad('GET /v1/study/today', study.message);
  else {
    // 真实结构是 { today, plan, config_version }，Swift 侧用 StudyViewPayload 承接
    const today = study.data.today;
    if (!today) bad('学习计划', '缺少 today 包装');
    ok('GET /v1/study/today', `enabled=${today && today.enabled} groups=${today && today.day && today.day.groups_target}`);
    for (const path of ['date', 'enabled', 'groups_remaining', 'practice_pending', 'practice_gate', 'review_due', 'reward_ready', 'reward_minutes', 'daily_limit_hit']) {
      has(today, path, '学习计划');
    }
    for (const path of ['day.groups_target', 'day.groups_done', 'day.questions_answered', 'day.questions_correct', 'day.reward_minutes']) {
      has(today, path, '学习计划');
    }
    has(study.data, 'plan.mode', '学习计划配置');
    has(study.data, 'plan.daily_groups', '学习计划配置');
  }

  // 8. 错题本
  const wrong = await call('GET', '/v1/wrong-questions', { token });
  if (wrong.code !== 0) bad('GET /v1/wrong-questions', wrong.message);
  else {
    ok('GET /v1/wrong-questions', `${wrong.data.items.length} 题`);
    if (wrong.data.items.length > 0) {
      for (const path of ['id', 'stem', 'subject', 'grade', 'options', 'correct_index', 'wrong_count', 'pinned', 'status']) {
        has(wrong.data.items[0], path, '错题项');
      }
    }
  }

  // 9. 今日报告
  const report = await call('GET', '/v1/reports/today', { token });
  if (report.code !== 0) bad('GET /v1/reports/today', report.message);
  else {
    ok('GET /v1/reports/today');
    for (const path of ['answer_count', 'correct_count', 'correct_rate', 'watched_seconds', 'unlock_count']) {
      has(report.data, path, '今日报告');
    }
  }

  // 10. 家庭与 PIN
  const family = await call('GET', '/v1/family', { token });
  if (family.code !== 0) bad('GET /v1/family', family.message);
  else {
    ok('GET /v1/family', family.data.family && family.data.family.name);
    has(family.data, 'family.name', '家庭');
    hasType(family.data, 'children', 'array', '家庭');
  }
  const pin = await call('GET', '/v1/family/pin', { token });
  if (pin.code !== 0) bad('GET /v1/family/pin', pin.message);
  else {
    ok('GET /v1/family/pin', `enabled=${pin.data.enabled}`);
    has(pin.data, 'enabled', 'PIN');
  }

  // 11. 写接口：备注写成原值（幂等），验证 PATCH 契约与权限
  const currentNote = (health.data && health.data.note) || '';
  const patch = await call('PATCH', `/v1/devices/${deviceID}`, { token, body: { note: currentNote } });
  if (patch.code === 0) ok('PATCH /v1/devices/:id', '备注幂等写回成功');
  else bad('PATCH /v1/devices/:id', patch.message);

  // 12. 答题解锁时段：iOS 的保存就是 PUT config，只带三个时段字段 + expected_version。
  //     这里用原值写回（幂等），既验证字段契约，也不改这台电视的真实规则。
  const fresh = await call('GET', `/v1/devices/${deviceID}/config`, { token });
  if (fresh.code !== 0) bad('GET /v1/devices/:id/config', fresh.message);
  else {
    const base = fresh.data;
    const saved = await call('PUT', `/v1/devices/${deviceID}/config`, {
      token,
      body: {
        schedule_enabled: base.schedule_enabled,
        schedule_start: base.schedule_start,
        schedule_end: base.schedule_end,
        expected_version: base.version,
      },
    });
    if (saved.code === 0) {
      const got = saved.data;
      const same = got.schedule_enabled === base.schedule_enabled
        && got.schedule_start === base.schedule_start
        && got.schedule_end === base.schedule_end;
      if (same) {
        ok('PUT /v1/devices/:id/config（时段原值写回）',
          `${got.schedule_start}-${got.schedule_end} enabled=${got.schedule_enabled} v${base.version}->v${got.version}`);
      } else {
        bad('PUT /v1/devices/:id/config（时段原值写回）', `回读不一致：${JSON.stringify(got)}`);
      }
    } else {
      bad('PUT /v1/devices/:id/config（时段原值写回）', `${saved.code} ${saved.message}`);
    }

    // 乐观锁：另一位家长刚改过配置时，iOS 会收到 40901 并提示刷新，不能静默覆盖。
    const stale = await call('PUT', `/v1/devices/${deviceID}/config`, {
      token,
      body: { schedule_enabled: base.schedule_enabled, expected_version: base.version - 1 },
    });
    if (stale.code === 40901) ok('时段保存的乐观锁', '过期 expected_version 被拒绝（40901）');
    else bad('时段保存的乐观锁', `期望 40901，实际 ${stale.code} ${stale.message}`);

    // 格式校验：非法时间必须被拒，且校验在落库之前，不会污染现有配置。
    const invalid = await call('PUT', `/v1/devices/${deviceID}/config`, {
      token,
      body: { schedule_start: '25:00' },
    });
    if (invalid.code === 40001) ok('时段格式校验', '25:00 被拒绝（40001）');
    else bad('时段格式校验', `期望 40001，实际 ${invalid.code} ${invalid.message}`);
  }

  // 13. 指令路由存在且校验生效（用非法 type，不真的操作电视）
  const command = await call('POST', `/v1/devices/${deviceID}/commands`, {
    token,
    body: { type: '__contract_check__', payload: {}, client_request_id: 'contract-check' },
  });
  if (command.code === 40001) ok('POST /v1/devices/:id/commands', '非法 type 被拒绝（路由与校验正常）');
  else bad('POST /v1/devices/:id/commands', `期望 40001，实际 ${command.code} ${command.message}`);

  console.log(`\n[contract] ${pass} PASS / ${failures.length} FAIL`);
  if (failures.length) {
    for (const item of failures) console.log(`  - ${item.name}: ${item.message}`);
    process.exit(1);
  }
})().catch((error) => {
  console.error('[contract] 运行失败:', error.message);
  process.exit(1);
});
