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
