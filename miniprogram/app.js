const store = require('./utils/store.js');

App({
  globalData: {
    appName: '先答后看',
    version: '0.1.0',
  },

  onLaunch() {
    store.init();
  },

  onError(error) {
    console.error('[先答后看] 未捕获异常', error);
  },
});
