<#
.SYNOPSIS
    KidsLock 电视端一键装机：安装 APK、授予全部系统授权、启动并自检。

.DESCRIPTION
    把原本需要在电视上手动点四次的授权，改成在电脑上跑一条命令完成：
      1. 安装 / 覆盖安装主应用 APK
      2. 授予「使用情况访问」「悬浮窗」两项 AppOps 权限
      3. 开启无障碍服务（写入 secure settings）
      4. 尝试激活设备管理员（可选；部分 ROM 屏蔽 adb 激活，失败不影响锁定）
      5. 安装守护包 com.kidslock.guard（被杀后拉活）与唤醒包 com.kidslock.wake（零进程兜底）
      6. 把三个包加入省电白名单 / 后台活动放行 / 待机分组设为 active
      7. 可选：设置为设备所有者（Device Owner），获得系统级 kiosk
      8. 启动应用并输出各项授权与 stopped 状态

    重要：Android 不允许普通应用自行开启这些权限，所以必须经由 adb 完成。
    本脚本可重复执行，升级 APK 时重新跑一次即可。

.PARAMETER Ip
    电视的局域网 IP，例如 192.168.1.100（端口默认 5555）。

.PARAMETER Apk
    APK 路径，默认取 tv\app\build\outputs\apk\debug\app-debug.apk。

.PARAMETER Adb
    adb 可执行文件路径，默认自动查找 Android SDK 或 PATH。

.PARAMETER DeviceOwner
    额外把本应用设为设备所有者。注意：部分机型要求恢复出厂后、无任何账号时才能设置，
    设置成功后应用将无法直接卸载（需先 dpm remove-active-admin 或恢复出厂）。

.EXAMPLE
    .\tools\provision-tv.ps1 -Ip 192.168.1.100

.EXAMPLE
    .\tools\provision-tv.ps1 -Ip 192.168.1.100 -DeviceOwner
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [string]$Ip,

    [string]$Apk = "",
    [string]$Adb = "",
    [int]$Port = 5555,
    [int]$WaitSeconds = 40,
    [switch]$DeviceOwner
)

# 注意：这里故意用 Continue 而不是 Stop。
# adb 的进度信息（`* daemon not running...`、`Failed to write while dumping...`）全部写 stderr，
# 在 ErrorActionPreference=Stop 下会被 PowerShell 当成 NativeCommandError 直接中断脚本。
# 因此改为 Continue，并在每个关键步骤后显式校验返回值（安装结果用正则匹配、授权用 dumpsys 复核）。
$ErrorActionPreference = "Continue"
$package = "com.kidslock.tv"
$guardPackage = "com.kidslock.guard"
$wakePackage = "com.kidslock.wake"
$activity = "$package/.ui.LockActivity"
$a11yComponent = "$package/$package.service.LockAccessibilityService"
$adminComponent = "$package/$package.service.LockDeviceAdmin"

# 仓库根目录。注意：必须定义在这里，不能定义在函数里——函数内变量不对外可见。
$repo = Split-Path -Parent $PSScriptRoot

function Write-Step([string]$text) { Write-Host "`n== $text ==" -ForegroundColor Cyan }
function Write-Ok([string]$text) { Write-Host "  [OK]   $text" -ForegroundColor Green }
function Write-Warn([string]$text) { Write-Host "  [WARN] $text" -ForegroundColor Yellow }
function Write-Err([string]$text) { Write-Host "  [FAIL] $text" -ForegroundColor Red }

function Resolve-Adb {
    param([string]$explicitPath)
    if ($explicitPath) {
        if (-not (Test-Path $explicitPath)) { throw "找不到 adb：$explicitPath" }
        return (Resolve-Path $explicitPath).Path
    }
    $candidates = @(
        "$env:LOCALAPPDATA\Android\Sdk\platform-tools\adb.exe",
        "C:\Android\platform-tools\adb.exe"
    )
    foreach ($c in $candidates) {
        if (Test-Path $c) { return $c }
    }
    $cmd = Get-Command adb.exe -ErrorAction SilentlyContinue
    if ($cmd) { return $cmd.Source }
    throw "未找到 adb.exe，请用 -Adb 指定路径，或先安装 Android SDK platform-tools。"
}

