/*
 * 站点脚本：把 config.js 的值渲染进页面，并生成电视端二维码。
 * 纯浏览器脚本，无构建、无外链、无网络请求；file:// 直接打开也能预览。
 */
(function () {
  'use strict';

  var cfg = window.SITE_CONFIG || {};

  function fill(name, value) {
    var nodes = document.querySelectorAll('[data-' + name + ']');
    for (var i = 0; i < nodes.length; i++) nodes[i].textContent = value;
  }

  function placeholder(holder, label, hint) {
    box(holder, label, hint, false);
  }

  function box(holder, label, hint, round) {
    holder.innerHTML = '';
    var wrap = document.createElement('div');
    wrap.className = 'qr-placeholder' + (round ? ' qr-placeholder--round' : '');
    var mark = document.createElement('div');
    mark.className = 'qr-placeholder__mark';
    var title = document.createElement('span');
    title.textContent = label;
    var small = document.createElement('small');
    small.textContent = hint;
    wrap.appendChild(mark);
    wrap.appendChild(title);
    wrap.appendChild(small);
    holder.appendChild(wrap);
  }

  // ---- 基础文案 ----
  if (cfg.siteName) {
    document.title = (document.body && document.body.classList.contains('tv'))
      ? cfg.siteName + ' · 电视端安装说明'
      : cfg.siteName;
  }
  fill('site-name', cfg.siteName || '家庭设备工具使用说明');
  fill('product-name', cfg.productName || '');
  fill('tv-short', cfg.tvShortUrl || 'tvlock.cn/tv');
  fill('version', (cfg.apk && cfg.apk.version) || '—');
  fill('updated', cfg.updated || '');
  fill('year', String(new Date().getFullYear()));

  // ---- 电视端二维码：由 qrcode.js 本地生成 SVG，改 URL 不必重做图片 ----
  var tvQr = document.getElementById('tvQr');
  if (tvQr) {
    if (window.qrcode && cfg.tvGuideUrl) {
      try {
        var qr = window.qrcode(0, 'M'); // 0 = 自动选版本，M 级纠错
        qr.addData(cfg.tvGuideUrl);
        qr.make();
        tvQr.innerHTML = qr.createSvgTag(4, 2);
        tvQr.classList.add('qr--ready');
      } catch (err) {
        placeholder(tvQr, '二维码生成失败', '请检查 assets/qrcode.js');
      }
    } else {
      placeholder(tvQr, '二维码待启用', '请检查 config.js 的 tvGuideUrl');
    }
  }

  // ---- 家长端小程序码：只能用微信后台生成的小程序码图片 ----
  var wxQr = document.getElementById('wxQr');
  if (wxQr) {
    if (cfg.wxappCode) {
      var img = document.createElement('img');
      img.alt = '家长端小程序码';
      img.src = cfg.wxappCode;
      img.onerror = function () {
        box(wxQr, '小程序码图片未找到', '请确认 assets/wxapp-code.png 已上传', true);
      };
      wxQr.appendChild(img);
      wxQr.classList.add('qr--ready');
    } else {
      box(wxQr, '小程序码待放入', '微信后台生成后放入 assets/wxapp-code.png', true);
    }
  }

  // ---- 安装包：未发布时按钮置灰，不给出 404 链接 ----
  var apk = cfg.apk || {};
  var link = document.querySelector('[data-apk-link]');
  if (link) {
    if (apk.ready && apk.url) {
      link.setAttribute('href', apk.url);
      link.textContent = '获取安装包 v' + (apk.version || '');
      link.classList.remove('btn--disabled');
      link.removeAttribute('aria-disabled');
    } else {
      link.removeAttribute('href');
      link.setAttribute('aria-disabled', 'true');
      link.classList.add('btn--disabled');
      link.textContent = '安装包待发布';
    }
  }
  fill('apk-meta', '版本 ' + (apk.version || '—') + ' · 大小 ' + (apk.size || '待发布') + ' · SHA256 ' + (apk.sha256 || '待填写'));

  // 安装包发布后自动隐藏占位提示，不必手工删 HTML
  if (apk.ready) {
    var pre = document.querySelectorAll('[data-prelaunch]');
    for (var j = 0; j < pre.length; j++) pre[j].hidden = true;
  }

  // ---- 页脚备案信息：本项目不开展备案，未填写时整行隐藏 ----
  var icpLink = document.querySelector('[data-icp-link]');
  if (icpLink) {
    if (cfg.icp) {
      fill('icp', cfg.icp);
    } else if (icpLink.parentNode) {
      icpLink.parentNode.hidden = true;
    }
  }
  var policeLink = document.querySelector('[data-police-link]');
  if (policeLink) {
    if (cfg.police) {
      fill('police', cfg.police);
    } else if (policeLink.parentNode) {
      policeLink.parentNode.hidden = true;
    }
  }
  var contactLink = document.querySelector('[data-contact-link]');
  if (contactLink) {
    if (cfg.contact) {
      fill('contact', cfg.contact);
      contactLink.setAttribute('href', 'mailto:' + cfg.contact);
    } else {
      contactLink.removeAttribute('href');
      fill('contact', '联系邮箱待补充');
    }
  }
})();
