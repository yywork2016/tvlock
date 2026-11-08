# 小米电视（TV-DEVICE / Android TV 14）权限与聚焦实测结论

记录时间：2026-11-06
设备：`TV-DEVICE`，`192.168.1.100:5555`，1920x1080（`wm size` 实测）
应用：`com.kidslock.tv`（targetSdk 34 / minSdk 24）

## 一、授权现状与可自动化程度

| 项目 | adb 命令 | 实测结果 | 能否自动授予 |
|---|---|---|---|
| 悬浮窗 | `appops set com.kidslock.tv SYSTEM_ALERT_WINDOW allow` | allow | 能 |
| 使用情况访问 | `appops set com.kidslock.tv GET_USAGE_STATS allow` | allow | 能 |
| 无障碍服务 | `settings put --user 0 secure enabled_accessibility_services com.kidslock.tv/com.kidslock.tv.service.LockAccessibilityService` + `accessibility_enabled 1` | 写入成功，`dumpsys accessibility` 可见 `Enabled services` 包含本应用 | 能 |
| 设备管理员 | `dpm set-active-admin com.kidslock.tv/com.kidslock.tv.service.LockDeviceAdmin` | 命令返回 `Success`，但 `dumpsys device_policy` 的 `Enabled Device Admins` 仍为空，应用内 `isAdminActive` 为 false | **不能**（该 ROM 屏蔽 adb 侧激活） |
| 设备所有者 | `dpm set-device-owner ...` | 被拒绝，`dumpsys account` 显示已登录 `Account{name=..., type=com.xiaomi}` | **不能**（需恢复出厂且无任何账号） |

结论：装机后仅「设备管理员」需要人工确认，而该机型连系统页也进不去（见下）。因此应用内已把设备管理员从「必需」降为「可选（增强）」，缺少时只少了防卸载能力，不影响锁屏与拦截。

## 二、系统设置页崩溃（非本应用问题）

在电视上点击「无障碍 → 去开启」会直接回到桌面。`logcat -b crash` 记录：

```
java.lang.NullPointerException: Attempt to invoke virtual method
'void androidx.preference.TwoStatePreference.setChecked(boolean)'
on a null object reference
    at com.android.tv.settings.accessibility.AccessibilityFragment.onCreatePreferences(AccessibilityFragment.java:141)
```

崩溃发生在 `com.android.tv.settings`（电视自带设置应用），与本应用无关。
影响：家长手动开启无障碍必然失败，只能用 `tools/provision-tv.ps1` 通过 adb 写入。

## 三、遥控器聚焦

- `uiautomator dump` 显示 `clickable=false focusable=false` 是 Compose 语义节点的正常表现，不代表不可聚焦。
- 实测：焦点落在「刷新配对码」时按 `KEYCODE_DPAD_CENTER` 会触发刷新，且按钮出现 3dp 橙色焦点框。
- 结论：`FocusableSurface` 的 `focusable` + `onKeyEvent(KeyUp/DirectionCenter)` 链路正常，无需改动。

## 四、ADB 操作注意事项

1. 本机每次 Shell 命令结束后 adb server 会被回收，**`adb connect` 必须与后续操作写在同一条命令里**。
2. `am force-stop` 会被系统清掉该应用的无障碍授权，任何脚本都不要在授权后 force-stop。
3. `am start` 对已在前台的实例不触发 `onResume`，权限状态不会刷新；需要重新构建安装或让 Activity 重建。
4. `settings put` 的 `--user` 必须放在命名空间之前：`settings put --user 0 secure <key> <value>`。
5. 旧版 adb（1.0.39）连接不稳定，使用 SDK platform-tools 里的 adb。

## 五、复现命令

```powershell
$adb = "$env:LOCALAPPDATA\Android\Sdk\platform-tools\adb.exe"
& $adb connect 192.168.1.100:5555
& $adb -s 192.168.1.100:5555 shell "settings put --user 0 secure enabled_accessibility_services com.kidslock.tv/com.kidslock.tv.service.LockAccessibilityService; settings put --user 0 secure accessibility_enabled 1; settings get secure enabled_accessibility_services"
& $adb -s 192.168.1.100:5555 shell "logcat -b crash -d" | Select-String "kidslock|AccessibilityFragment"
```

## 六、小米电视「强制停止」保活问题（2026-11-08 实证）

