# 家庭电视管控助手

> 家长在微信小程序里设定电视的每日可用时长、休息提醒与临时锁定，孩子完成家长自设的互动问答后继续使用；Android TV 端负责锁屏与答题，服务端负责配置同步、指令下发与数据统计。

**状态**：个人开发者独立制作，现全部开源、免费使用。本项目不再进行域名 / 小程序 / TV 端的备案与认证，付费订阅入口保持关闭。

```
仓库：https://github.com/yywork2016/tvlock.git
```

## 它能做什么

| 端 | 主要能力 |
|---|---|
| **家长端**（微信小程序） | 扫码配对电视、每日时长与休息提醒、临时解锁 / 家长锁定、孩子管理、自定义题与错题本、当日报告、PIN 保护与账号注销 |
| **家长端**（iOS，自用） | 原生 SwiftUI 自用版，共用同一套服务端数据；无订阅、无支付、不上架 App Store |
| **电视端**（Android TV） | 全屏锁屏覆盖、答题解锁、无障碍服务防退出、设备管理员防卸载、隐藏家长入口、离线规则、心跳与状态上报 |
| **服务端**（Go） | 家长 / 设备 / 运营三类 JWT 身份、WebSocket 实时通道、PBKDF2 PIN 校验与锁定、题库与出题、订单与微信虚拟支付回调、审计日志 |
| **运营后台** | `/admin/` 总览、用户 / 家庭 / 设备 / 题库 / 审计，订单查询、主动查单补发与退款 |

## 架构与目录

```mermaid
flowchart LR
  MP["微信小程序<br/>家长端"] -->|HTTPS / WSS| API["Go 服务端<br/>Gin + SQLite"]
  IOS["iOS SwiftUI<br/>家长端（自用）"] -->|HTTPS| API
  TV["Android TV<br/>锁屏与答题"] -->|REST / WS| API
  API --> ADMIN["运营后台 /admin/<br/>内嵌静态资源"]
  API --> DB[("SQLite WAL")]
  SITE["静态说明页 site/<br/>安装包与二维码"] -.获取.-> TV
```

```
server/              Go 1.26 + Gin + SQLite(WAL)，单二进制，内嵌后台页面
  cmd/api/           进程入口
  internal/api/      路由、鉴权、业务接口
  internal/store/    建表迁移、查询与事务（orders.go 负责幂等发货与回撤）
  internal/pay/      微信虚拟支付签名、推送解密、查单/发货/退款
  internal/quiz/     选题与答题判定
  internal/realtime/ WebSocket Hub
  internal/webui/    运营后台静态资源（go:embed）
tv/                  Android TV：Kotlin + Compose
  app/               主应用（锁屏、答题、无障碍与设备管理员）
  guard/             独立守护包，拉活被系统清理器 force-stop 的主应用
  wake/              零进程唤醒包
ios/                 家长端 iOS 原生版（SwiftUI + XcodeGen，自用，无第三方依赖）
miniprogram/         原生微信小程序（无框架、无构建）
site/                静态说明页 / 安装包与二维码获取页（无构建）
assets/              应用图标与图片资源
tools/               装机脚本、题库导入、e2e 联调与版本登记脚本
docs/                评审报告与历史材料
spec.md / tasks.md    TV 端授权零手动化的实施规格与任务记录
kidlock-solution.html 早期方案文档
```

## 技术栈

| 端 | 技术 |
|---|---|
| 服务端 | Go 1.26、Gin 1.12、`modernc.org/sqlite`（纯 Go，无需 CGO）、gorilla/websocket、golang-jwt v5 |
| TV | Kotlin 2.0.21、AGP 8.7.3、Gradle 8.9、Compose BOM 2024.09.02、OkHttp 4.12、ZXing core、JDK 17、minSdk 24 / compileSdk 34 |
| 小程序 | 原生 WXML / WXSS / JS，无构建；`tools/` 校验脚本用 Node |
| iOS 家长端 | SwiftUI、XcodeGen（工程为生成物，需用 Mac + Xcode 15+ 编译） |
| 静态页 | 纯 HTML / CSS / JS，内置 `qrcode-generator`（MIT）本地生成二维码 |