function Resolve-Apk {
    param([string]$explicitPath)
    if ($explicitPath) {
        if (-not (Test-Path $explicitPath)) { throw "找不到 APK：$explicitPath" }
        return (Resolve-Path $explicitPath).Path
    }
    $repo = Split-Path -Parent $PSScriptRoot
    $default = Join-Path $repo "tv\app\build\outputs\apk\debug\app-debug.apk"
    if (-not (Test-Path $default)) {
        throw "默认 APK 不存在：$default`n请先执行 gradlew assembleDebug，或用 -Apk 指定。"
    }
    return (Resolve-Path $default).Path
}

$adbExe = Resolve-Adb -explicitPath $Adb
$apkPath = Resolve-Apk -explicitPath $Apk
$target = "${Ip}:${Port}"

Write-Step "环境"
Write-Ok "adb : $adbExe"
Write-Ok "apk : $apkPath"
Write-Ok "目标: $target"

& $adbExe start-server 2>&1 | Out-Null

Write-Step "连接电视"
& $adbExe connect $target 2>&1 | Out-Null
$connected = $false
for ($i = 0; $i -lt $WaitSeconds; $i++) {
    $line = (& $adbExe devices) -split "`n" | Where-Object { $_ -match [regex]::Escape($target) }
    if ($line -match "\sdevice$") { $connected = $true; break }
    if ($line -match "unauthorized") {
        Write-Warn "电视未授权：请在屏幕上勾选「一律允许」并点确定，脚本继续等待…"
    }
    Start-Sleep -Seconds 1
}
if (-not $connected) {
    throw "连接失败。请确认：电视已开机、已开启 ADB 调试、与本机同一局域网、屏幕上已允许调试授权。"
}
Write-Ok "已连接"

Write-Step "安装 APK（覆盖安装，授予运行时权限）"
$model = ((& $adbExe -s $target shell getprop ro.product.model) | Out-String).Trim()
Write-Ok "机型：$model"
$install = & $adbExe -s $target install -r -g -t $apkPath 2>&1 | Out-String
if ($install -match "Success") {
    Write-Ok "安装成功"
} elseif ($install -match "INSTALL_FAILED_VERSION_DOWNGRADE") {
    Write-Warn "版本降级被拒绝。如需强制降级，先卸载（会清空本地数据）：adb uninstall $package"
    throw "安装失败：$install"
} else {
    throw "安装失败：$install"
}

# 先启动应用：am force-stop 会被系统清掉无障碍授权，所以后续一律不再 force-stop。
Write-Step "启动应用"
& $adbExe -s $target shell am start -n $activity 2>&1 | Out-Null
Start-Sleep -Seconds 3
$pidText = ((& $adbExe -s $target shell pidof $package) | Out-String).Trim()
if ($pidText) { Write-Ok "进程已启动 pid=$pidText" } else { Write-Warn "进程未启动，界面可能仍在初始化" }

Write-Step "授予增强权限"
& $adbExe -s $target shell appops set $package GET_USAGE_STATS allow | Out-Null
# 小米电视会周期性把 enabled_accessibility_services 清成 null。授权掉线后系统不再
# 绑定本应用的无障碍服务，进程退化成普通 cached 进程，10 秒后被 freezing：服务
# tick 停摆，观看倒计时不走、归零也不拉回答题页（家长看到「答对以后应用彻底挂了」）。
# 给主应用同一个 development 级权限，让它自己把授权补回来；失败时静默降级。
& $adbExe -s $target shell pm grant $package android.permission.WRITE_SECURE_SETTINGS 2>&1 | Out-Null
$secureSettings = ((& $adbExe -s $target shell dumpsys package $package) | Out-String)
if ($secureSettings -match "WRITE_SECURE_SETTINGS") {
    Write-Ok "无障碍自愈权限已授予"
} else {
    Write-Warn "WRITE_SECURE_SETTINGS 未授予，无障碍掉线后无法自愈（依赖守护包）"
}
& $adbExe -s $target shell appops set $package SYSTEM_ALERT_WINDOW allow | Out-Null
Write-Ok "使用情况访问 / 悬浮窗已放行"

Write-Step "开启无障碍服务"
& $adbExe -s $target shell settings put --user 0 secure enabled_accessibility_services $a11yComponent | Out-Null
& $adbExe -s $target shell settings put --user 0 secure accessibility_enabled 1 | Out-Null
$enabledA11y = ((& $adbExe -s $target shell settings get secure enabled_accessibility_services) | Out-String).Trim()
if ($enabledA11y -match [regex]::Escape($package)) {
    Write-Ok "无障碍已启用"
} else {
    Write-Warn "系统未接受无障碍设置（部分 ROM 需手动开启）"
}