### 现象
应用答对解锁进入观看期后，答题页不再自动拉起；家长端显示设备离线；
桌面点图标显示「正在打开」卡住。

### 根因（events 日志实证）
```
20:05:14.409  wm_finish_activity  LockActivity（app-request，解锁后正常 finish）
20:05:14.443  input_focus  Focus leaving → NO_WINDOW
20:05:14.486  am_kill  [.., com.kidslock.tv, .., stop com.kidslock.tv due to from pid 561]
```
- `stop ... due to from pid 561` = system_server 显式 force-stop，**不是**低内存回收
  （后者表现为 `kill background`）。
- force-stop 会连带取消 AlarmManager 闹钟与广播，WatchdogReceiver/心跳/悬浮窗全部失效，
  因此倒计时归零后无人拉起答题，设备离线。
- 当日同类事件：16:26 / 16:37 / 16:39 / 16:40 / 16:41 / 18:54 / 20:05，全天反复。
- 小米的系统清理器（com.xiaomi.mitv.tvmanager）会在应用失去最后一个可见 Activity 后
  force-stop 没有「自启动」白名单的应用；无 root 无法写其白名单。

### 修复：激活设备管理员（2026-11-08 已生效）
小米清理器跳过设备管理员应用。ADB 一条命令激活（无需用户确认）：
```
adb -s 192.168.1.100:5555 shell dpm set-active-admin com.kidslock.tv/com.kidslock.tv.service.LockDeviceAdmin
```
验证：`dumpsys device_policy` 出现 `Enabled Device Admins ... 7: com.kidslock.tv`。

### 修复后端到端验证（临时解锁 1 分钟复现）
```
20:20:31  wm_finish_activity  LockActivity（解锁，答题页退出）
20:20:00→20:21:31  进程全程存活（pid 14905 不变）
20:21:31  wm_on_top_resumed_gained  LockActivity  ← 倒计时归零自动重新拉起 ✅
```
期间无 am_kill、无离线。

### 注意
- 重新安装 APK 会清掉设备管理员激活状态，重装后需重新执行 `dpm set-active-admin`。
- 已并入 `tools/provision-tv.ps1` 应一并带上该命令。
- 无障碍授权被清时仍按第五节命令恢复；恢复后 1 分钟内心跳会把 health.accessibility=true 上报。

## 七、最终保活方案：独立守护包（2026-11-08，参考 StudyOnTV 开源）

### 开源参考
github.com/chadyi/StudyOnTV（题了个题）docs/install.md 给出的同类问题答案是：
- 「自启动 / 后台白名单」（设置→应用→自启动管理）减少系统清理；
- 开机 + 快速开机 + **覆盖安装**广播恢复服务（我们已有 BOOT/QUICKBOOT/MY_PACKAGE_REPLACED）；
- 明确承认「系统强制停止应用，管控即失效，需重新打开」。

本机实测补充：Doze 白名单、standby bucket EXEMPTED、设备管理员都已就位，
小米电视清理器（mitv.service 策略服务）仍在应用**窗口由可见转不可见**时
force-stop 整包（7 次实证，80~130ms 内），且 AOSP 侧豁免无效、无 ADB 入口
可改自启动白名单。

### 方案：com.kidslock.guard 独立守护 APK（tv/guard 模块）
- force-stop 只针对主包：置 stopped state + 取消其闹钟；守护包（独立 UID）不受影响。
- 守护包前台服务每 15 秒向主包 KeepAliveReceiver 发显式广播
  （FLAG_INCLUDE_STOPPED_PACKAGES 穿透 stopped state）→ 主包进程重新拉起 →
  `LockOverlayService.start(fromBoot=true)` 按「重启跟随」续接剩余观看时长。
- 观看期恢复后无窗口（不触发清理器），倒计时在服务里继续；归零时服务用
  REORDER_TO_FRONT 把答题页拉回前台。恢复后先显示「谁在看电视」档案选择页。
- 守护包 targetSdk 28：免 SCHEDULE_EXACT_ALARM 与后台 FGS 限制，兼容老 ROM。
- 注意：守护进程不能用「纯闹钟」——onReceive 返回后进程会被缓存冻结
  （am_freeze），必须前台服务常驻；闹钟仅作服务被杀后的兜底（60s）。