## 快速开始

前置条件：Go 1.26+、JDK 17 与 Android SDK 34（Android Studio）、微信开发者工具、Node 18+（仅小程序工具脚本）。

### 1. 服务端

```bash
cd server
export KIDSLOCK_JWT_SECRET="$(openssl rand -hex 32)"
export KIDSLOCK_ADMIN_USER=admin
export KIDSLOCK_ADMIN_PASSWORD='换成你自己的强口令'
go run ./cmd/api

# 另一个终端
curl http://127.0.0.1:8080/healthz
```

默认监听 `:8080`，数据库 `./data/kidslock.db`（首次启动自动建库、迁移并写入内置题库），运营后台在 `http://127.0.0.1:8080/admin/`。未显式设置管理员口令时进程会**拒绝启动**；仅本地开发可加 `KIDSLOCK_ALLOW_DEFAULT_ADMIN=true`。

### 2. 电视端

```bash
cd tv
./gradlew assembleDebug -PkidslockServerUrl=http://192.168.1.10:8080
# Windows 用 gradlew.bat
# 产物：tv/app/build/outputs/apk/debug/app-debug.apk
```

`local.properties` 需配置本机 `sdk.dir`（已被 `.gitignore` 忽略）。**不传 `-PkidslockServerUrl` 时会使用 `build.gradle.kts` 中写死的开发者服务器地址**，自建部署务必覆盖。

### 3. 家长端小程序

1. 微信开发者工具「导入项目」选择 `miniprogram/`，把 `project.config.json` 的 `appid` 换成自己的 AppID（当前 `touristappid` 为游客模式）。
2. 把 `utils/store.js` 的 `baseUrl` 与 `pages/settings/settings.js` 的兜底地址指向刚启动的服务端。
3. 本地 HTTP 联调需在开发者工具里关闭域名校验；本项目以源码形式开源，未发布小程序正式版。若自行发布正式版，微信要求 HTTPS + 已备案域名，并在 MP 后台配置 request / socket 合法域名。
4. `config.js` 的 `SUBSCRIPTION_ENABLED` 控制订阅入口是否露出，当前为 `false`。

### 4. 静态说明页

```bash
cd site && python3 -m http.server 8000
# http://127.0.0.1:8000/
```

`site/config.js` 集中管理站点名称、小程序码、安装包与二维码地址；留空时页面显示占位，不会展示虚假信息。替换清单与 Nginx 配置见 `site/README.md`。

iOS 家长端为自用版，须在 Mac 上用 XcodeGen 生成工程后编译，步骤见 `ios/README.md`；TV 端装机、题库导入与 e2e 联调脚本集中在 `tools/`。

## 服务端配置

全部通过环境变量注入，**不要把 `.env` 或任何密钥提交到仓库**。

