#!/usr/bin/env node
'use strict';

/**
 * 八上内置题库的校验 / 导入工具。
 *
 * 唯一数据源：server/internal/store/questions_g8a.json
 * 服务端通过 go:embed 读同一份文件，启动时按 ID 幂等补题（见 store/seed.go）。
 * 本脚本用于人工复核数据，以及给「已经跑起来、不方便重启」的线上库生成 SQL。
 *
 * 用法：
 *   node tools/import-questions.js                      # 仅校验（默认）
 *   node tools/import-questions.js --sql out/g8a.sql    # 导出 SQLite 幂等导入 SQL
 *   node tools/import-questions.js --payload out/g8a-payload.json  # 导出后台接口请求体（仅单选题）
 *   node tools/import-questions.js --help
 *
 * 注意：后台 /v1/admin/questions 每次 POST 都会生成新 ID，重复导入会产生重复题，
 * 且不幂等；只有 --sql 生成的 INSERT OR IGNORE 是可重复执行的，推荐优先用 SQL。
 */

const fs = require('fs');
const path = require('path');

const ROOT = path.resolve(__dirname, '..');
const BANK_PATH = path.join(ROOT, 'server', 'internal', 'store', 'questions_g8a.json');
const DEVICES_PATH = path.join(ROOT, 'server', 'internal', 'api', 'devices.go');
const MP_CONFIG_PATH = path.join(ROOT, 'miniprogram', 'config.js');
const CURRICULUM_PATH = path.join(ROOT, 'docs', 'curriculum-grade8a.json');

const DIFFICULTIES = new Set(['easy', 'normal', 'hard']);
const TYPES = new Set(['choice', 'judge']);

function readJSON(file) {
  try {
    return JSON.parse(fs.readFileSync(file, 'utf8'));
  } catch (err) {
    throw new Error(`无法读取 ${path.relative(ROOT, file)}：${err.message}`);
  }
}

// 从 Go 源码里的 allowedSubjects map 提取科目 key，避免脚本自己再维护一份白名单。
function serverSubjects() {
  const src = fs.readFileSync(DEVICES_PATH, 'utf8');
  const start = src.indexOf('var allowedSubjects');
  if (start < 0) throw new Error('devices.go 中找不到 allowedSubjects');
  const block = src.slice(start, src.indexOf('}', start) + 1);
  return new Set([...block.matchAll(/"([a-z_]+)"\s*:\s*true/g)].map((m) => m[1]));
}

// 从小程序 config.js 的 SUBJECTS 数组提取科目 key。
function miniProgramSubjects() {
  const src = fs.readFileSync(MP_CONFIG_PATH, 'utf8');
  const start = src.indexOf('const SUBJECTS');
  if (start < 0) throw new Error('config.js 中找不到 SUBJECTS');
  const block = src.slice(start, src.indexOf('];', start) + 2);
  return new Set([...block.matchAll(/key:\s*'([a-z_]+)'/g)].map((m) => m[1]));
}

function check(bank) {
  const errors = [];
  const questions = bank.questions || [];
  if (!questions.length) errors.push('题库为空');
  if (bank.grade !== 8) errors.push(`题库顶层 grade 必须为 8（初二），当前 ${bank.grade}`);

  const allowed = serverSubjects();
  const mp = miniProgramSubjects();
  const curriculum = new Set(readJSON(CURRICULUM_PATH).subjects.map((s) => s.key));
  const ids = new Set();
  const perSubject = new Map();
  const perDifficulty = new Map();
  const perType = new Map();
  const answerPositions = new Map();

  for (const [i, q] of questions.entries()) {
    const at = `第 ${i + 1} 题 ${q.id || '(无 ID)'}`;
    if (!q.id || !/^q_g8a_[a-z]+_\d{2}$/.test(q.id)) errors.push(`${at}：ID 格式不符合 q_g8a_科目_序号`);
    if (ids.has(q.id)) errors.push(`${at}：ID 重复`);
    ids.add(q.id);

    if (!allowed.has(q.subject)) errors.push(`${at}：科目 ${q.subject} 不在服务端 allowedSubjects 白名单`);
    if (!mp.has(q.subject)) errors.push(`${at}：科目 ${q.subject} 未在小程序 config.js SUBJECTS 中登记`);
    if (!curriculum.has(q.subject)) errors.push(`${at}：科目 ${q.subject} 在知识点大纲中不存在`);
    if (q.grade !== bank.grade) errors.push(`${at}：八上题目 grade 必须与题库顶层一致（初二 = 8），当前 ${q.grade}`);
    if (!TYPES.has(q.type)) errors.push(`${at}：题型 ${q.type} 不支持`);
    if (!DIFFICULTIES.has(q.difficulty)) errors.push(`${at}：难度 ${q.difficulty} 不合法`);

    const len = (s) => [...String(s || '')].length;
    if (len(q.stem) < 1 || len(q.stem) > 200) errors.push(`${at}：题干长度 ${len(q.stem)} 超出 1-200`);
    if (len(q.explanation) > 500) errors.push(`${at}：解析长度 ${len(q.explanation)} 超过 500`);
    if (!String(q.explanation || '').startsWith('【八上·')) errors.push(`${at}：解析缺少【八上·科目·章节】出处标注`);
    if (!q.chapter || !q.topic) errors.push(`${at}：缺少 chapter / topic 知识点映射`);

    const options = q.options || [];
    if (options.length < 2 || options.length > 6) errors.push(`${at}：选项数 ${options.length} 超出 2-6`);
    for (const opt of options) {
      if (len(opt) < 1 || len(opt) > 80) errors.push(`${at}：选项「${opt}」长度超出 1-80`);
    }
    if (new Set(options).size !== options.length) errors.push(`${at}：存在重复选项`);
    if (!Number.isInteger(q.correct_index) || q.correct_index < 0 || q.correct_index >= options.length) {
      errors.push(`${at}：correct_index=${q.correct_index} 越界`);
    }
    if (q.type === 'judge' && !(options.length === 2 && options[0] === '正确' && options[1] === '错误')) {
      errors.push(`${at}：判断题选项必须为「正确 / 错误」`);
    }
    perSubject.set(q.subject, (perSubject.get(q.subject) || 0) + 1);
    perDifficulty.set(q.difficulty, (perDifficulty.get(q.difficulty) || 0) + 1);
    perType.set(q.type, (perType.get(q.type) || 0) + 1);
    answerPositions.set(q.correct_index, (answerPositions.get(q.correct_index) || 0) + 1);
  }

  return { errors, perSubject, perDifficulty, perType, answerPositions, allowed, mp, curriculum };
}

