const { SUBJECTS, GRADES, DIFFICULTIES, PHASES, COMMAND_LABELS } = require('../config.js');

function pad2(n) {
  const value = Number(n) || 0;
  return value < 10 ? '0' + value : String(value);
}

// 倒计时：07:32；超过一小时显示 1:02:03
function clock(seconds) {
  const total = Math.max(0, Math.floor(Number(seconds) || 0));
  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = total % 60;
  return h > 0 ? h + ':' + pad2(m) + ':' + pad2(s) : pad2(m) + ':' + pad2(s);
}

function durationText(seconds) {
  const total = Math.max(0, Math.floor(Number(seconds) || 0));
  if (total < 60) return total + ' 秒';
  const minutes = Math.round(total / 60);
  if (minutes < 60) return minutes + ' 分钟';
  const h = Math.floor(minutes / 60);
  const m = minutes % 60;
  return m > 0 ? h + ' 小时 ' + m + ' 分' : h + ' 小时';
}

function parseTime(value) {
  if (!value) return 0;
  if (value instanceof Date) return value.getTime();
  const time = Date.parse(value);
  return isNaN(time) ? 0 : time;
}

function dateTime(value) {
  const time = parseTime(value);
  if (!time) return '—';
  const d = new Date(time);
  return pad2(d.getMonth() + 1) + '-' + pad2(d.getDate()) + ' ' + pad2(d.getHours()) + ':' + pad2(d.getMinutes());
}

function relativeTime(value) {
  const time = parseTime(value);
  if (!time) return '暂无记录';
  const diff = Date.now() - time;
  if (diff < 0) return dateTime(value);
  if (diff < 60000) return '刚刚';
  if (diff < 3600000) return Math.floor(diff / 60000) + ' 分钟前';
  if (diff < 86400000) return Math.floor(diff / 3600000) + ' 小时前';
  if (diff < 172800000) return '昨天 ' + dateTime(value).slice(6);
  return dateTime(value);
}

// 剩余时间要按 updated_at 推算，避免服务端不推送时数字静止
function remainingSeconds(state) {
  if (!state) return 0;
  const base = Math.max(0, Number(state.remaining_seconds) || 0);
  const updated = parseTime(state.updated_at);
  if (!updated) return base;
  const elapsed = Math.max(0, Math.floor((Date.now() - updated) / 1000));
  return Math.max(0, base - elapsed);
}

function gradeName(value) {
  const hit = GRADES.find(item => item.value === Number(value));
  return hit ? hit.name : '未设置';
}

function subjectName(key) {
  const hit = SUBJECTS.find(item => item.key === key);
  return hit ? hit.name : key || '未分类';
}

function difficultyName(value) {
  const hit = DIFFICULTIES.find(item => item.value === value);
  return hit ? hit.name : '适中';
}

const SERVER_PHASE_MAP = {
  idle: 'locked',
  locked: 'locked',
  unlocked: 'watching',
  verifying: 'verify',
  temp_unlocked: 'watching',
  paused: 'parent_lock',
};

function normalizePhase(phase) {
  if (!phase) return 'locked';
  const key = String(phase);
  return SERVER_PHASE_MAP[key] || (PHASES[key] ? key : 'locked');
}

function phaseInfo(phase, online) {
  if (online === false) return { key: 'offline', label: '离线', tone: 'muted', desc: '显示最后同步时的状态，非实时' };
  const key = normalizePhase(phase);
  const info = PHASES[key] || PHASES.locked;
  return Object.assign({ key }, info);
}

function commandLabel(type) {
  return COMMAND_LABELS[type] || type || '未知指令';
}

function maskOpenid(value) {
  const text = String(value || '');
  if (text.length <= 10) return text || '—';
  return text.slice(0, 6) + '••••' + text.slice(-4);
}

function initials(name) {
  const chars = Array.from(String(name || '').trim());
  return chars.length ? chars[0] : '?';
}

function nowISO(offsetSeconds) {
  return new Date(Date.now() + (Number(offsetSeconds) || 0) * 1000).toISOString().replace(/\.\d{3}Z$/, 'Z');
}

function percent(part, total) {
  if (!total) return 0;
  return Math.min(100, Math.round((part / total) * 100));
}

module.exports = {
  pad2,
  clock,
  durationText,
  dateTime,
  relativeTime,
  remainingSeconds,
  gradeName,
  subjectName,
  difficultyName,
  normalizePhase,
  phaseInfo,
  commandLabel,
  maskOpenid,
  initials,
  nowISO,
  percent,
};