| 分组 | 变量 | 默认值 / 说明 |
|---|---|---|
| 基础 | `KIDSLOCK_ADDR` | `:8080` |
| | `KIDSLOCK_DB` | `./data/kidslock.db` |
| | `KIDSLOCK_JWT_SECRET` | 未设置时每次启动随机生成，重启后旧 token 全部失效；生产必须固定 |
| 后台 | `KIDSLOCK_ADMIN_USER` / `KIDSLOCK_ADMIN_PASSWORD` | 默认 `admin` / `admin123`，未覆盖且未开本地开关则拒绝启动 |
| | `KIDSLOCK_ALLOW_DEFAULT_ADMIN` | `false`，仅本地开发置 `true` |
| 有效期 | `KIDSLOCK_PARENT_TOKEN_HOURS` / `KIDSLOCK_ADMIN_TOKEN_HOURS` | 12 / 8 小时 |
| | `KIDSLOCK_PAIRING_TTL_MINUTES` / `KIDSLOCK_COMMAND_TTL_MINUTES` | 5 / 10 分钟 |
| 微信登录 | `KIDSLOCK_WX_APPID` / `KIDSLOCK_WX_APPSECRET` | 留空则无法走 `wx-login` |
| 开发开关 | `KIDSLOCK_DEV_LOGIN` | `false`；开启后出现免登录入口，生产必须关闭 |
| | `KIDSLOCK_EXPOSE_ANSWER` | `false`；开启后明文下发正确答案，仅旧版 TV 兼容用 |
| | `KIDSLOCK_ENTITLEMENTS_ENFORCE` | `false`；接入支付后置 `true` 才启用权益门禁 |
| 虚拟支付 | `KIDSLOCK_PAY_OFFER_ID`、`KIDSLOCK_PAY_APPKEY`、`KIDSLOCK_PAY_SANDBOX_APPKEY` | 现网 / 沙箱 AppKey，`env=1` 时用沙箱 key |
| | `KIDSLOCK_PAY_ENV` | `0` 现网、`1` 沙箱 |
| | `KIDSLOCK_PAY_PRODUCT_MONTHLY` / `KIDSLOCK_PAY_PRODUCT_YEARLY` | 道具 ID，需与 MP 后台一致 |
| | `KIDSLOCK_PAY_PRICE_MONTHLY` / `KIDSLOCK_PAY_PRICE_YEARLY` | 单位「分」，默认 990 / 9900 |
| | `KIDSLOCK_PAY_NOTIFY_TOKEN` / `KIDSLOCK_PAY_AEK` | 发货推送安全模式的签名与解密凭据 |
| | `KIDSLOCK_PAY_BASEURL` | 留空走微信官方域名，可覆盖用于本地 mock |

`PayReady()` 要求上述关键项齐备才开放下单；缺任意一项时 `/v1/subscriptions/create` 返回 501，不会静默降级成「假装付款成功」。

## API 与后台

路由定义集中在 `server/internal/api/handler.go`：

- 健康：`/healthz`、`/v1/health`
- 登录：`/v1/auth/wx-login`、`/v1/auth/dev-login`（仅开发）、`/v1/admin/login`
- 家长组 `ParentAuth()`：设备、家庭、PIN、孩子、题目、错题、报告、订阅与订单
- 设备组 `DeviceAuth()`：配置、出题、答题上报、状态与心跳
- 公开组：`/v1/subscriptions/plans`、`/v1/subscriptions/notify`（微信回调）
- 运营组 `AdminAuth()`：`/v1/admin/*`，含订单列表 / 详情 / 查单补发 / 退款
- 实时通道：`/v1/ws/parent`、`/v1/ws/device`

运营后台 `/admin/` 由二进制内嵌静态资源同源托管，无需单独部署前端。订单模块支持状态 / 套餐 / 家庭 / 关键字 / 日期筛选，退款走「渠道受理成功 → 本地回撤权益」，且要求整笔退款与手输单号确认。

## 测试与校验

```bash
# 服务端
cd server && gofmt -l . && go vet ./... && go test ./...

# 小程序（需在 miniprogram/ 目录下执行）
cd miniprogram && node tools/check-bindings.js && node tools/smoke.js

# 静态页
cd site && node --check config.js && node --check assets/site.js
```

服务端 `internal/api/payment_test.go` 等用例用 `httptest` mock 微信 `query_order` / `refund_order`，**不联网、不需要真实支付凭据**。

## 部署要点

```bash
cd server
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o kidslock-api ./cmd/api
```