function sqlString(value) {
  return `'${String(value).replace(/'/g, "''")}'`;
}

function toSQL(bank) {
  const questions = bank.questions;
  const lines = [
    '-- 由 tools/import-questions.js 自动生成，请勿手工编辑。',
    '-- 数据源：server/internal/store/questions_g8a.json（八年级上册 · 2026 秋新版教材）',
    '-- 幂等：按题目 ID 使用 INSERT OR IGNORE，重复执行不会新增或覆盖已有题目；',
    '--       末尾的年级迁移只命中旧值 grade=7 的内置题，重复执行无副作用。',
    '-- 用法：先备份数据库，再执行 sqlite3 <数据库文件> < 本文件',
    '-- 前置：目标库需已由新版服务启动过一次（补出 chapter/topic/stars 列与题组、学习计划相关表）。',
    'BEGIN;',
  ];
  for (const q of questions) {
    const values = [
      sqlString(q.id),
      sqlString(q.subject),
      q.grade,
      sqlString(q.type),
      sqlString(q.stem),
      sqlString(JSON.stringify(q.options)),
      sqlString(JSON.stringify({ correct_index: q.correct_index })),
      sqlString(q.explanation),
      sqlString(q.difficulty),
      sqlString(q.chapter || ''),
      sqlString(q.topic || ''),
      q.difficulty === 'easy' ? 2 : q.difficulty === 'hard' ? 4 : 3,
      sqlString('active'),
      sqlString('builtin'),
      "strftime('%Y-%m-%dT%H:%M:%SZ','now')",
    ].join(', ');
    lines.push(
      'INSERT OR IGNORE INTO questions (id, subject, grade, type, stem, options_json, answer_json, explanation, difficulty, chapter, topic, stars, status, source, created_at)',
      `VALUES (${values});`,
    );
  }
  // 已存在的老库行没有章节字段，补写后才能按章节自动成组；只补空值，不覆盖人工编辑。
  // 目标库需先由新版服务启动过一次以补齐 chapter/topic 列（migrate 的 ensureColumns）。
  lines.push('-- 章节补写：题组按「科目 + 章节」自动组建，老库行缺章节时在此补齐。');
  for (const q of questions) {
    if (!q.chapter && !q.topic) continue;
    lines.push(
      `UPDATE questions SET chapter = ${sqlString(q.chapter || '')}, topic = ${sqlString(q.topic || '')} ` +
      `WHERE id = ${sqlString(q.id)} AND source = 'builtin' AND chapter = '';`,
    );
  }
  // 老库补列后的内置题 stars 落在默认 3；按难度补写到 2/4，家长改过的星级不动。
  lines.push('-- 星级补写：按难度给内置题标 2/3/4 星，供差异化时长奖励使用。');
  for (const q of questions) {
    const stars = q.difficulty === 'easy' ? 2 : q.difficulty === 'hard' ? 4 : 3;
    if (stars === 3) continue;
    lines.push(
      `UPDATE questions SET stars = ${stars} WHERE id = ${sqlString(q.id)} AND source = 'builtin' AND stars = 3;`,
    );
  }
  // 旧版把初中统一记作 grade=7，八上题也挂在 7；拆分年级后校正到题库顶层 grade（初二 = 8）。
  // 只改 source='builtin' 的八上题且 grade 仍是旧值，不动题干/选项/状态，也不会碰家长自定义题。
  lines.push(
    `-- 年级迁移：旧版「初中 = 7」→ 初二 = ${bank.grade}`,
    `UPDATE questions SET grade = ${bank.grade} WHERE id LIKE 'q_g8a_%' AND source = 'builtin' AND grade = 7;`,
  );
  lines.push('COMMIT;', '');
  return lines.join('\n');
}

