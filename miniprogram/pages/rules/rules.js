const store = require('../../utils/store.js');
const { UNLOCK_MINUTES, DAILY_LIMITS, SHOW_TIMER, DIFFICULTIES, DEFAULT_CONFIG } = require('../../config.js');

function chips(values, current, suffix) {
  return values.map(item => ({
    value: item.value,
    label: item.label + (suffix || ''),
    on: item.value === current,
  }));
}

Page({
  data: {
    id: '',
    loading: true,
    saving: false,
    error: '',
    config: null,
    unlockChips: [],
    dailyChips: [],
    timerChips: [],
    requiredChips: [],
    difficultyChips: [],
    masteryChips: [],
    penaltyChips: [],
    switches: [],
    scheduleEnabled: false,
    scheduleStart: '17:00',
    scheduleEnd: '20:00',
  },

  onLoad(options) {
    this.setData({ id: options.id || '' });
  },

  onShow() {
    this.refresh();
  },

  async refresh() {
    if (!this.data.id) {
      this.setData({ loading: false, error: '缺少设备 ID' });
      return;
    }
    this.setData({ loading: true, error: '' });
    try {
      const config = Object.assign({}, DEFAULT_CONFIG, await store.getConfig(this.data.id));
      const penalty = config.penalty || { enabled: true, minutes_per_wrong: 2, min_minutes: 2 };
      this.setData({
        loading: false,
        config,
        unlockChips: UNLOCK_MINUTES.map(value => ({ value, label: value + ' 分钟', on: value === config.unlock_minutes })),
        dailyChips: chips(DAILY_LIMITS, config.daily_limit_minutes),
        timerChips: chips(SHOW_TIMER, config.show_timer),
        requiredChips: [0, 1, 2].map(value => ({ value, label: (value + 1) + ' 题', on: value === (config.required_correct || 0) })),
        difficultyChips: chips(DIFFICULTIES.map(item => ({ value: item.value, label: item.name })), config.difficulty || 'normal'),
        masteryChips: [1, 2, 3].map(value => ({ value, label: value + ' 次', on: value === (config.mastery_threshold || 2) })),
        penaltyChips: [0, 1, 2, 3].map(value => ({ value, label: '-' + value + ' 分', on: value === (penalty.minutes_per_wrong || 0) })),
        switches: [
          { key: 'show_explanation', label: '答错展示正确答案与解析', checked: !!config.show_explanation },
          { key: 'wrong_review', label: '错题自动回流', checked: !!config.wrong_review },
          { key: 'cooldown', label: '连错 3 次「再想想」冷静期', checked: !!config.cooldown },
          { key: 'wrong_reduction', label: '乱按保护：累计错误折减时长', checked: !!config.wrong_reduction },
        ],
        scheduleEnabled: !!config.schedule_enabled,
        scheduleStart: config.schedule_start || '17:00',
        scheduleEnd: config.schedule_end || '20:00',
      });
    } catch (error) {
      this.setData({ loading: false, error: error.message || '加载失败' });
    }
  },

  onChipTap(event) {
    const field = event.currentTarget.dataset.field;
    const value = event.currentTarget.dataset.value;
    const keyMap = {
      unlock: 'unlockChips',
      daily: 'dailyChips',
      timer: 'timerChips',
      required: 'requiredChips',
      difficulty: 'difficultyChips',
      mastery: 'masteryChips',
      penalty: 'penaltyChips',
    };
    const key = keyMap[field];
    if (!key) return;
    const list = this.data[key].map(item => Object.assign({}, item, { on: item.value === value }));
    this.setData({ [key]: list });
  },

  onSwitch(event) {
    const key = event.currentTarget.dataset.key;
    const checked = event.detail.value;
    const switches = this.data.switches.map(item => item.key === key ? Object.assign({}, item, { checked }) : item);
    this.setData({ switches });
  },

  onScheduleToggle(event) {
    this.setData({ scheduleEnabled: event.detail.value });
  },

  onScheduleStart(event) {
    this.setData({ scheduleStart: event.detail.value });
  },

  onScheduleEnd(event) {
    this.setData({ scheduleEnd: event.detail.value });
  },

  selected(list) {
    const hit = list.find(item => item.on);
    return hit ? hit.value : list.length ? list[0].value : 0;
  },

  async save() {
    const switches = {};
    this.data.switches.forEach(item => { switches[item.key] = item.checked; });
    const patch = {
      unlock_minutes: this.selected(this.data.unlockChips),
      daily_limit_minutes: this.selected(this.data.dailyChips),
      show_timer: this.selected(this.data.timerChips),
      required_correct: this.selected(this.data.requiredChips),
      difficulty: this.selected(this.data.difficultyChips),
      mastery_threshold: this.selected(this.data.masteryChips),
      show_explanation: switches.show_explanation,
      wrong_review: switches.wrong_review,
      cooldown: switches.cooldown,
      wrong_reduction: switches.wrong_reduction,
      penalty: {
        enabled: switches.wrong_reduction,
        minutes_per_wrong: this.selected(this.data.penaltyChips),
        min_minutes: 2,
      },
      schedule_enabled: this.data.scheduleEnabled,
      schedule_start: this.data.scheduleStart,
      schedule_end: this.data.scheduleEnd,
    };
    // 乐观锁：带上打开页面时读到的版本，避免两位家长同时修改时静默覆盖。
    const expectedVersion = this.data.config && this.data.config.version;
    this.setData({ saving: true, error: '' });
    try {
      await store.updateConfig(this.data.id, patch, expectedVersion);
      wx.showToast({ title: '已保存', icon: 'success' });
      await this.refresh();
      this.setData({ saving: false });
    } catch (error) {
      if (error.code === 'CONFLICT') {
        // 服务端已拒绝写入，这里刷新成最新版本让用户重新确认，不假装保存成功。
        await this.refresh();
        wx.showModal({
          title: '规则已被更新',
          content: '另一位家长刚修改过规则，已为你刷新到最新版本，请确认后再保存。',
          showCancel: false,
        });
        this.setData({ saving: false, error: '' });
        return;
      }
      this.setData({ saving: false, error: error.message || '保存失败' });
    }
  },
});
