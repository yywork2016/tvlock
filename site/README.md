# 静态说明页

> 注：本项目现已全部开源、免费使用，**不再开展备案与认证**。下文涉及备案流程、服务名称与备案号的段落是早期方案的历史记录，仅作存档；页面本身不再展示备案相关状态。

面向用户下载与功能说明的**静态首页**，无构建、无框架、无外部 CDN / 字体 / 统计脚本，直接丢到 Nginx 根目录即可运行；本地双击 `index.html` 也能预览。

## 一、页面为什么这样做

站点名称为「家庭设备工具使用说明」，页面保持**说明文档**的样子，而不是产品官网：H1 与 `<title>` 都用站点名称，「家庭电视管控助手」只在正文里作为工具名称出现；没有营销大图、价格、会员、立即开通、客服招商，也没有评论区。

两个二维码放在「二、获取与安装」章节里，是「说明」的一部分，页面主体仍是功能说明、安装步骤、使用说明、版本记录、隐私政策。这样名称与页面内容一致，也不会被看成经营性产品站或软件下载站。

## 二、两个二维码的不同做法（关键）

| | 电视端 | 家长端（微信小程序） |
|---|---|---|
| 形态 | 普通二维码，由页面本地生成 SVG | **微信小程序码**（圆形、中间可带图标） |
| 内容 / 来源 | `config.js` 的 `tvGuideUrl`，默认 `https://tvlock.cn/tv/` | 图片文件 `assets/wxapp-code.png`，从微信公众平台下载 |
| 为什么 | 手机扫码的人要看到「怎么装到电视上」，不是把 APK 下到手机里 | 小程序没有公开 URL，普通网址二维码扫不开；若用「扫普通链接二维码打开小程序」还需 MP 后台配规则 + 校验文件，多此一举 |
| 待办 | 备案通过、域名解析后自动可用 | 需要真实 AppID + 小程序发布正式版，再从 MP 后台生成 |

电视端二维码由 `assets/qrcode.js`（Kazuhiko Arase 的 qrcode-generator，MIT，已内置）在浏览器本地生成，改 URL 只需改 `config.js`，不用重新做图。家长端小程序码无法本地生成，缺文件时页面显示占位框，不会出现破图。

**当前阻塞**：`miniprogram/project.config.json` 里仍是 `touristappid`（游客模式），小程序码暂时无法生成；TV 端仓库里只有 `app-debug.apk`（debug 包），不能对外发布，需要 release 签名包。

## 三、目录

```
site/
├─ index.html              首页（备案名 H1、两个二维码、说明、版本、隐私）
├─ tv/index.html           电视端安装说明页（大字号、遥控器焦点、/tv/ 短址）
├─ config.js               ★ 所有可变内容：名称、二维码 URL、安装包、备案号、邮箱
├─ assets/
│  ├─ site.css             样式（含电视大屏适配）
│  ├─ site.js              渲染配置 + 生成电视二维码 + 占位处理
│  ├─ qrcode.js           内置二维码生成库（MIT）
│  └─ wxapp-code.png       小程序码（待从 MP 后台下载放入）
├─ download/               release APK 放这里（不入库）
├─ nginx.conf.example      Nginx 反代示例
└─ README.md
```

## 四、上线替换清单（全部在 `config.js`，不用改 HTML）

1. `icp` / `police`：备案号、公安联网备案号（本项目不开展备案，留空时页脚整行自动隐藏，**不会显示假号**；若自行办理后填入则显示）。
2. `contact`：联系邮箱。
3. `wxappCode`：改为 `'assets/wxapp-code.png'`，并把小程序码图片放进 `assets/`。
4. `apk.ready` 改为 `true`，填 `url` / `version` / `size` / `sha256`；把 release 包放进 `download/`。
   - `sha256` 获取：`sha256sum kidlock-tv-release.apk`
   - `ready` 打开后，页面自动启用下载按钮并隐藏发布前的占位提示。
5. `baseUrl` / `tvGuideUrl` / `tvShortUrl`：若最终域名或路径有变，三处一起改。

## 五、部署顺序

1. **备案期间不要解析域名**，也不要改线上服务。当前 `/` 在 Go 里是 302 → `/admin/`，线上保持不动。
2. 备案通过 → 域名加 A 记录 → 申请腾讯云免费 SSL 证书。
3. **改 Go 监听端口**：目前 `kidslock-api` 监听 `*:80`，Nginx 要占 80/443。把 `/etc/kidslock/kidslock.env` 的 `KIDSLOCK_ADDR` 改为 `127.0.0.1:8080`，`sudo systemctl restart kidslock`，确认 `curl 127.0.0.1:8080/healthz` 正常。
4. 把 `site/` 同步到 `/var/www/tvlock-site/`，按 `nginx.conf.example` 配置站点（`/` 走静态，`/v1/`、`/admin`、`/healthz` 反代到 8080，**WebSocket 需要 Upgrade 头**：家长端 `/v1/ws/parent`、设备端 `/v1/ws/device`）。
5. 微信 MP 后台配置合法域名：request `https://tvlock.cn`、socket `wss://tvlock.cn`。
6. 改代码里的服务地址并重新打包 TV：
   - `miniprogram/utils/store.js:14`
   - `miniprogram/pages/settings/settings.js:61`
   - `tv/app/build.gradle.kts:16`（`SERVER_BASE_URL`）
7. 上线后按《个人网站备案承诺书》在主页底部标明备案号并链接 `beian.miit.gov.cn`，30 日内办公安联网备案。

> 若不想动 Go 的监听端口，也可以让 Nginx 只监听 443、80 仍由 Go 占用并用 301 跳转，但这样 HTTP 访问体验与证书自动续期都更麻烦，不推荐。

## 六、合规自查（上线前逐条确认）

- [ ] 全站无：价格 / 会员 / 订阅 / 购买 / 订单 / 商城 / 销售 / 经营服务
- [ ] 全站无：教育 / 培训 / 课程 / 学习 / 学科 / 题库 / 成绩（含否定句）
- [ ] 全站无：视频 / 影视 / 观看 / 点播 / 直播 / 节目
- [ ] 全站无：官方 / 平台 / 中心 / 下载站 / 中国 / 公司 / 集团 / 监管
- [ ] 首页 `<title>` 与 H1 == 腾讯云备案的「网站服务名称」
- [ ] 只有自己这一款安装包，无第三方软件、无资源列表、无排行榜
- [ ] 无评论区 / 留言板 / 论坛（电子公告服务需专项备案）
- [ ] 备案号、公安备案号已填真实值，工信部链接可点开
- [ ] 页面标注「免费提供 · 个人开发 · 非商业用途」
- [ ] 日后若开个人主体虚拟支付：**网站仍不得出现价格或购买引导**，付费入口只留在小程序内；服务内容变化需发起备案变更