### 实证（2026-11-08 21:41）
`am force-stop com.kidslock.tv` → 主包死亡（stopped state）→ 18 秒内
am_proc_start: broadcast {KeepAliveReceiver} → 新进程 25995 → 心跳恢复 online ✅
当轮 2 分钟观看期全程存活未触发清理器（21:22:33→21:24:33，归零自动回答题页）。

### 遗留
- 小米清理器何时 force-stop 有随机性（本轮未杀、21:01 轮杀），守护包把最坏
  离线时间压到 15 秒。
- 重装 APK 仍会清掉设备管理员 + 无障碍，重跑 provision-tv.ps1 即可
  （脚本已包含守护包安装与启动）。

## 八、「每次拉起都要重新选谁在看电视」（2026-11-08，0.2.7 修复）

### 现象
答对解锁 → 小米 force-stop → 守护包 15 秒内拉活 → 电视上又出现「谁在看电视？」，
孩子必须重新点一次档案；有时还直接弹回答题页（明明还有观看时长）。

### 根因（三处，全部已修）
1. **档案是内存态**：`Children` 只存在进程内存里，进程一死就退回内置示例
   （小明/小兰，ID 是 `child_ming`/`child_lan`）。`config.lastChildId` 是服务端 UUID，
   匹配不上 → 判定成「多人家庭且没人选过」→ `CHILD_SELECT`。
   修复：`ConfigStore.childrenCache` 落盘档案镜像（JSON），`AppGraph.init` 时先恢复。
2. **同步到档案后不回位**：`onChildrenUpdated()` 只在 LOCKED/UNLOCKED 时 `beginRound()`，
   停在 CHILD_SELECT 时什么都不做，孩子必须手点。修复：CHILD_SELECT 也 `beginRound()`。
3. **续看判定单位写错**（真正让「有剩余时长也弹回答题页」的原因）：
   `gap > config.baseMinutes * 60L` —— gap 是毫秒，`10 * 60 = 600` 被当成毫秒比较，
   阈值实际只有 0.6 秒，等于「只要被 kill 过就必须重新答题」。
   修复：`* 60_000L`，并区分 fromBoot 的间断上限（重启跟随 = 一个观看时段，
   冷启动 = 3 分钟）。

### 顺带修掉的两个隐患
- `startUnlocked/beginRound` 的 `locked/remaining/last_seen` 改 `commit()`
  同步落盘：小米在解锁后 80~130ms 就下手，`apply()` 的异步写盘赶不上。
- `start()` 不再把 `fromBoot` 当真相：拉活入口有守护包广播、看门狗闹钟、Activity
  三个，谁先到谁决定这个参数；改为按落盘现场判断能否续看。

### 实测（0.2.7，小米电视 192.168.1.100）
```
22:23:30  am force-stop（模拟小米清理器，此时 remaining=160s、未锁定）
22:23:34  KeepAliveReceiver 拉起新进程
          start(fromBoot=true) locked=false remaining=160 gap=3898ms limit=600000ms resumable=true
          → 继续观看，屏幕上没有任何锁屏页，剩余时长接着走
22:26:5x  倒计时归零 → 自动回到答题页（孩子=梓钧，无档案选择页）
```

## 九、无障碍授权自愈（0.2.7 守护包增强）

小米电视会周期性把 `enabled_accessibility_services` 清成 null（今日已复发多次），
清掉后锁屏无法监听前台应用，打开视频 App 不再自动弹题，小程序体检显示「失效」。

守护包现在兼任自愈：每 15 秒 tick 里检查系统授权列表，
只补回自己那一条（不动其他无障碍服务）并把 `accessibility_enabled` 置 1。
需要的 `WRITE_SECURE_SETTINGS` 在装机时一次性授予：

```
adb shell pm grant com.kidslock.guard android.permission.WRITE_SECURE_SETTINGS
```

该权限随覆盖安装保留；未授权时 `SecurityException` 被吞掉，行为等同旧版。

实测：`settings put secure enabled_accessibility_services ''` + `accessibility_enabled 0`
→ 22 秒后自动恢复为 `com.kidslock.tv/.../LockAccessibilityService`，enabled=1。

## 十、遥控器关机后再开机，应用不启动（2026-11-08，0.3.0 修复）

### 现象
孩子按遥控器关电视，过一会儿再打开，屏幕上直接是桌面/视频，锁屏答题页不再出现；
家长端设备状态也停在离线。