Write-Step "激活设备管理员（防卸载；注意不能防小米清理器 force-stop，见下方守护包）"
# 部分 ROM（如小米电视）会返回 Success 但实际未写入，所以一律以 dumpsys 为准。
# 2026-11-08 实证：设备管理员激活状态下小米仍会 force-stop（管理员只保证防卸载）；
# 「解锁进入观看期后不再拉起」问题由下方独立守护包 com.kidslock.guard 解决。
& $adbExe -s $target shell dpm set-active-admin $adminComponent 2>&1 | Out-Null
$adminDump = ((& $adbExe -s $target shell dumpsys device_policy) | Out-String)
$adminActive = $adminDump -match [regex]::Escape($package)
if ($adminActive) {
    Write-Ok "设备管理员已激活（可防卸载）"
} else {
    Write-Warn "设备管理员未生效：该系统 ROM 屏蔽 adb 激活，可忽略；不影响锁屏与拦截"
}

Write-Step "安装守护包（独立 APK：主应用被小米 force-stop 后自动拉活）"
# 参考开源项目 StudyOnTV 的保活思路并自动化：force-stop 只针对主包，
# 守护包的前台服务循环向 KeepAliveReceiver 发显式广播（FLAG_INCLUDE_STOPPED_PACKAGES
# 可穿透 stopped state），拉活后主应用按「重启跟随」续接观看时长。
$guardPath = Join-Path $repo "tv\guard\build\outputs\apk\debug\guard-debug.apk"
if (Test-Path $guardPath) {
    $guardInstall = & $adbExe -s $target install -r -g -t $guardPath 2>&1 | Out-String
    if ($guardInstall -match "Success") {
        # 一次性授予写系统设置：小米电视会周期性撤销无障碍授权，守护包靠它自动补回。
        # 该权限随覆盖安装保留，只需授权一次；失败时守护包降级为不补授权。
        & $adbExe -s $target shell pm grant $guardPackage android.permission.WRITE_SECURE_SETTINGS 2>&1 | Out-Null
        & $adbExe -s $target shell am broadcast -n "$guardPackage/.GuardReceiver" -a com.kidslock.guard.WAKE | Out-Null
        Write-Ok "守护包已安装并启动（每 15 秒巡检 + 无障碍授权自愈）"
    } else {
        Write-Warn "守护包安装失败：$guardInstall"
    }
} else {
    Write-Warn "未找到守护包 APK（guard-debug.apk），先执行 gradlew :guard:assembleDebug；缺少它时主应用被杀后不会自动恢复"
}

Write-Step "安装唤醒包（零进程兜底：待机不占进程，亮屏广播一到即冷启动主应用）"
# 2026-11-09 实证：熄屏（STR 待机）的同一秒 PowerManagerService 就会 killAllThirdApp
# 把主应用和带前台服务的守护包一起 force-stop，包被置 stopped=true，闹钟被清、
# 静态广播不再投递——所以「带进程的保活」在这台机器上必然失效。
# 兜底方案是一个 targetSdk=25、无任何常驻组件的 APK：待机期间进程数为 0，不会被判为
# 需清理的第三方应用，因此不会进入 stopped；亮屏时订阅的普通广播可以直接冷启动它，
# 它再 startActivity 把主应用带回前台（顺带唤醒守护包）。
$wakePath = Join-Path $repo "tv\wake\build\outputs\apk\debug\wake-debug.apk"
if (Test-Path $wakePath) {
    $wakeInstall = & $adbExe -s $target install -r -g -t $wakePath 2>&1 | Out-String
    if ($wakeInstall -match "Success") {
        & $adbExe -s $target shell appops set $wakePackage SYSTEM_ALERT_WINDOW allow | Out-Null
        Write-Ok "唤醒包已安装"
    } else {
        Write-Warn "唤醒包安装失败：$wakeInstall"
    }
} else {
    Write-Warn "未找到唤醒包 APK（wake-debug.apk），先执行 gradlew :wake:assembleDebug；缺少它时待机被强停后无法自愈"
}

