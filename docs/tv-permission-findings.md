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
