const store = require('../../utils/store.js');
const { SUBJECTS, GRADES, DIFFICULTIES } = require('../../config.js');

Page({
  data: {
    id: '',
    loading: true,
    saving: false,
    error: '',
    subjectNames: SUBJECTS.map(item => item.name),
    gradeNames: GRADES.map(item => item.name),
    subjectIndex: 0,
    gradeIndex: 3,
    difficultyChips: [],
    typeChips: [],
    optionRows: [],
    stem: '',
    explanation: '',
    correctIndex: 0,
    status: 'active',
    createdAt: '',
    avatarChips: [],
  },

  onLoad(options) {
    this.setData({ id: options.id || '' });
  },

  async onShow() {
    await this.loadForm();
  },

  async loadForm() {
    this.setData({ loading: true, error: '' });
    try {
      let question = null;
      if (this.data.id) {
        const list = await store.listQuestions({ source: 'custom' });
        question = list.find(item => item.id === this.data.id) || null;
        if (!question) {
          this.setData({ loading: false, error: '题目不存在或已被删除' });
          return;
        }
      }
      const subject = question ? question.subject : 'math';
      const grade = question ? question.grade : 3;
      const type = question ? question.type : 'choice';
      const difficulty = question ? question.difficulty || 'normal' : 'normal';
      const options = question ? question.options.slice() : ['', '', '', ''];
      const subjectIndex = Math.max(0, SUBJECTS.findIndex(item => item.key === subject));
      const gradeIndex = Math.max(0, GRADES.findIndex(item => item.value === grade));
      this.setData({
        loading: false,
        subjectIndex,
        gradeIndex,
        stem: question ? question.stem : '',
        explanation: question ? question.explanation || '' : '',
        correctIndex: question ? question.correct_index : 0,
        status: question ? question.status : 'active',
        createdAt: question ? question.created_at || '' : '',
        typeChips: [
          { value: 'choice', label: '单选题', on: type === 'choice' },
          { value: 'judge', label: '判断题', on: type === 'judge' },
        ],
        difficultyChips: DIFFICULTIES.map(item => Object.assign({}, item, { on: item.value === difficulty })),
        optionRows: this.buildOptionRows(type, options, question ? question.correct_index : 0),
      });
    } catch (error) {
      this.setData({ loading: false, error: error.message || '加载失败' });
    }
  },

  buildOptionRows(type, options, correctIndex) {
    const fixed = type === 'judge' ? ['正确', '错误'] : options;
    const length = type === 'judge' ? 2 : 4;
    const rows = [];
    for (let index = 0; index < length; index += 1) {
      rows.push({
        index,
        letter: String.fromCharCode(65 + index),
        text: type === 'judge' ? fixed[index] : (options[index] || ''),
        correct: index === correctIndex,
        locked: type === 'judge',
      });
    }
    return rows;
  },

  onSubjectChange(event) {
    this.setData({ subjectIndex: Number(event.detail.value) });
  },

  onGradeChange(event) {
    this.setData({ gradeIndex: Number(event.detail.value) });
  },

  onTypeTap(event) {
    const type = event.currentTarget.dataset.value;
    const current = this.data.optionRows.map(item => item.text);
    this.setData({
      typeChips: this.data.typeChips.map(item => Object.assign({}, item, { on: item.value === type })),
      optionRows: this.buildOptionRows(type, current, type === 'judge' && this.data.correctIndex > 1 ? 0 : this.data.correctIndex),
      correctIndex: type === 'judge' && this.data.correctIndex > 1 ? 0 : this.data.correctIndex,
    });
  },

  onDifficultyTap(event) {
    const value = event.currentTarget.dataset.value;
    this.setData({ difficultyChips: this.data.difficultyChips.map(item => Object.assign({}, item, { on: item.value === value })) });
  },

  onStemInput(event) {
    this.setData({ stem: event.detail.value });
  },

  onExplanationInput(event) {
    this.setData({ explanation: event.detail.value });
  },

  onOptionInput(event) {
    const index = Number(event.currentTarget.dataset.index);
    const rows = this.data.optionRows.slice();
    rows[index] = Object.assign({}, rows[index], { text: event.detail.value });
    this.setData({ optionRows: rows });
  },

  chooseAnswer(event) {
    const index = Number(event.currentTarget.dataset.index);
    this.setData({
      correctIndex: index,
      optionRows: this.data.optionRows.map(item => Object.assign({}, item, { correct: item.index === index })),
    });
  },

  async save() {
    const type = this.data.typeChips.find(item => item.on);
    const difficulty = this.data.difficultyChips.find(item => item.on);

    // 空选项会被剔除，correct_index 必须跟着重排。
    // 否则「A 空 / B 正确 / C 空」会保存成 options=[B] 但 correct_index=1，
    // 出题时正确答案指向不存在的项。
    const options = [];
    let correctIndex = -1;
    this.data.optionRows.forEach(row => {
      const text = String(row.text).trim();
      if (!text) return;
      if (row.index === this.data.correctIndex) correctIndex = options.length;
      options.push(text);
    });

    const stem = String(this.data.stem || '').trim();
    if (!stem) {
      this.setData({ error: '请填写题干' });
      return;
    }
    if (options.length < 2) {
      this.setData({ error: '至少填写 2 个选项' });
      return;
    }
    if (correctIndex < 0) {
      this.setData({ error: '请选择一个非空的正确答案' });
      return;
    }

    const payload = {
      id: this.data.id || '',
      subject: SUBJECTS[this.data.subjectIndex].key,
      grade: GRADES[this.data.gradeIndex].value,
      type: type ? type.value : 'choice',
      stem,
      options,
      correct_index: correctIndex,
      explanation: this.data.explanation,
      difficulty: difficulty ? difficulty.value : 'normal',
      status: this.data.status,
      created_at: this.data.createdAt || '',
    };
    this.setData({ saving: true, error: '' });
    try {
      await store.saveQuestion(payload);
      wx.showToast({ title: '已保存', icon: 'success' });
      setTimeout(() => wx.navigateBack(), 600);
    } catch (error) {
      this.setData({ saving: false, error: error.message || '保存失败' });
    }
  },

  remove() {
    wx.showModal({
      title: '删除这道题？',
      content: '删除后不再进入出题候选集。',
      confirmText: '删除',
      confirmColor: '#e14b42',
      success: async res => {
        if (!res.confirm) return;
        try {
          await store.removeQuestion(this.data.id);
          wx.showToast({ title: '已删除', icon: 'success' });
          setTimeout(() => wx.navigateBack(), 600);
        } catch (error) {
          wx.showToast({ title: error.message || '删除失败', icon: 'none' });
        }
      },
    });
  },
});