### 根因链（events 日志实证）
1. **遥控器关机 = STR 待机，不是重启**：`init.svc.system_suspend=running`，
   `uptime` 连续、`getprop sys.boot_completed=1`，开机时不会发 BOOT_COMPLETED。
2. **熄屏后 1.6 秒，系统 force-stop 所有运行中的第三方应用**：
   ```
   23:08:59.396  power_screen_broadcast_send（熄屏）
   23:09:01.048  am_kill: stop com.kidslock.guard due to from pid 561
   23:09:01.067  am_kill: stop com.kidslock.tv    due to from pid 561
   ```
   同批被清的还有小米自家的 `com.xiaomi.mitv.smartpanel`，是关机清理而非针对我们。
3. **force-stop 的三重后果**：包被置 `stopped=true`、无障碍授权被清成 `null`、
   闹钟/Job 全部取消（实测 `settings put ...LockAccessibilityService` → force-stop → `null`）。
4. **`stopped=true` 的应用收不到任何广播**，唤醒时系统发的 `SCREEN_ON`、
   `USER_PRESENT`、小米私有 `mitv.action.STR_BOOT_COMPLETED` 全部不投递。
   实测即使把守护包 targetSdk 降到 25（本可静态注册隐式广播），唤醒后依然
   `am_proc_start` 为空 —— 唯一被拉起的是系统应用 `smartpanel`（uid 1000）。

### 验证过的死路
- 静态注册 SCREEN_ON / STR_BOOT_COMPLETED：`stopped=true` 时一律不投递。
- Doze 白名单、standby bucket EXEMPTED、设备管理员激活：对关机清理无效。
- 无 root（`ro.build.type=user`，无 su），改不了 `mitv.service` 的自启动白名单。
- 「熄屏前主动退出」不可行：清理发生在熄屏广播前 34ms（`from pid 30247` 那次）。

### 解法：待机让路 —— 主动退出，保住 `stopped=false`
关键洞察：force-stop 只发生在**熄屏后约 1.6 秒的那个窗口**里；只要窗口内让进程
自己消失，包就不会进入 stopped，之后的唤醒广播才有效。

- `LockOverlayService` 与 `GuardService` 收到 `SCREEN_OFF` 后 400ms
  `stopForeground + stopSelf`，再用**独立线程**延时 `killProcess`。
  （必须独立线程：`stopSelf()` 触发的 `onDestroy` 里 `handler.removeCallbacks(null)`
  会把 Handler 排的退出动作一起清掉，进程只退化成 cached 仍被 force-stop；
  这是第一版失败的原因，实测 `stopped=true` 复发。）
- **熄屏期间不拉起锁屏页**：`syncSurfaces()` / `requestReassert()` 判断 `screenOn`，
  只清悬浮窗不覆盖界面。否则应用被当成活跃前台应用，清理器照样下手。
- 守护包闹钟兜底周期 60s → **5s**，熄屏后能把主应用重新拉成「只有服务、无界面」，
  一直活到系统 suspend；唤醒时动态注册的 SCREEN_ON 立刻覆盖答题页。
- 守护包 targetSdk 降到 25，静态注册 SCREEN_ON / SCREEN_OFF / USER_PRESENT /
  `mitv.action.STR_BOOT_COMPLETED` / `PATCHWALL_START_COMPLETED`（双保险）。

### 实证（0.3.0 / guard 1.2.0，小米电视 192.168.1.100）
```
23:12:13.411  power_screen_broadcast_send（熄屏）
23:12:14.417  am_proc_died guard   ← 主动退出，不是 am_kill
23:12:14.560  am_proc_died tv
23:12:15      stopped_tv=false  stopped_guard=false   ← 关键
23:13:49.582  screen_toggled: 1（唤醒）
23:13:49.697  am_proc_start guard（115ms，SCREEN_ON 静态广播生效）
```
最终验收：待机 20 秒 → 唤醒，**第一次检查（<500ms）LockActivity 已在前台**，
主应用进程号未变（16013，无重启），无障碍授权保留，设备管理员在位。
另测待机 45 秒同样恢复。

