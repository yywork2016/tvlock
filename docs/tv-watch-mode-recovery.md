# 答对解锁后「应用彻底挂了」——根因与修复（TV 0.3.6 / versionCode 18）

2026-11-09 实机定位。家长反馈：答题答对、进入观看期后，时间到了不再弹回答题页，
应用像是彻底死掉；反复开关电视也不恢复。

## 现象复现（修复前，0.3.5）

```
21:55:25.909  ActivityTaskManager: moveTaskToBack: Task{... com.kidslock.tv}
21:55:26.021  ActivityManager: Force stopping com.kidslock.tv ... from pid 570
21:55:26.050  MitvWindowManager: com.kidslock.tv has system window,so kill it.
```

答对 → 解锁 → 退后台，112ms 后整个包被 force-stop（`stopped=true`）。
之后闹钟被清、静态广播不再投递，观看期结束无人拉起答题页。

## 三层根因

### 1. 观看期挂着倒计时悬浮窗 → 被清理器强停

`LockOverlayService` 在 UNLOCKED 阶段往 WindowManager 加了一个
`TYPE_APPLICATION_OVERLAY` 的剩余时间挂件（`type = 2038`）。小米的
`MitvWindowManager` 把「退到后台仍持有 system window」当作清理条件，
`moveTaskToBack` 之后 112ms 就 force-stop 整个包。

`force-stop` 会：清空全部闹钟、把包置 `stopped=true`（此后连
`FLAG_INCLUDE_STOPPED_PACKAGES` 的显式广播也收不到，只剩重启后的
`BOOT_COMPLETED` 这类受保护广播）。

### 2. 前台服务升不起来 → 进程退后台 10 秒被冻结

```
AppsRelaunchController: Refused to start foreground service(startServiceLocked):
    caller=com.kidslock.tv, isCallerSystem=false
AppsRelaunchController: Refused to start foreground service(setServiceForegroundLocked)
ActivityManager: freezing 1319 com.kidslock.tv
```

这台机器上 `startForeground` / `startForegroundService` 一律被拒（应用在前台时也一样）。
没有前台服务，进程退到后台就是普通 cached 进程，10 秒后被 `ActivityManager: freezing`
冻住，服务里的 500ms tick 停摆——倒计时不再推进，归零时刻永远不到。

### 3. 无障碍授权被周期性清空 → 失去系统绑定

```
settings get secure enabled_accessibility_services  →  null
settings get secure accessibility_enabled          →  0
```

授权在时系统会绑定 `LockAccessibilityService`，进程 oomAdj 不是 cached，不会被冻。
小米会周期性把它清空（guard 包早有同样注释，这次测到主应用侧的后果）。

### 附加：熄屏时被系统主动强停

```
goToSleepByMitv processShortPressDefineBehavior
PowerManagerService: goToSleep reason:8 callingpackage:com.xiaomi.mitv.settings
ActivityManager: Force stopping com.kidslock.tv ... from pid 24362   ← 设置应用
```

遥控器关电视（STR）的同一瞬间，`com.xiaomi.mitv.settings` 主动 force-stop 第三方应用。
原先「熄屏后 400ms 主动退出以保住 stopped=false」的策略根本来不及。
唤醒时 `SCREEN_ON` 是 `FLAG_RECEIVER_REGISTERED_ONLY`，静态注册收不到，
于是只剩 60 秒一次的看门狗闹钟兜底——家长感受就是「开电视后应用不回来了」。

## 修复

| # | 改动 | 目的 |
|---|------|------|
| 1 | 观看期不再加悬浮窗，剩余时间写进前台服务通知（`updateWatchNotification`） | 去掉 force-stop 触发条件 |
| 2 | `applyWatchMode(true)` 先 `prepareWatchMode()` 摘掉所有 overlay，再 `startForegroundService`，300ms 后才 `moveTaskToBack` | 摘窗 + 抢在可见时升服务 |
| 3 | 新增 `core/AccessibilityGuard.kt`（Manifest 加 `WRITE_SECURE_SETTINGS`，装机脚本 `pm grant`）：App 启动、服务每 30 秒、看门狗/守护包回调各补一次 | 授权掉线自动补回，进程保持系统绑定不被冻结 |
| 4 | 新增主应用侧 `service/WakeReceiver.kt`：静态接收小米私有广播（`mitv.action.STR_BOOT_COMPLETED`、`mitv.exit.xiaoai_mode`、`com.xiaomi.miplay.action.screensaver` 等 12 条） | 不依赖中间包，唤醒即拉起服务 |
| 5 | 唤醒包 `WakeReceiver`：`!isInteractive` 时不启动任何东西，自毁延迟 800ms → 250ms | 避免熄屏瞬间被一起 force-stop（stopped=true 会断掉整条链） |

## 实测结果（0.3.6 / 18）

真实答题链路（连对 2 题解锁）：

```
答对前 pid=30387 → 答对后 40 秒 pid 仍是 30387
locked=false remaining_seconds=580，前台回到电视首页
logcat 无 Force stopping / has system window / am_kill
```

| 场景 | 结果 |
|------|------|
| 观看期 60 秒到点 | `locked=true remaining=0`，LockActivity 回到前台（pid 未变） |
| 观看期中途关屏 + 唤醒 | 进程恢复（新 pid），`locked=false`，剩余时长续上（300 → 290）不重置 |
| 观看期关屏唤醒后再到点 | 正常弹回答题页 |
| 连续开关机 × 6（LOCKED 态） | 每轮唤醒后 8 秒内回到答题页；唤醒包 `stopped` 始终 false |
| 无障碍被手工清空 | App 启动 3 秒内自动补回（`KidsLockA11y: 补回无障碍条目`） |
| 前台服务 | 仍被 `AppsRelaunchController` 拒绝（机型限制），但已不影响：进程靠无障碍绑定保活，tick 正常 |

## 复测命令

```bash
export MSYS_NO_PATHCONV=1
T=192.168.1.100:5555

# 进程是否活着 / 是否被冻结
adb -s $T shell "pidof com.kidslock.tv; dumpsys activity services com.kidslock.tv | grep isForeground"
adb -s $T logcat -d | grep -iE "Force stopping com.kidslock|freezing .*kidslock|has system window"

# 无障碍授权是否还在
adb -s $T shell "settings get secure enabled_accessibility_services; settings get secure accessibility_enabled"

# 三个包的 stopped 状态（stopped=true 就只能等重启的 BOOT_COMPLETED）
for p in com.kidslock.tv com.kidslock.guard com.kidslock.wake; do
  echo -n "$p: "; adb -s $T shell "dumpsys package $p | grep 'User 0:' | grep -o 'stopped=[a-z]*'"
done
```

## 踩过的坑

- **悬浮窗必须摘干净再退后台**：tick 循环里的 `removeView` 与 `moveTaskToBack` 并发，
  实测 112ms 就被强停，tick 还没轮到。必须由 Activity 在退后台前同步调用。
- **`postDelayed` 补帧/延迟启动都要有明确理由**：这次 300ms 延迟是为了让前台服务先起来，
  不是为了「补画面」。
- **不要把「进程在」当成「没被冻结」**：`pidof` 有值但 `ActivityManager: freezing` 之后
  tick 已经停了，倒计时不走、到点也不拉回。判据要看 `settings` 里的无障碍授权 + gfxinfo/审计日志。
- **守护包/唤醒包都会 stopped**：三包互相拉活的前提是至少有一个没被 force-stop。
  唤醒包必须保持「待机零进程」，否则熄屏瞬间就被清理器一起带走。
