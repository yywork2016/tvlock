# 家长端 iOS 原生版（自用）

原生 SwiftUI 实现，**无订阅、无支付、无第三方依赖**，不经过 App Store 审核，装在自己 iPhone 上用。

- 代码在 Windows 上写好并通过「字段级契约自检」，**编译必须在 Mac 上**（本项目仓库所在的是一台 Windows，没有 Xcode）。
- 服务端就是现有的 `server/`，TV 端与小程序完全不受影响；三个端共用同一套家庭/孩子/设备数据。

## 一、在 Mac 上跑起来（3 步）

```bash
# 0) 前置：macOS 13+、Xcode 15+（App Store 免费装），以及工程生成器
brew install xcodegen

# 1) 生成 Xcode 工程（仓库里不带 .xcodeproj，它是生成物）
cd tvlock/ios
xcodegen generate

# 2) 打开 ParentApp.xcodeproj，选中 ParentApp target → Signing & Capabilities：
#    Team 选你自己的 Apple ID（个人免费账号即可）
#    Bundle Identifier 改成任意不重复的值，如 com.yourname.kidslock.parent

# 3) 选一个 iPhone 模拟器直接 Run，或者用一键脚本：
./scripts/build_and_install.sh                       # 模拟器
./scripts/build_and_install.sh --device <UDID>       # 真机
./scripts/build_and_install.sh --device <UDID> --team ABCDE12345
```

真机 UDID 获取：手机连 Mac → Xcode → Window → Devices and Simulators，或 `xcrun devicectl list devices`。

### 关于签名

| 账号 | 有效期 | 说明 |
|---|---|---|
| 免费 Apple ID | **7 天** | 过期后手机上 App 打不开，重新跑一次脚本即可续 |
| 付费开发者（$99/年） | 1 年 | 不上架也行，走 Ad Hoc / 开发证书 |

首次在真机运行：设置 → 通用 → VPN 与设备管理 → 信任开发者证书。

## 二、首次启动要填的两项

| 项 | 默认值 | 说明 |
|---|---|---|
| 服务地址 | `http://127.0.0.1:8080` | 就是现有测试服务器；填局域网地址也行（iOS 会弹局域网权限） |
| 家长标识 | `wxdev_e2e_tvlock_01` | **客厅电视当前绑定的家庭**。换成别的标识会登录到另一个空家庭，看不到那台电视 |

> 为什么没有微信登录：`wx.login` 只存在于小程序里。原生 App 的登录体系要单独立项（手机验证码 / Sign in with Apple / 微信开放平台移动应用），自用阶段直接复用服务端已有的 dev-login，后续要正式化只改 `LoginView` 一个页面。

## 三、功能清单（对应现有 API）

| Tab | 内容 |
|---|---|
| 首页 | 家庭今日概览（答题/正确率/观看）；设备卡片（在线、阶段、剩余时间、答题时段状态）；快捷指令：临时解锁 10/20/30 分、立即锁定、出题验证 |
| 设备详情 | 改名/备注、Android 版本与 TV 版本、**答题解锁时段**（开关 + 起止时间，时段外电视静默）、**7 项管控能力体检**（含未上报/过期识别）、近 7 天用量柱状图、版本检查、远程操作 6 项、切换孩子、解绑 |
| 学习 | 每日组数进度、当前任务（题量/过关线/奖励）、加练池与复习到期、奖励可领提示 |
| 错题 | 按孩子过滤、置顶/已掌握/归档、展开看选项与解析 |
| 我的 | 家庭改名、孩子增删改（年级 0–9）、家长 PIN、服务端地址、退出登录 |

## 四、已知限制（自用可接受，正式化要改）

1. **HTTP 明文**：`Info.plist` 里开了 ATS 例外。等服务器配好 `KIDSLOCK_TLS_CERT/KEY`、域名能解析后，把 `Resources/Info.plist` 里的 `NSAppTransportSecurity` 整段删掉即可。
2. **无推送**：临时解锁到期、奖励可领这些只在打开 App 时看到。要推送需要 APNs + 服务端对接，属于正式化阶段。
3. **无扫码配对**：绑定新电视仍走 TV 端配对码（在小程序里操作），App 端只管理已绑定的设备。
4. **学习计划默认关闭**（服务端为兼容旧 TV 的设计）。想启用：运营后台或小程序「内容 → 学习计划」打开后，App 的「学习」Tab 会自动亮起。
5. dev-login 依赖服务端 `KIDSLOCK_DEV_LOGIN=true`；正式化时要换成手机号/Apple 登录并关掉这个开关。

## 五、目录结构

```
ios/
├── project.yml                 # XcodeGen 工程定义（.xcodeproj 是生成物，不入库）
├── Resources/Info.plist        # 显示名、ATS 例外、局域网权限说明
├── Assets.xcassets/            # AppIcon（1024，取自 assets/icon-d.jpg）
├── Sources/
│   ├── ParentApp.swift         # 入口
│   ├── Core/
│   │   ├── API.swift           # URLSession + 统一信封 {code,message,data}，401 自动退登录
│   │   ├── Models.swift        # 与服务端 JSON 一一对应的 Decodable
│   │   ├── AppState.swift      # 会话/设备/孩子缓存与写操作
│   │   ├── Schedule.swift      # 答题解锁时段口径（与服务端/TV 端一致）
│   │   └── Format.swift        # 年级/阶段/时长/时间文案
│   ├── Design/Theme.swift      # 颜色、卡片、标签、按钮
│   └── Features/               # Root / Login / Home / DeviceDetail / Study / WrongBook / Mine
├── scripts/build_and_install.sh
└── tools/check-contract.js     # 字段级契约自检（Windows 也能跑）
```

## 六、改了服务端之后先跑契约自检

Swift 解码失败要到真机上才看得见，所以先在任意机器上验证接口字段还在：

```bash
node ios/tools/check-contract.js --base=http://127.0.0.1:8080 --openid=wxdev_e2e_tvlock_01
```

它会把 App 发的每个请求原样打一遍，逐条断言 Swift 模型依赖的字段（含类型）仍然存在。写操作只有两处，都是幂等的：把设备备注写成原值；把「答题解锁时段」按原值写回一次（会 +1 config 版本，电视下次心跳自动重新同步，规则本身不变）。