### 注意
- 待机期间主应用以「无界面服务」形式存活，心跳继续，家长端不会误判离线。
- 闹钟压到 5 秒会让待机功耗略增（CPU 每 5 秒唤醒约百毫秒）。
- 若彻底断电重启：`stopped=false` 时 BOOT_COMPLETED 正常投递，链路不受影响。
- 重装 APK 仍须跑 `tools/provision-tv.ps1`（重授无障碍 + 设备管理员 + 启动守护）。

---

## 2026-11-09 推翻上一版：待机「主动退出」来不及，改为「白名单 + 零进程唤醒包」

### 上一版为什么失效
`2026-11-08` 的「熄屏后 400ms 主动退出」只在**部分**待机里成立。用户补充复现路径为
「**答题完成、主页出现倒计时后**反复开关机」，重新抓 am_kill 发现：

```
power_screen_broadcast_send（熄屏）
同一秒  PowerManagerService: killAllThirdApp → Force stopping com.kidslock.tv (from pid 561)
同一秒  PowerManagerService: killAllThirdApp → Force stopping com.kidslock.guard
```

清理器在**熄屏广播的同一秒**就把所有第三方应用 force-stop，包被置 `stopped=true`。
任何「收到 SCREEN_OFF 再自己退出」的策略都跑不过它；闹钟被清、静态广播不再投递、
`SCREEN_ON` 本身又是 `FLAG_RECEIVER_REGISTERED_ONLY`（`dumpsys activity broadcasts`
里 `flg=0x50200010`），冷进程的静态 receiver 永远收不到，adb 也伪造不了
（`SecurityException: not allowed to send broadcast android.intent.action.SCREEN_ON from uid=2000`）。

### 现在这套（三条腿，缺一条就复发）
1. **省电白名单**：`cmd deviceidle whitelist +<pkg>`、`cmd appops set <pkg>
   RUN_ANY_IN_BACKGROUND allow`、`am set-standby-bucket <pkg> active`，三个包都加。
   加完日志里不再出现 `Force stopping com.kidslock.guard`，待机常驻 `stopped=false`。
2. **守护包待机常驻**，靠**动态注册**的 SCREEN_ON 立刻拉活（动态注册不受
   REGISTERED_ONLY 限制）。守护包里的闹钟已全部删除——待机闹钟只会把进程叫醒再被杀。
3. **零进程唤醒包 `com.kidslock.wake`**（targetSdk 25、无前台服务、无常驻组件）：
   待机期间进程数恒为 0 → 不会进 `stopped`；亮屏时收到可达的普通广播（flg=0x10）后
   `startActivity(LockActivity)` 把主应用带回前台，再显式广播拉守护包，然后 800ms 自杀
   回到零进程。实测能送达的广播：
   `com.xiaomi.miplay.action.PLAY_VIDEO_CHANGE`、`com.xiaomi.miplay.action.screensaver`、
   `com.xiaomi.miplay.intent.action.lock_screen`、`mitv.exit.xiaoai_mode`、
   `mitv.goto.xiaoai_mode`、`mtk.intent.notify`、`PATCHWALL_START_COMPLETED`。
   自检用自定义 `com.kidslock.wake.PING`（受保护广播 adb 发不出去）。

补充：`AppsRelaunchController: Refused to start foreground service ...
caller=com.kidslock.tv, isCallerSystem=false` —— 小米拒绝后台应用起 FGS，
所以唤醒包必须**先 startActivity**，不能只 startService。

### 副产物 bug（0.3.3 修）
应用被拉起来后虽然活了，但**回到答题页**：`DeviceLink.onBound()` 在进程重启后
会重调 `SessionController.completeLocalSetup()`，而它无条件 `beginRound()`
（`commitLockState(true, 0)`）；`onChildrenUpdated()` 在档案首次同步时也会 `beginRound()`。
两处都会把已落盘的观看时段清零。改为：已有会话时走 `start()` 的续看判定 / 只 `publish()`，
仅首次配置或真正换人时才重开一轮。

### 验收（0.3.3 / guard 1.3.0 / wake 1.0.0，小米电视 192.168.1.100）
真实答题进入观看期后，电源键开关机 8 轮 + 4 轮：
```
c1..c4  sleep(rem=a) → wake(rem=b) locked=false chip=1 main=[非空]   // a==b，熄屏不扣时间
```
唤醒后右上角挂件正常显示 `09:00 → 05:09`，时长连续、不断档、不重启回合。
