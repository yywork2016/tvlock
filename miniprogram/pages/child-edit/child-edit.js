const store = require('../../utils/store.js');
const { GRADES } = require('../../config.js');

const AVATARS = ['🧒', '👧', '👦', '🐻', '🐰', '🐼'];

Page({
  data: {
    id: '',
    loading: true,
    saving: false,
    error: '',
    name: '',
    gradeIndex: 3,
    gradeNames: GRADES.map(item => item.name),
    avatarChips: [],
    avatar: '🧒',
  },

  onLoad(options) {
    this.setData({ id: options.id || '' });
  },

  async onShow() {
    await this.load();
  },

  async load() {
    this.setData({ loading: true, error: '' });
    try {
      const session = await store.getSession();
      const child = (session.children || []).find(item => item.id === this.data.id) || null;
      const grade = child ? Number(child.grade) : 3;
      const avatar = child ? child.avatar || '🧒' : '🧒';
      this.setData({
        loading: false,
        name: child ? child.name : '',
        gradeIndex: Math.max(0, GRADES.findIndex(item => item.value === grade)),
        avatar,
        avatarChips: AVATARS.map(item => ({ value: item, on: item === avatar })),
      });
    } catch (error) {
      this.setData({ loading: false, error: error.message || '加载失败' });
    }
  },

  onNameInput(event) {
    this.setData({ name: event.detail.value });
  },

  onGradeChange(event) {
    this.setData({ gradeIndex: Number(event.detail.value) });
  },

  onAvatarTap(event) {
    const value = event.currentTarget.dataset.value;
    this.setData({
      avatar: value,
      avatarChips: this.data.avatarChips.map(item => Object.assign({}, item, { on: item.value === value })),
    });
  },

  async save() {
    this.setData({ saving: true, error: '' });
    try {
      await store.saveChild({
        id: this.data.id,
        name: this.data.name,
        grade: GRADES[this.data.gradeIndex].value,
        avatar: this.data.avatar,
      });
      wx.showToast({ title: '已保存', icon: 'success' });
      setTimeout(() => wx.navigateBack(), 600);
    } catch (error) {
      this.setData({ saving: false, error: error.message || '保存失败' });
    }
  },

  remove() {
    wx.showModal({
      title: '删除孩子档案？',
      content: '该孩子的错题本与观看记录会一并移除，且无法恢复。',
      confirmText: '删除',
      confirmColor: '#e14b42',
      success: async res => {
        if (!res.confirm) return;
        try {
          await store.removeChild(this.data.id);
          wx.showToast({ title: '已删除', icon: 'success' });
          setTimeout(() => wx.navigateBack(), 600);
        } catch (error) {
          wx.showToast({ title: error.message || '删除失败', icon: 'none' });
        }
      },
    });
  },
});