- 单二进制 + 单 SQLite 文件即可运行，适合 systemd 托管；配置放 `/etc/kidslock/` 下的环境文件并由服务加载。
- 上 HTTPS 时用 Nginx：`/` 走 `site/` 静态页，`/v1/`、`/admin`、`/healthz` 回源到 Go；**WebSocket 需带 `Upgrade` 头**并放宽 `proxy_read_timeout`。示例见 `site/nginx.conf.example`。
- `handler.go` 里显式 `SetTrustedProxies(nil)`（防止伪造 `X-Forwarded-For` 绕过 IP 限流）。部署在反代之后如需按真实 IP 限流，要显式设置可信代理地址。
- SQLite 开启 WAL，备份需连 `-wal` / `-shm` 一起处理，或用在线备份 API（`VACUUM INTO` / `backup()`），不要直接 `cp` 单个文件当热备。
- 若自行发布小程序正式版，微信要求 HTTPS + 已备案域名 + request/socket 合法域名；`wss` 与 `https` 要一起配。

## 安全须知

- 默认管理员口令等于没有口令：启动检查会拦截，务必设置强口令并固定 `KIDSLOCK_JWT_SECRET`。
- 生产必须关闭 `KIDSLOCK_DEV_LOGIN`、`KIDSLOCK_EXPOSE_ANSWER`、`KIDSLOCK_ALLOW_DEFAULT_ADMIN`。
- 不要提交 `.env`、`*.db`、`local.properties`、release keystore、安装包（`.gitignore` 已覆盖大部分，提交前仍请自查）。
- **仓库中含开发者服务器地址**（`tv/app/build.gradle.kts`、`miniprogram/utils/store.js`、`miniprogram/pages/settings/settings.js`）。开源后该地址是公开信息：自建时请务必用 `-PkidslockServerUrl` / `baseUrl` 覆盖，并给自己的服务器配置防火墙、强口令与关闭开发登录。
- 系统涉及儿童使用数据与家庭配置，部署方需自行承担相应的个人信息保护与合规义务。

## 开源与当前状态

- 本项目采用 MIT 许可证，**全部源码与文档开源、免费使用**，不开展域名 / 小程序 / TV 端备案与认证，也不提供付费订阅或经营性服务。
- 各端名称统一为「家庭电视管控助手」。
- 订阅面板由 `miniprogram/config.js` 的 `SUBSCRIPTION_ENABLED=false` 隐藏；微信虚拟支付未开通，服务端未配置支付参数时相关接口返回 501。
- `site/` 是静态说明页与安装包 / 小程序码获取页。
- `docs/备案材料.md` 等内容为早期方案的历史记录，仅作存档，不代表当前计划。

## 已知限制与后续方向

- 微信虚拟支付尚未用真实 OfferID / AppKey / 道具 ID 完成沙箱联调；`query_order` 字段与退款参数需实测复核。
- 远程抓拍（MediaProjection + 对象存储）、后台 RBAC 分权、优雅停机与 metrics、`/v1/auth/refresh`、iOS IAP 尚未实现。
- TV 端尚无 release 签名包，仓库内仅有 debug 构建产物（不入库）；小程序 AppID 仍为游客模式。
- 三端硬编码了开发者服务器地址；自建部署请用 `-PkidslockServerUrl` / `baseUrl` 覆盖为自己的地址，本项目不提供正式托管服务。

更完整的评审结论见 `docs/review-2026-11-05.md`。

## 贡献

欢迎 Issue 与 PR。提交前请跑一遍上面的测试命令；涉及支付、鉴权、权益变更的改动请附带不联网的 mock 测试；不要提交密钥、数据库或构建产物。中文描述即可。这是个人维护的项目，回复与合并节奏不保证。

## 许可证

本仓库采用 **MIT 许可证**，`LICENSE` 文件已提交至仓库根目录（提交后随源码一同公开）。你可以自由使用、复制、修改、合并、发布、分发、再授权乃至商用，只需在副本或实质性部分中保留版权声明与许可声明；软件按「原样」提供，不作任何担保。完整条款见 [`LICENSE`](LICENSE)。

第三方组件：`site/assets/qrcode.js` 为 qrcode-generator（MIT，Kazuhiko Arase）；其余依赖及版本见 `server/go.mod`、`tv/app/build.gradle.kts`。
