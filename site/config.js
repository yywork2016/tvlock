/*
 * 站点配置：备案通过后只改这个文件，不必改 HTML。
 * 留空的字段页面会显示「办理中 / 待放入」，绝不展示假的备案号或假二维码。
 */
window.SITE_CONFIG = {
  // 必须与腾讯云备案表单里的「网站服务名称」完全一致（title 与 H1 也用它）
  siteName: '家庭设备工具使用说明',
  productName: '家庭电视管控助手',
  baseUrl: 'https://tvlock.cn',

  // 电视端二维码内容：指向安装说明页，而不是 APK 直链。
  // 手机扫码的人需要看到「怎么装到电视上」，不是把安装包下载到手机里。
  tvGuideUrl: 'https://tvlock.cn/tv/',
  tvShortUrl: 'tvlock.cn/tv',

  // 家长端：微信小程序码图片，从微信后台下载后放到 assets/wxapp-code.png。
  // 留空时显示占位框。不要用普通二维码编码网址——小程序没有公开 URL。
  wxappCode: '',

  apk: {
    ready: false, // release 签名包发布后改为 true
    url: '/download/kidlock-tv-release.apk',
    version: '0.1.0',
    size: '待发布',
    sha256: '发布后填写'
  },

  // 备案通过后填入；留空显示「办理中」
  icp: '',
  police: '',
  contact: '',
  updated: '2026-11-06'
};
