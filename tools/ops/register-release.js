#!/usr/bin/env node
/**
 * 一次性运维脚本：在测试服务器登记 TV 0.2.0 版本发布。
 *
 * 为什么是脚本而不是 curl：管理员口令只从 project_memory.md 读取，
 * 不出现在命令行、不写进日志、也不回显。
 *
 * 用法：node tools/ops/register-release.js [--dry-run]
 */
'use strict';

const fs = require('fs');
const path = require('path');

const BASE = process.env.KIDSLOCK_BASE || 'http://127.0.0.1:8080';
const DRY = process.argv.includes('--dry-run');

function readAdminCreds() {
  // 优先用环境变量（CI/临时注入），否则从 project_memory.md 里读反引号包裹的两段。
  if (process.env.KIDSLOCK_ADMIN_USER && process.env.KIDSLOCK_ADMIN_PASSWORD) {
    return { username: process.env.KIDSLOCK_ADMIN_USER, password: process.env.KIDSLOCK_ADMIN_PASSWORD };
  }
  const file = path.resolve(__dirname, '../../project_memory.md');
  if (!fs.existsSync(file)) throw new Error('找不到 project_memory.md');
  const text = fs.readFileSync(file, 'utf8');
  const line = text.split(/\r?\n/).find((l) => l.includes('管理员账号'));
  if (!line) throw new Error('project_memory.md 中没有「管理员账号」条目');
  // 形如：- 管理员账号：`admin` / `口令`（12 小时，失败 5 次/15 分钟锁定）
  // 只取反引号里的内容，避免把括号里的限流说明当成口令。
  const quoted = [...line.matchAll(/`([^`]+)`/g)].map((m) => m[1]);
  if (quoted.length < 2) throw new Error('管理员账号条目格式无法解析（应有两段反引号内容）');
  return { username: quoted[0], password: quoted[1] };
}

async function api(method, p, body, token) {
  const headers = { 'Content-Type': 'application/json' };
  if (token) headers.Authorization = 'Bearer ' + token;
  const res = await fetch(BASE + p, {
    method,
    headers,
    body: body ? JSON.stringify(body) : undefined,
  });
  const json = await res.json().catch(() => ({}));
  if (json.code !== 0) {
    throw new Error(`${method} ${p} -> ${res.status} code=${json.code} ${json.message || ''}`);
  }
  return json.data;
}

const RELEASE = {
  platform: 'tv',
  version: '0.2.0',
  version_code: 2,
  notes:
    '设备管理增强：电视端随心跳上报 7 项管控能力（悬浮窗/无障碍/使用情况/通知/电池优化/设备管理员/自启动）；家长端支持设备改名与备注、7 天使用记录、连接诊断与版本检查。',
  force_update: false,
  // 下载直链必须是 HTTPS；tvlock.cn 尚未解析、服务器也还没证书，
  // 因此先登记版本与更新说明，直链留空（家长端会自动隐藏「复制安装包地址」按钮）。
  download_url: '',
  sha256: '4d8aac0b5a4d28e760348fbb4f4c8f09e1413a3e355d1b2910cf703cfa286f78',
  min_sdk: 24,
  status: 'published',
};

async function main() {
  const creds = readAdminCreds();
  console.log(`[ops] 目标 ${BASE}，管理员 ${creds.username}（口令已从文件读取，不回显）`);

  const login = await api('POST', '/v1/admin/login', { username: creds.username, password: creds.password });
  console.log('[ops] 运营登录成功');

  const before = await api('GET', '/v1/admin/app-releases', null, login.access_token);
  const list = before.releases || before.items || [];
  console.log(`[ops] 现有发布记录 ${list.length} 条`);
  const dup = list.find((r) => r.platform === 'tv' && r.version === RELEASE.version && r.status !== 'retired');
  if (dup) {
    console.log(`[ops] 已存在 ${RELEASE.version}（${dup.id}，状态 ${dup.status}），跳过创建`);
  } else if (DRY) {
    console.log('[ops] --dry-run：将要创建', JSON.stringify(RELEASE, null, 2));
    return;
  } else {
    const created = await api('POST', '/v1/admin/app-releases', RELEASE, login.access_token);
    console.log(`[ops] 已创建发布记录 ${created.id} version=${created.version} code=${created.version_code}`);
  }

  if (DRY) return;

  const after = await api('GET', '/v1/admin/app-releases', null, login.access_token);
  const rows = after.releases || after.items || [];
  for (const r of rows) {
    console.log(`[ops] - ${r.platform} ${r.version} code=${r.version_code} status=${r.status} url=${r.download_url || '(空)'}`);
  }

  const latest = await api('GET', '/v1/app-releases/latest?platform=tv&current=0.1.0-m0', null, await parentToken());
  console.log('[ops] 家长端视角（当前 0.1.0-m0）:', JSON.stringify(latest.release || latest, null, 2));
}

// 家长端接口需要家长令牌；用已存在的联调家庭（固定 openid）换取，不新建脏数据。
async function parentToken() {
  const dev = await api('POST', '/v1/auth/dev-login', {
    openid: process.env.KIDSLOCK_E2E_OPENID || 'wxdev_e2e_tvlock_01',
    nickname: 'E2E联调',
  });
  return dev.access_token;
}

main().catch((err) => {
  console.error('[ops] 失败:', err.message);
  process.exit(1);
});
