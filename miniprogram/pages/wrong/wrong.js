const store = require('../../utils/store.js');
const fmt = require('../../utils/format.js');
const { SUBJECTS } = require('../../config.js');

Page({
  data: {
    loading: true,
    error: '',
    notice: '',
    report: null,
    childChips: [],
    subjectChips: [],
    activeChild: '',
    activeSubject: '',
    items: [],
    detail: { visible: false },
  },

  onShow() {
    this.refresh();
  },

  onPullDownRefresh() {
    this.refresh().then(() => wx.stopPullDownRefresh());
  },

  async refresh() {
    this.setData({ loading: true, error: '' });
    try {
      const session = await store.getSession();
      const report = await store.todayReport(this.data.activeChild);
      const childChips = [{ id: '', name: '全部' }].concat((session.children || []).map(item => ({ id: item.id, name: item.name })));
      const subjectChips = [{ key: '', name: '全部科目' }].concat(SUBJECTS.map(item => ({ key: item.key, name: item.name })));
      const items = await store.listWrongQuestions({
        child_id: this.data.activeChild,
        subject: this.data.activeSubject,
      });
      this.setData({
        loading: false,
        notice: store.getLocalDataNotice(),
        report: {
          answer_count: report.answer_count,
          correct_rate: report.correct_rate + '%',
          watched_text: fmt.durationText(report.watched_seconds),
          unlock_count: report.unlock_count,
        },
        childChips: childChips.map(item => Object.assign({}, item, { on: item.id === this.data.activeChild })),
        subjectChips: subjectChips.map(item => Object.assign({}, item, { on: item.key === this.data.activeSubject })),
        items: items.map(item => Object.assign({}, item, {
          tone: item.status === 'mastered' ? 'ok' : item.pinned ? 'warn' : 'danger',
        })),
      });
    } catch (error) {
      this.setData({ loading: false, error: error.message || '加载失败' });
    }
  },

  onChildTap(event) {
    this.setData({ activeChild: event.currentTarget.dataset.id || '' });
    this.refresh();
  },

  onSubjectTap(event) {
    this.setData({ activeSubject: event.currentTarget.dataset.key || '' });
    this.refresh();
  },

  openDetail(event) {
    const id = event.currentTarget.dataset.id;
    const item = this.data.items.find(entry => entry.id === id);
    if (!item) return;
    this.setData({
      detail: {
        visible: true,
        id: item.id,
        stem: item.stem,
        subject_name: item.subject_name,
        grade_name: item.grade_name,
        child_name: item.child_name,
        wrong_count: item.wrong_count,
        correct_streak: item.correct_streak,
        last_wrong_text: item.last_wrong_text,
        next_review_text: item.next_review_text,
        status_label: item.status_label,
        explanation: item.explanation || '这道题还没有写解析',
        options: (item.options || []).map((text, index) => ({
          key: index,
          text,
          correct: index === item.correct_index,
        })),
        pinned: item.pinned,
        status: item.status,
      },
    });
  },

  closeDetail() {
    this.setData({ 'detail.visible': false });
  },

  async onAction(event) {
    const action = event.currentTarget.dataset.action;
    const id = event.currentTarget.dataset.id || (this.data.detail && this.data.detail.id);
    if (!id) return;
    const labels = { pin: '已更新必考状态', mastered: '已标记掌握', archive: '已移出错题本', restore: '已恢复' };
    try {
      await store.updateWrongQuestion(id, action);
      this.setData({ 'detail.visible': false });
      wx.showToast({ title: labels[action] || '已更新', icon: 'success' });
      await this.refresh();
    } catch (error) {
      wx.showToast({ title: error.message || '操作失败', icon: 'none' });
    }
  },
});
