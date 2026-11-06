const store = require('./utils/store.js');
const privacy = require('./utils/privacy.js');

App({
  globalData: {
    appName: '家庭电视管控助手',
    version: '0.1.0',
    privacyReady: null,
    openSubscription: false,
  },

  onLaunch() {
    store.init();
    // 启动即同步隐私授权状态；结果保存在 globalData 供页面按需等待。
    this.globalData.privacyReady = privacy.ensurePrivacy();
  },

  onError(error) {
    console.error('[家庭电视管控助手] 未捕获异常', error);
  },
});
