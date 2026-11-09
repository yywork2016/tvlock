// 「家庭电视管控助手」家长掌控端 · 业务常量
// 科目 key 与 server/internal/api/devices.go 的 allowedSubjects 保持一致。
// 前 4 项为小学题库科目，后 6 项为 2026 秋新版八上（初二）新增科目；
// 内置题按 grade 过滤，小学孩子不会抽到初中题，所以默认全量启用是安全的。
// 年级取值全链路统一：0 = 幼儿，1-6 = 小学，7 = 初一，8 = 初二，9 = 初三。

const SUBJECTS = [
  { key: 'math', name: '数学', emoji: '🔢' },
  { key: 'pinyin', name: '拼音', emoji: '🔤' },
  { key: 'english', name: '英语', emoji: '🔠' },
  { key: 'poetry', name: '古诗', emoji: '📜' },
  { key: 'chinese', name: '语文', emoji: '📖' },
  { key: 'physics', name: '物理', emoji: '🔭' },
  { key: 'ethics', name: '道德与法治', emoji: '⚖️' },
  { key: 'history', name: '历史', emoji: '🏛️' },
  { key: 'geography', name: '地理', emoji: '🗺️' },
  { key: 'biology', name: '生物', emoji: '🧬' },
];

const GRADES = [
  { value: 0, name: '幼儿' },
  { value: 1, name: '一年级' },
  { value: 2, name: '二年级' },
  { value: 3, name: '三年级' },
  { value: 4, name: '四年级' },
  { value: 5, name: '五年级' },
  { value: 6, name: '六年级' },
  { value: 7, name: '初一' },
  { value: 8, name: '初二' },
  { value: 9, name: '初三' },
];

const DIFFICULTIES = [
  { value: 'easy', name: '简单' },
  { value: 'normal', name: '适中' },
  { value: 'hard', name: '挑战' },
];

const UNLOCK_MINUTES = [5, 10, 15, 20, 30];

const DAILY_LIMITS = [
  { value: 0, label: '不限' },
  { value: 60, label: '60 分钟' },
  { value: 90, label: '90 分钟' },
  { value: 120, label: '120 分钟' },
];

const SHOW_TIMER = [
  { value: 'always', label: '始终显示' },
  { value: 'final60', label: '最后 1 分钟' },
  { value: 'hidden', label: '不显示' },
];

const TEMP_MINUTES = [5, 10, 15];

// 订阅入口总开关。个人主体小程序在备案 / 认证 / 工具类目 / 虚拟支付开通 /
// 道具与发货推送配置完成前，页面不得出现价格、套餐与购买引导（备案描述须与截图一致）。
// 后台全部就绪后改回 true 即可恢复，无需改动页面代码。
const SUBSCRIPTION_ENABLED = false;

const PHASES = {
  locked: { label: '等待答题', tone: 'warn', desc: '电视已锁屏，等孩子答对一题' },
  quiz: { label: '答题中', tone: 'warn', desc: '孩子正在作答' },
  watching: { label: '观看中', tone: 'ok', desc: '倒计时进行中' },
  parent_lock: { label: '家长锁定', tone: 'danger', desc: '已暂停，需家长解除' },
  verify: { label: '验证中', tone: 'warn', desc: '已插入一道验证题' },
  offline: { label: '离线', tone: 'muted', desc: '电视当前不在线' },
  today_done: { label: '今日结束', tone: 'danger', desc: '已达到每日时长上限' },
  unbound: { label: '未绑定', tone: 'muted', desc: '等待扫码配对' },
  unavailable: { label: '不可用', tone: 'muted', desc: '设备停用或题目不足' },
};

const COMMAND_LABELS = {
  lock: '立即锁定',
  release_parent_lock: '解除家长锁定',
  verify: '发起验证',
  temp_unlock: '临时解锁',
  end_temp_unlock: '提前结束',
  switch_child: '切换孩子',
  capture: '远程抓拍',
};

const DEFAULT_CONFIG = {
  unlock_minutes: 10,
  daily_limit_minutes: 60,
  subjects: ['math', 'pinyin', 'english', 'poetry', 'chinese', 'physics', 'ethics', 'history', 'geography', 'biology'],
  show_timer: 'always',
  show_explanation: true,
  wrong_review: true,
  cooldown: true,
  required_correct: 0,
  wrong_reduction: true,
  mastery_threshold: 2,
  offline_rules: { duration_scale: 0.5, max_rounds_per_day: 3 },
  penalty: { enabled: true, minutes_per_wrong: 2, min_minutes: 2 },
  difficulty: 'normal',
  // 答题解锁时段：只在 start~end 之间要求答题解锁，其余时间电视静默不设防。
  // 默认关闭（＝全天要求答题），家长打开后默认 17:00-20:00。
  schedule_enabled: false,
  schedule_start: '17:00',
  schedule_end: '20:00',
  // 题组模式：空串表示按年级/科目自由抽题；非空表示只从指定题组出题。
  question_group_id: '',
  group_size: 5,
  pass_ratio: 0.6,
  version: 1,
  updated_at: '',
};

module.exports = {
  SUBJECTS,
  GRADES,
  DIFFICULTIES,
  UNLOCK_MINUTES,
  DAILY_LIMITS,
  SHOW_TIMER,
  TEMP_MINUTES,
  SUBSCRIPTION_ENABLED,
  PHASES,
  COMMAND_LABELS,
  DEFAULT_CONFIG,
};