function toPayload(questions) {
  // 后台接口只接受 choice，且非幂等：判断题走 SQL 导入。
  return questions
    .filter((q) => q.type === 'choice')
    .map((q) => ({
      subject: q.subject,
      grade: q.grade,
      type: q.type,
      stem: q.stem,
      options: q.options,
      correct_index: q.correct_index,
      explanation: q.explanation,
      difficulty: q.difficulty,
      status: 'active',
    }));
}

function main() {
  const argv = process.argv.slice(2);
  if (argv.includes('--help') || argv.includes('-h')) {
    console.log(`八上内置题库校验 / 导入工具
数据源：server/internal/store/questions_g8a.json

  node tools/import-questions.js                          仅校验（默认）
  node tools/import-questions.js --sql out/g8a.sql        导出 SQLite 幂等导入 SQL
  node tools/import-questions.js --payload out/g8a.json   导出后台接口请求体（仅单选题）
  node tools/import-questions.js --help                   显示本说明

推荐的三种录入方式：
  1. 本地 / 自部署：重启服务端，SeedBuiltin 会自动按 ID 补齐缺失内置题。
  2. 线上库不便重启：用 --sql 生成脚本，备份后 sqlite3 导入，重复执行安全。
  3. 后台逐题新建：用 --payload，但接口非幂等且只支持单选题，不推荐批量使用。

年级体系：0 幼儿 / 1-6 小学 / 7 初一 / 8 初二 / 9 初三。
      八上题库挂 grade=8；导入 SQL 会把旧库里 grade=7 的八上内置题幂等校正为 8。

注意：已有设备的 device_configs.subjects 是持久化的旧值（4 科），
      需在家长端「内容设置」重新勾选新增科目，八上题才会进入出题候选集；
      孩子档案年级也要选「初二」（旧版笼统的「初中」=7 现在显示为初一）。`);
    return;
  }

  const bank = readJSON(BANK_PATH);
  const { errors, perSubject, perDifficulty, perType, answerPositions, allowed, mp, curriculum } = check(bank);

  const fmt = (m) => [...m.entries()]
    .sort((a, b) => String(a[0]).localeCompare(String(b[0]), 'en', { numeric: true }))
    .map(([k, n]) => `${k}=${n}`)
    .join('  ');
  console.log(`题库：${bank.questions.length} 题 / ${perSubject.size} 科`);
  console.log(`科目分布：${fmt(perSubject)}`);
  console.log(`难度分布：${fmt(perDifficulty)}    题型分布：${fmt(perType)}`);
  console.log(`正确选项位置：${fmt(answerPositions)}（应尽量均衡，避免答案集中在同一选项）`);
  console.log(`科目一致性：服务端 ${allowed.size} 科 / 小程序 ${mp.size} 科 / 大纲 ${curriculum.size} 科`);
  if (bank.batches) {
    for (const b of bank.batches) console.log(`批次：${b.id} · ${b.count} 题 · ${b.subjects}`);
  }

  if (errors.length) {
    console.error(`\n校验失败，共 ${errors.length} 项：`);
    errors.forEach((e) => console.error('  - ' + e));
    process.exitCode = 1;
    return;
  }
  console.log('校验：全部通过');

  const writeOut = (flag, content, label) => {
    const idx = argv.indexOf(flag);
    if (idx < 0) return;
    const target = argv[idx + 1];
    if (!target || target.startsWith('--')) {
      console.error(`${flag} 需要跟一个输出文件路径`);
      process.exitCode = 1;
      return;
    }
    const full = path.resolve(ROOT, target);
    fs.mkdirSync(path.dirname(full), { recursive: true });
    fs.writeFileSync(full, content, 'utf8');
    console.log(`已生成${label}：${path.relative(ROOT, full)}`);
  };

  writeOut('--sql', toSQL(bank), ' SQLite 导入脚本');
  const payload = toPayload(bank.questions);
  writeOut('--payload', JSON.stringify(payload, null, 2) + '\n', ` 后台接口请求体（${payload.length} 道单选题；判断题请用 --sql）`);

  if (!argv.includes('--sql') && !argv.includes('--payload')) {
    console.log('\n仅校验模式。需要导入时加 --sql <输出路径>，或重启服务端由 SeedBuiltin 自动补齐。');
  }
}

try {
  main();
} catch (err) {
  console.error(err.message);
  process.exitCode = 1;
}
