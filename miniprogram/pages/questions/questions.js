const store = require('../../utils/store.js');
const fmt = require('../../utils/format.js');
const { SUBJECTS } = require('../../config.js');

Page({
  data: {
    source: 'custom',
    loading: true,
    error: '',
    subjectChips: [],
    activeSubject: '',
    items: [],
    total: 0,
    hasMore: false,
    loadingMore: false,
    detail: { visible: false },
  },

  PAGE_SIZE: 20,

  onLoad(options) {
    this.setData({ source: options.source === 'builtin' ? 'builtin' : 'custom' });
  },

  onShow() {
    this.refresh();
  },

  // 题库规模按方案是 2000+ 题，滚动到底继续取下一页。
  onReachBottom() {
    if (!this.data.hasMore || this.data.loadingMore || this.data.loading) return;
    this.loadPage(this.data.page + 1);
  },

  async refresh() {
    this.setData({ loading: true, error: '' });
    const chips = [{ key: '', name: '全部科目' }].concat(SUBJECTS.map(item => ({ key: item.key, name: item.name })));
    this.setData({
      subjectChips: chips.map(item => Object.assign({}, item, { on: item.key === this.data.activeSubject })),
    });
    await this.loadPage(1);
  },

  page: 0,

  async loadPage(page) {
    const append = page > 1;
    this.setData(append ? { loadingMore: true } : { loading: true, error: '' });
    try {
      const result = await store.listQuestions({
        source: this.data.source,
        subject: this.data.activeSubject,
        page,
        page_size: this.PAGE_SIZE,
      });
      const mapped = result.items.map(item => ({
        id: item.id,
        stem: item.stem,
        source: item.source,
        subject_name: fmt.subjectName(item.subject),
        grade_name: fmt.gradeName(item.grade),
        difficulty_name: fmt.difficultyName(item.difficulty),
        type_label: item.type === 'judge' ? '判断' : '单选',
        status: item.status,
        status_label: item.status === 'active' ? '已启用' : '已停用',
        options: item.options || [],
        correct_index: item.correct_index,
        explanation: item.explanation || '暂无解析',
      }));
      this.setData({
        loading: false,
        loadingMore: false,
        page: result.page,
        total: result.total,
        hasMore: result.has_more,
        items: append ? this.data.items.concat(mapped) : mapped,
      });
    } catch (error) {
      this.setData({ loading: false, loadingMore: false, error: error.message || '加载失败' });
    }
  },

  switchSource(event) {
    this.setData({ source: event.currentTarget.dataset.source, activeSubject: '' });
    this.refresh();
  },

  onSubjectTap(event) {
    this.setData({ activeSubject: event.currentTarget.dataset.key || '' });
    this.refresh();
  },

  openDetail(event) {
    const item = this.data.items.find(entry => entry.id === event.currentTarget.dataset.id);
    if (!item) return;
    this.setData({
      detail: {
        visible: true,
        id: item.id,
        stem: item.stem,
        subject_name: item.subject_name,
        grade_name: item.grade_name,
        difficulty_name: item.difficulty_name,
        type_label: item.type_label,
        explanation: item.explanation,
        options: item.options.map((text, index) => ({ key: index, text, correct: index === item.correct_index })),
      },
    });
  },

  closeDetail() {
    this.setData({ 'detail.visible': false });
  },

  goEdit(event) {
    const id = event.currentTarget.dataset.id || '';
    wx.navigateTo({ url: '/pages/question-edit/question-edit' + (id ? '?id=' + id : '') });
  },

  async toggle(event) {
    const id = event.currentTarget.dataset.id;
    try {
      await store.toggleQuestion(id);
      wx.showToast({ title: '已更新', icon: 'success' });
      await this.refresh();
    } catch (error) {
      wx.showToast({ title: error.message || '操作失败', icon: 'none' });
    }
  },

  remove(event) {
    const id = event.currentTarget.dataset.id;
    wx.showModal({
      title: '删除这道题？',
      content: '删除后不再进入出题候选集，已产生的答题记录仍保留。',
      confirmText: '删除',
      confirmColor: '#e14b42',
      success: async res => {
        if (!res.confirm) return;
        try {
          await store.removeQuestion(id);
          wx.showToast({ title: '已删除', icon: 'success' });
          await this.refresh();
        } catch (error) {
          wx.showToast({ title: error.message || '删除失败', icon: 'none' });
        }
      },
    });
  },
});