Write-Step "关闭省电管控（关键：不加白名单，熄屏必被清理器强停）"
# 三项缺一不可，实测缺任意一项都会重新出现「反复开关机后不再拉起」：
#   1. deviceidle whitelist    —— 允许待机期间不被判定为需清理
#   2. RUN_ANY_IN_BACKGROUND   —— 允许后台活动（否则受限后前台服务起不来）
#   3. standby-bucket active   —— 应用待机分组设为「活跃」，避免进入 rare/restricted
# 加入后 dumpsys 里不再是 Force stopping，守护包能做到 stopped=false 常驻，
# 从而保住「动态注册的 SCREEN_ON」这条最快的唤醒通道。
foreach ($p in @($package, $guardPackage, $wakePackage)) {
    & $adbExe -s $target shell cmd deviceidle whitelist "+$p" 2>&1 | Out-Null
    & $adbExe -s $target shell cmd appops set $p RUN_ANY_IN_BACKGROUND allow 2>&1 | Out-Null
    & $adbExe -s $target shell am set-standby-bucket $p active 2>&1 | Out-Null
}
$idleWhite = ((& $adbExe -s $target shell cmd deviceidle whitelist) | Out-String)
$whiteOk = ($idleWhite -match [regex]::Escape($guardPackage)) -and ($idleWhite -match [regex]::Escape($wakePackage))
if ($whiteOk) {
    Write-Ok "三个包均已加入省电白名单"
} else {
    Write-Warn "省电白名单未完全生效，请检查 ROM 是否屏蔽 cmd deviceidle"
}


if ($DeviceOwner) {
    Write-Step "设置设备所有者（可选项，通常需要恢复出厂且无账号）"
    $doOut = & $adbExe -s $target shell dpm set-device-owner $adminComponent 2>&1 | Out-String
    if ($doOut -match "Success") {
        Write-Ok "设备所有者已设置，锁定期将启用系统级 kiosk"
    } else {
        Write-Warn ("未能设为设备所有者：" + $doOut.Trim())
    }
}

Write-Step "刷新界面"
# 再次 am start 触发 onResume，让权限状态马上刷新（不要用 force-stop）。
& $adbExe -s $target shell am start -n $activity 2>&1 | Out-Null
Start-Sleep -Seconds 2

Write-Step "自检"
$overlay = ((& $adbExe -s $target shell appops get $package SYSTEM_ALERT_WINDOW) | Out-String)
$usage = ((& $adbExe -s $target shell appops get $package GET_USAGE_STATS) | Out-String)
$a11y = ((& $adbExe -s $target shell settings get secure enabled_accessibility_services) | Out-String)
$owners = ((& $adbExe -s $target shell dpm list owners) | Out-String)
$version = ((& $adbExe -s $target shell dumpsys package $package) | Select-String -Pattern "versionName=" | Select-Object -First 1)

$wakeVersion = ((& $adbExe -s $target shell dumpsys package $wakePackage) | Select-String -Pattern "versionName=" | Select-Object -First 1)
$guardStopped = ((& $adbExe -s $target shell dumpsys package $guardPackage) | Select-String -Pattern "stopped=" | Select-Object -First 1)
$wakeStopped = ((& $adbExe -s $target shell dumpsys package $wakePackage) | Select-String -Pattern "stopped=" | Select-Object -First 1)

$rows = @(
    [pscustomobject]@{ 项目 = "悬浮窗（可选）"; 状态 = if ($overlay -match "allow") { "已开启" } else { "未开启" } },
    [pscustomobject]@{ 项目 = "使用情况访问（可选）"; 状态 = if ($usage -match "allow") { "已开启" } else { "未开启" } },
    [pscustomobject]@{ 项目 = "无障碍服务（必需）"; 状态 = if ($a11y -match [regex]::Escape($package)) { "已开启" } else { "未开启" } },
    [pscustomobject]@{ 项目 = "设备管理员（可选）"; 状态 = if ($adminActive) { "已激活" } else { "未激活" } },
    [pscustomobject]@{ 项目 = "设备所有者（可选）"; 状态 = if ($owners -match [regex]::Escape($package)) { "已启用" } else { "未启用" } },
    [pscustomobject]@{ 项目 = "省电白名单（必需）"; 状态 = if ($whiteOk) { "已加入" } else { "未加入" } },
    [pscustomobject]@{ 项目 = "守护包 stopped"; 状态 = if ("$guardStopped" -match "stopped=false") { "正常(false)" } else { "需唤醒(false 为佳)" } },
    [pscustomobject]@{ 项目 = "唤醒包 stopped"; 状态 = if ("$wakeStopped" -match "stopped=false") { "正常(false)" } else { "待亮屏后自愈" } }
)
$rows | Format-Table -AutoSize | Out-String | Write-Host

if ($version) { Write-Host "  当前版本：$version" }
Write-Host "`n装机完成。若电视重启后 ADB 被系统关闭，需要重新打开 ADB 调试再跑本脚本。" -ForegroundColor Cyan
