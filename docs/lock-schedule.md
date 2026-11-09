# 答题解锁时段（家长可在小程序 / iOS 配置）

日期：2026-11-09
状态：已上线（服务端 v2026-11-09 / TV 0.3.4 / iOS ParentApp）

## 一句话

家长可以指定「每天哪几个小时需要答题解锁」。时段内与原来的行为完全一致（锁屏、拦应用、
倒计时挂件）；时段外整机静默——不锁屏、不拦应用、不显示挂件、不抢前台，孩子直接看电视。

## 产品默认值

| 设备 | 默认值 | 说明 |
|---|---|---|
| 主卧小米电视（device `f393ef6b…`） | **17:00–20:00 启用** | 已在线上库写入，TV 已同步（config v10） |
| 其他设备 / 新设备 | 关闭（＝全天要求答题） | 保持改动前的行为，家长主动打开才生效 |

## 配置链路

```
家长端（小程序规则页 / iOS 设备详情「答题解锁时段」）
  → PUT /v1/devices/:id/config { schedule_enabled, schedule_start, schedule_end, expected_version? }
  → device_configs 三列（schedule_enabled / schedule_start / schedule_end）
  → 设备详情 & 配对下发 configView（含这三个字段，TV 靠心跳版本号感知变更）
  → TV DeviceLink.syncConfig() 落到 SharedPreferences
  → SessionController.tick() 每 500ms 判定一次，进出边界自动切换
```

`expected_version` 是乐观锁：两位家长同时改配置时，版本落后的一方拿到 `40901`，
各自客户端提示「刷新后重试」，不会静默覆盖。

字段口径（服务端 `internal/store/schedule.go`、TV `core/LockSchedule.kt`、iOS `Sources/Core/Schedule.swift` 三处完全一致）：

- 时间格式 `HH:MM`，24 小时制，按 `Asia/Shanghai` 计算；
- 起止相同 = 全天生效（想 24 小时都要求答题时用，等价于关闭时段功能）；
- 起 < 止 = 普通区间 `[start, end)`；
- 起 > 止 = 跨零点，如 `22:00–06:00`；
- **结束时刻不含在内**（20:00 整点即退出时段），避免整点设置多锁一分钟。

## 家长端入口

| 端 | 位置 | 交互 |
|---|---|---|
| 小程序 | 规则页「答题解锁时段」卡片 | 开关 + 起止时间选择，随「保存规则」一起提交 |
| iOS（ParentApp） | 设备详情「答题解锁时段」卡片 | 卡片显示时段与「时段内 / 静默中」，点「修改时段」打开面板；首页设备卡也多一行状态提示 |

iOS 端实现要点：

- `Sources/Core/Schedule.swift`：`LockSchedule` 与电视端同一口径（`HH:MM`、Asia/Shanghai、左闭右开、跨零点、起止相同 = 全天）；
- `DeviceConfig` 增加 `scheduleEnabled / scheduleStart / scheduleEnd`，都是可选字段——老服务端不下发时按「未启用」处理，不会解码失败；
- `AppState.updateSchedule()` 只提交这三个字段 + `expected_version`；收到 `40901` 时提示「配置刚被其他家长改过，请下拉刷新后再保存」，不假装成功；
- 面板用 `DatePicker(.hourAndMinute)`，选完即时预览「每天 17:00–20:00 / 跨零点 / 全天」三种文案。

## TV 端行为

新增 `LockPhase.QUIET`，与 `UNLOCKED`（观看期）并列的「不设防」相位：

| 位置 | 时段内 | 时段外（QUIET） |
|---|---|---|
| `SessionController.start()` | 走原来的续看/出题判定 | 直接 `enterQuiet()`，连孩子档案都不解析 |
| `tick()` | 正常倒计时 | 只检查边界；进入时段立刻 `beginRound()` 出题 |
| `LockOverlayService.syncSurfaces()` | 挂件/遮罩按相位处理 | 清空挂件与遮罩，绝不拉起锁屏页 |
| `LockActivity` | 正常渲染 | 渲染空内容 + `moveTaskToBack`，等同观看期 |
| `LockAccessibilityService` | 吞返回键 / 抢前台 | 完全不拦 |

`LockPhase.enforcesLock`（= 既不是 UNLOCKED 也不是 QUIET）是「要不要拦孩子」的唯一判据，
新代码一律用它，不要再用 `!= UNLOCKED`。

出时段时 `enterQuiet()` 会落盘「已锁定 + 剩余 0」，含义是：本时段没用完的观看时长不跨时段结余，
下个时段从答题开始。每日累计用量（`daily_usage`）不受影响。

## 验收记录（2026-11-09，小米电视 192.168.1.100）

1. 线上库写入 17:00–20:00 后，TV 心跳拉到 v4，`kidslock_prefs.xml` 出现 `schedule_enabled=true`；
2. 09:00（时段外）主动 `am start` 答题页：窗口立刻退后台，前台仍是影视画面，无挂件、无遮罩；
3. 临时把时段改成 08:00–12:00：40 秒内（心跳周期）自动弹出答题页，未手动干预；
4. 时段内 `power` 键熄屏/亮屏：回来后仍是答题页（`topResumedActivity=LockActivity`）；
5. 时段内 `force-stop` 主应用再拉起：仍出题，没有停在配对页/静默；
6. 改回 17:00–20:00：答题页自动消失，回到影视画面；时段外开关机也不再闪锁屏。

iOS 侧在 Windows 上无法编译，用字段级契约自检代替（`node ios/tools/check-contract.js`）：
19 项全绿，其中「时段字段齐全 / 时段原值写回 / 乐观锁 40901 / 25:00 被拒 40001」四项覆盖本次改动。

## 后续可做

- 星期几维度（当前每天生效）；
- 时段结束前 5 分钟在挂件上加倒计时提醒。
