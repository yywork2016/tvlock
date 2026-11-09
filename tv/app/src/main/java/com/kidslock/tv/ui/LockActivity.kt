package com.kidslock.tv.ui

import android.Manifest
import android.app.ActivityManager
import android.app.AppOpsManager
import android.app.admin.DevicePolicyManager
import android.content.Intent
import android.content.pm.PackageManager
import android.net.ConnectivityManager
import android.net.NetworkCapabilities
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.os.Process
import android.os.SystemClock
import android.provider.Settings
import android.util.Log
import android.view.KeyEvent
import android.view.ViewGroup
import android.view.WindowManager
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.background
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.unit.dp
import androidx.core.app.ActivityCompat
import androidx.core.content.ContextCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import com.kidslock.tv.BuildConfig
import com.kidslock.tv.core.AppGraph
import com.kidslock.tv.core.AuditLog
import com.kidslock.tv.core.Children
import com.kidslock.tv.core.FeedbackKind
import com.kidslock.tv.core.LockPhase
import com.kidslock.tv.session.PinResult
import com.kidslock.tv.service.LockAccessibilityService
import com.kidslock.tv.service.LockDeviceAdmin
import com.kidslock.tv.service.LockOverlayService
import com.kidslock.tv.ui.screens.ChildSelectScreen
import com.kidslock.tv.ui.screens.ParentGateOverlay
import com.kidslock.tv.ui.screens.ParentPanelScreen
import com.kidslock.tv.ui.screens.ParentPausedScreen
import com.kidslock.tv.ui.screens.PairingScreen
import com.kidslock.tv.ui.screens.QuizScreen
import com.kidslock.tv.ui.screens.TodayEndScreen
import kotlinx.coroutines.delay
import kotlinx.coroutines.withTimeoutOrNull
import com.kidslock.tv.ui.theme.KidsLockColors
import com.kidslock.tv.ui.theme.KidsLockTheme

/**
 * 唯一的锁屏界面（S0/S1/S2/S4/S5）。
 *
 * 按钮与页面都按电视遥控器设计：方向键移动、OK 键确认；
 * 锁屏期间消费返回键，HOME 键无法拦截但会在 2 秒内重新覆盖。
 */
class LockActivity : ComponentActivity() {

    private var parentGate by mutableStateOf(false)
    private var parentPanel by mutableStateOf(false)
    private var pendingChildId by mutableStateOf<String?>(null)
    private var gateError by mutableStateOf<String?>(null)
    private var pairingCode by mutableStateOf("")
    private var overlayGranted by mutableStateOf(false)
    private var usageGranted by mutableStateOf(false)
    private var accessibilityGranted by mutableStateOf(false)
    private var deviceAdminActive by mutableStateOf(false)
    private var deviceOwnerActive by mutableStateOf(false)

    /** 「逐项引导」是否进行中：从系统设置页返回后结束引导。 */
    private var guideActive = false

    /** 观看期窗口模式是否生效（透明 + 不抢焦点 + 不拦按键）。 */
    private var watchMode = false

    /** 手动刷新配对码的剩余冷却秒数，避免连点把服务端打成限流。 */
    private var refreshCooldown by mutableStateOf(0)

    /** 答题页当前选中的选项下标，由 dispatchKeyEvent 维护。 */
    private val quizSelectedState = mutableIntStateOf(0)
    private var quizSelected: Int
        get() = quizSelectedState.intValue
        set(value) {
            quizSelectedState.intValue = value
        }

    /** 上一次方向键被接受的时刻，用于给长按连发限速。 */
    private var lastQuizKeyAt = 0L

    private val menuHandler = Handler(Looper.getMainLooper())
    private val menuLongPress = Runnable { openParentGate(null) }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        hideSystemBars()

        AppGraph.init(applicationContext)
        AppGraph.startNetwork()
        pairingCode = AppGraph.config.currentPairingCode()
        refreshPermissions()
        requestNotificationPermission()
        LockOverlayService.start(this)

        setContent {
            KidsLockTheme {
                LockContent()
            }
        }
        window.decorView.post { requestComposeFocus() }
    }

    /**
     * 让 ComposeView 拿到 Android 视图焦点。
     *
     * 冷启动/从别的应用切回来时，窗口有焦点但 ComposeView 没有视图焦点，
     * 第一次按键会被用来抢焦点，表现为「按 OK 没反应」「看不到橙色选中框」。
     */
    private fun requestComposeFocus() {
        val content = findViewById<ViewGroup>(android.R.id.content) ?: return
        if (content.childCount == 0) return
        val child = content.getChildAt(0)
        if (!child.hasFocus()) {
            child.requestFocus()
        }
    }

    // 这里刻意不手动 invalidate。
    //
    // 曾经为了防「改了状态画面不动」，在按键时补过一刀 window.decorView.invalidate()，
    // 还试过 postDelayed(50) 再补一帧。实机对比下来：加与不加，帧数完全一样
    // （都是「一次按键一帧、40ms」），这一刀并没有真的解决问题；而按
    // 「按键 → 组合 → 绘制」的顺序看，它反而可能在组合之前先把当前帧占掉
    // （那一帧画的是旧内容），把重组后真正该画的帧挤到下一轮去。
    // 补延迟的那一版更糟：等于把画面推迟 50ms 才更新，正是要修的「慢半拍」。
    // 现在只让 Compose 自己标脏，实测一次按键一帧、40ms，家长确认「一按就动」。

    override fun onResume() {
        super.onResume()
        AppGraph.lockActivityVisible = true
        AppGraph.clearReassertSuppression()
        refreshPermissions()
        syncLockTask(AppGraph.session.ui.value.phase)
        refreshCooldown = (AppGraph.config.pairingRotateRemainMillis() / 1000).toInt()
        if (guideActive) resumeGuide()
        pairingCode = AppGraph.config.currentPairingCode()
        window.decorView.post { requestComposeFocus() }
        applyWatchMode(
            AppGraph.session.ui.value.phase == LockPhase.UNLOCKED ||
                AppGraph.session.ui.value.phase == LockPhase.QUIET
        )
    }

    /**
     * 窗口每次真正拿到焦点时都补一次视图焦点。
     * 从系统设置、系统面板、其他应用回来时，窗口焦点回来了但 ComposeView 不一定有，
     * 第一次按键会被用来抢焦点，表现为「按 OK 没反应」。
     */
    override fun onWindowFocusChanged(hasFocus: Boolean) {
        super.onWindowFocusChanged(hasFocus)
        if (hasFocus) window.decorView.post { requestComposeFocus() }
    }

    override fun onPause() {
        super.onPause()
        AppGraph.lockActivityVisible = false
        if (AppGraph.session.ui.value.phase.enforcesLock) {
            AppGraph.requestReassert("activity_pause", 1500L)
        }
    }

    override fun onUserLeaveHint() {
        super.onUserLeaveHint()
        if (AppGraph.session.ui.value.phase.enforcesLock) {
            AppGraph.requestReassert("home_key", 1200L)
        }
    }

    override fun onDestroy() {
        menuHandler.removeCallbacksAndMessages(null)
        AppGraph.parentUiOpen = false
        super.onDestroy()
    }

    override fun dispatchKeyEvent(event: KeyEvent): Boolean {
        if (handleQuizKey(event)) return true
        when (event.keyCode) {
            KeyEvent.KEYCODE_MENU -> {
                if (event.action == KeyEvent.ACTION_DOWN && event.repeatCount == 0) {
                    menuHandler.postDelayed(menuLongPress, MENU_LONG_PRESS_MILLIS)
                } else if (event.action == KeyEvent.ACTION_UP) {
                    menuHandler.removeCallbacks(menuLongPress)
                }
                return true
            }

            KeyEvent.KEYCODE_BACK -> {
                if (event.action == KeyEvent.ACTION_UP) {
                    if (parentGate) {
                        closeParentGate()
                    } else if (parentPanel) {
                        parentPanel = false
                    }
                }
                return true
            }
        }
        return super.dispatchKeyEvent(event)
    }

    /**
     * 答题页的方向键与 OK 键直接在 Activity 层处理。
     *
     * 这台电视上 Compose 的可聚焦节点在冷启动、切回前台后经常拿不到焦点
     * （首次按键只用来抢焦点），表现为「按了方向键选中框不动」「按 OK 有时没反应」。
     * 电视应用的通行做法是把按键收在 Activity 里自己维护选中下标，
     * 不依赖视图焦点，行为确定。
     */
    private fun handleQuizKey(event: KeyEvent): Boolean {
        val ui = AppGraph.session.ui.value
        if (ui.phase != LockPhase.LOCKED) return false
        if (parentGate || parentPanel) return false
        if (ui.feedback != FeedbackKind.NONE) return false
        val optionCount = ui.question?.options?.size ?: 0
        if (optionCount == 0) return false

        val isDpad = when (event.keyCode) {
            KeyEvent.KEYCODE_DPAD_LEFT, KeyEvent.KEYCODE_DPAD_RIGHT,
            KeyEvent.KEYCODE_DPAD_UP, KeyEvent.KEYCODE_DPAD_DOWN,
            KeyEvent.KEYCODE_DPAD_CENTER, KeyEvent.KEYCODE_ENTER,
            KeyEvent.KEYCODE_NUMPAD_ENTER -> true
            else -> false
        }
        if (!isDpad) return false
        if (DEBUG_KEYS) {
            Log.d(
                "KidsLockKey",
                "code=${event.keyCode} action=${event.action} repeat=${event.repeatCount} " +
                    "lag=${SystemClock.uptimeMillis() - event.eventTime}ms sel=$quizSelected"
            )
        }

        // 在「按下」时就响应，不再等抬起。之前只在 ACTION_UP 移动，有两个实际后果：
        //  1) 按住方向键不放时系统只连续发 ACTION_DOWN（repeatCount 递增），抬起前
        //     画面完全不动，手感就是「按了不灵敏」；
        //  2) 只要抬起事件丢一次（窗口切换、系统面板、遥控器抖动），这次按键就白按，
        //     表现为「有时干脆不刷新」。
        // 长按连发按 REPEAT_STEP_MILLIS 限速，避免一次按压冲出去好几格。
        when (event.action) {
            KeyEvent.ACTION_DOWN -> {
                val now = SystemClock.uptimeMillis()
                if (event.repeatCount == 0) {
                    lastQuizKeyAt = now
                } else if (now - lastQuizKeyAt < REPEAT_STEP_MILLIS) {
                    return true
                } else {
                    lastQuizKeyAt = now
                }
            }
            // 抬起不再做任何事，但要吞掉，避免 Compose 拿去做焦点移动。
            KeyEvent.ACTION_UP -> return true
            else -> return true
        }

        when (event.keyCode) {
            KeyEvent.KEYCODE_DPAD_LEFT -> if (quizSelected % 2 == 1) quizSelected -= 1
            KeyEvent.KEYCODE_DPAD_RIGHT -> if (quizSelected % 2 == 0 && quizSelected + 1 < optionCount) {
                quizSelected += 1
            }
            KeyEvent.KEYCODE_DPAD_UP -> if (quizSelected - 2 >= 0) quizSelected -= 2
            KeyEvent.KEYCODE_DPAD_DOWN -> if (quizSelected + 2 < optionCount) quizSelected += 2
            else -> AppGraph.session.answer(quizSelected)
        }
        return true
    }

    @Composable
    private fun LockContent() {
        val ui by AppGraph.session.ui.collectAsState()
        val linkState by AppGraph.link.state.collectAsState()

        // 无障碍服务靠这个标记决定要不要吞返回键，家长开着面板时必须放行。
        LaunchedEffect(parentGate, parentPanel) {
            AppGraph.parentUiOpen = parentGate || parentPanel
        }

        LaunchedEffect(ui.phase) {
            syncLockTask(ui.phase)
            if (ui.phase == LockPhase.UNLOCKED) {
                parentGate = false
                parentPanel = false
                pendingChildId = null
            }
            // 观看期不 finish 答题页：小米电视会在应用失去最后一个可见
            // Activity 后 force-stop 整个进程（2026-11-08 实证，77ms 内），
            // 看门狗/心跳/悬浮窗全部失效，观看期结束时无人拉起答题。
            // 也不能「退后台 + 留倒计时悬浮窗」：小米清理器把「后台持有
            // system window」当成清理条件（见 applyWatchMode 注释），
            // 所以退后台前必须先摘掉全部悬浮窗。
            //
            // 静默期（不在答题时段）同理退到后台，只是不显示倒计时挂件：
            // 家长要求的「其他时间静默关闭」不能变成「一开电视就黑屏」。
            applyWatchMode(ui.phase == LockPhase.UNLOCKED || ui.phase == LockPhase.QUIET)
        }

        // 冷却倒计时：每次变更后延迟 1 秒自减，归零即自动停止。
        LaunchedEffect(refreshCooldown) {
            if (refreshCooldown > 0) {
                delay(1000)
                refreshCooldown -= 1
            }
        }

        // 换题后选中框回到 A：避免下标越界，也避免停在上一题的位置。
        LaunchedEffect(ui.question?.id) {
            quizSelected = 0
        }

        Box(
            modifier = Modifier
                .fillMaxSize()
                .background(Brush.verticalGradient(listOf(KidsLockColors.bgDeep, KidsLockColors.bg)))
        ) {
            when (ui.phase) {
                LockPhase.PAIRING -> PairingScreen(
                    code = linkState.code.takeIf { it.isNotEmpty() } ?: pairingCode,
                    clientId = AppGraph.config.clientId,
                    linkState = linkState,
                    overlayGranted = overlayGranted,
                    usageGranted = usageGranted,
                    accessibilityGranted = accessibilityGranted,
                    deviceAdminActive = deviceAdminActive,
                    deviceOwnerActive = deviceOwnerActive,
                    onOpenOverlaySettings = { openOverlaySettings() },
                    onOpenUsageSettings = { openUsageSettings() },
                    onOpenAccessibilitySettings = { openAccessibilitySettings() },
                    onActivateDeviceAdmin = { activateDeviceAdmin() },
                    onStartPermissionGuide = { startPermissionGuide() },
                    onRefreshCode = {
                        if (refreshCooldown <= 0) {
                            refreshCooldown = 60
                            if (AppGraph.api.isConfigured()) {
                                AppGraph.link.refreshTicket()
                            } else {
                                pairingCode = AppGraph.config.rotatePairingCode()
                            }
                        }
                    },
                    onConfigureServer = { value -> AppGraph.link.applyServerUrl(value) },
                    refreshCooldownSeconds = refreshCooldown
                )

                LockPhase.CHILD_SELECT -> ChildSelectScreen(
                    children = Children.all,
                    defaultChildId = AppGraph.config.defaultChildId,
                    onPick = { childId -> handlePickChild(childId) }
                )

                LockPhase.LOCKED -> QuizScreen(
                    ui = ui,
                    showExplanation = AppGraph.config.explanationEnabled,
                    selectedState = quizSelectedState,
                    onPick = { index ->
                        // 触摸作答：先把选中框落到被点的选项，再提交。
                        quizSelected = index
                        AppGraph.session.answer(index)
                    },
                    onDismissWrong = { AppGraph.session.dismissWrongFeedback() }
                )

                LockPhase.TODAY_END -> TodayEndScreen(
                    ui = ui,
                    onParentPin = { openParentGate(null) }
                )

                LockPhase.PARENT_PAUSED -> ParentPausedScreen(
                    onParentPin = { openParentGate(null) }
                )

                LockPhase.UNLOCKED -> Unit

                // 静默期什么都不画：窗口已经退到后台，这里渲染任何东西都可能闪一下。
                LockPhase.QUIET -> Unit
            }

            // 平板/手机没有 MENU 键，家长入口改成「右上角长按 2.5 秒」。
            // 与电视端一致：不留可见入口、短按不响应，孩子不会误触。
            if (!parentGate && !parentPanel) {
                Box(
                    modifier = Modifier
                        .align(Alignment.TopEnd)
                        .size(96.dp)
                        .pointerInput(Unit) {
                            detectTapGestures(
                                onPress = {
                                    val released = withTimeoutOrNull(2500) { tryAwaitRelease() }
                                    if (released == null) openParentGate(null)
                                }
                            )
                        }
                )
            }

            if (parentGate) {
                ParentGateOverlay(
                    title = if (AppGraph.session.hasPin()) "请输入家长 PIN" else "家长 PIN 尚未设置",
                    hasPin = AppGraph.session.hasPin(),
                    errorText = gateError,
                    onCancel = { closeParentGate() },
                    onSubmit = { pin -> handlePinSubmit(pin) },
                    // 方案 §TV-10：PIN 只在手机端设置。绑定后电视端不再接受
                    // 「就地新设 PIN」，否则孩子先设一个就能把家长挡在外面。
                    blockedMessage = if (AppGraph.session.hasPin() || !AppGraph.config.isBound) {
                        null
                    } else {
                        "请打开家长小程序「我的 → 家长 PIN」设置 6 位数字，设置后会自动同步到这台电视。"
                    }
                )
            } else if (parentPanel) {
                ParentPanelScreen(
                    pairingCode = linkState.code.takeIf { it.isNotEmpty() } ?: pairingCode,
                    clientId = AppGraph.config.clientId,
                    online = isOnline(),
                    childName = ui.child?.name,
                    dailyUsedSeconds = ui.dailyUsedSeconds,
                    dailyLimitSeconds = ui.dailyLimitSeconds,
                    parentPaused = AppGraph.config.parentPaused,
                    overlayGranted = overlayGranted,
                    accessibilityGranted = accessibilityGranted,
                    deviceAdminActive = deviceAdminActive,
                    auditLines = AuditLog.recent(6),
                    onRefreshCode = { pairingCode = AppGraph.config.rotatePairingCode() },
                    onPause = {
                        AppGraph.session.pauseProtection()
                        parentPanel = false
                    },
                    onResume = {
                        AppGraph.session.resumeProtection()
                        parentPanel = false
                    },
                    onTempUnlock = {
                        AppGraph.session.parentUnlock(10)
                        parentPanel = false
                    },
                    onResetSettings = {
                        AuditLog.record("parent_reset_settings")
                        AppGraph.session.resetSettings()
                    },
                    onOpenOverlaySettings = { openOverlaySettings() },
                    onOpenAccessibilitySettings = { openAccessibilitySettings() },
                    onActivateDeviceAdmin = { activateDeviceAdmin() },
                    onClose = { closeParentPanel() }
                )
            }
        }
    }

    private fun handlePickChild(childId: String) {
        if (AppGraph.session.needsPinToSwitch(childId)) {
            openParentGate(childId)
        } else {
            AppGraph.session.chooseChild(childId)
        }
    }

    private fun openParentGate(childId: String?) {
        if (parentGate || parentPanel) return
        pendingChildId = childId
        gateError = null
        parentGate = true
        // 方案 §TV-10：入口必须不可见，但每一次进入都要留痕。
        AuditLog.record(if (childId != null) "parent_gate_switch_child" else "parent_gate_open")
    }

    private fun closeParentGate() {
        if (parentGate) AuditLog.record("parent_gate_cancel")
        parentGate = false
        pendingChildId = null
        gateError = null
    }

    private fun closeParentPanel() {
        AuditLog.record("parent_panel_exit")
        parentPanel = false
    }

    private fun handlePinSubmit(pin: String) {
        if (!AppGraph.session.hasPin()) {
            // 已绑定设备不接受本地设 PIN：等手机端下发，避免孩子抢设。
            if (AppGraph.config.isBound) {
                gateError = "PIN 需在家长小程序中设置"
                return
            }
            AppGraph.session.setPin(pin)
            AuditLog.record("parent_pin_created_locally")
            finishGateSuccess()
            return
        }
        when (val result = AppGraph.session.verifyPin(pin)) {
            PinResult.Ok -> finishGateSuccess()
            is PinResult.Wrong -> {
                AuditLog.record("parent_gate_wrong_pin")
                gateError = "PIN 错误，还有 ${result.attemptsLeft} 次机会"
            }
            is PinResult.LockedOut -> {
                gateError = "错误次数过多，请 ${result.secondsLeft / 60 + 1} 分钟后再试"
            }
            PinResult.NoPin -> gateError = null
        }
    }

    private fun finishGateSuccess() {
        parentGate = false
        gateError = null
        val childId = pendingChildId
        pendingChildId = null
        if (childId != null) {
            AuditLog.record("parent_child_switched")
            AppGraph.session.chooseChild(childId)
        } else {
            AuditLog.record("parent_panel_open")
            parentPanel = true
        }
    }

    private fun refreshPermissions() {
        overlayGranted = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
            Settings.canDrawOverlays(this)
        } else {
            true
        }
        val appOps = getSystemService(AppOpsManager::class.java)
        val mode = appOps?.checkOpNoThrow(
            AppOpsManager.OPSTR_GET_USAGE_STATS,
            Process.myUid(),
            packageName
        )
        usageGranted = mode == AppOpsManager.MODE_ALLOWED
        accessibilityGranted = LockAccessibilityService.isEnabled(this)
        deviceAdminActive = LockDeviceAdmin.isActive(this)
        deviceOwnerActive = LockDeviceAdmin.isDeviceOwner(this)
        if (deviceOwnerActive) {
            // 只有 DO 才能静默进入 kiosk；普通安装下这一步是空操作。
            LockDeviceAdmin.enableKiosk(this)
        }
    }

    /**
     * 逐项引导：只剩无障碍这一项（设备管理员在本机型被 ROM 屏蔽，降级为可选）。
     * 悬浮窗与使用情况访问属于增强项，缺少时自动降级，不打断家长。
     */
    private fun startPermissionGuide() {
        guideActive = !accessibilityGranted
        if (guideActive) openAccessibilitySettings()
    }

    /** 从系统设置页返回：无论是否开启都结束引导，避免把用户困在循环里。 */
    private fun resumeGuide() {
        guideActive = false
    }

    /** DO 模式下由系统强制 kiosk：HOME/BACK 直接被拦，不依赖无障碍。 */
    private fun syncLockTask(phase: LockPhase) {
        if (!deviceOwnerActive) return
        val manager = getSystemService(ActivityManager::class.java) ?: return
        val pinned = manager.lockTaskModeState != ActivityManager.LOCK_TASK_MODE_NONE
        val shouldPin = phase.enforcesLock
        if (shouldPin == pinned) return
        runCatching {
            if (shouldPin) startLockTask() else stopLockTask()
        }
    }

    private fun isOnline(): Boolean {
        val manager = getSystemService(ConnectivityManager::class.java) ?: return false
        val network = manager.activeNetwork ?: return false
        val capabilities = manager.getNetworkCapabilities(network) ?: return false
        return capabilities.hasCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET)
    }

    private fun openOverlaySettings() {
        val intent = Intent(
            Settings.ACTION_MANAGE_OVERLAY_PERMISSION,
            Uri.parse("package:$packageName")
        )
        AppGraph.suppressReassert()
        runCatching { startActivity(intent) }
    }

    private fun openUsageSettings() {
        AppGraph.suppressReassert()
        runCatching { startActivity(Intent(Settings.ACTION_USAGE_ACCESS_SETTINGS)) }
    }

    /**
     * 无障碍服务必须由用户在系统设置里手动开启（应用无法自行打开）。
     * 跳转后暂停「重新覆盖」，否则设置页会被锁屏页立刻盖掉。
     */
    private fun openAccessibilitySettings() {
        AppGraph.suppressReassert()
        runCatching { startActivity(Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS)) }
    }

    /** 申请设备管理员：激活后系统不允许直接卸载本应用。 */
    private fun activateDeviceAdmin() {
        AppGraph.suppressReassert()
        val intent = Intent(DevicePolicyManager.ACTION_ADD_DEVICE_ADMIN).apply {
            putExtra(DevicePolicyManager.EXTRA_DEVICE_ADMIN, LockDeviceAdmin.component(this@LockActivity))
            putExtra(
                DevicePolicyManager.EXTRA_ADD_EXPLANATION,
                "激活后孩子无法直接卸载「家庭电视管控助手」。应用不会锁屏、不会清除数据，家长可随时在系统设置中取消。"
            )
        }
        runCatching { startActivity(intent) }
    }

    /**
     * 观看期模式切换。
     *
     * watching = true：不 finish 答题页（2026-11-08 实证：小米电视在应用失去
     * 最后一个可见 Activity 后会 force-stop 整个进程，看门狗/心跳/悬浮窗全部
     * 失效，观看期结束时无人拉起答题），改为像 HOME 一样把本页退到后台。
     * Activity 与进程保持存活——LOCKED 阶段按 HOME 后退后台的进程在本机型上
     * 已被长期验证不会被清理。
     *
     * watching = false：由 LockOverlayService 的 tick 循环（每 500ms）发现
     * phase 离开 UNLOCKED，用 FLAG_ACTIVITY_REORDER_TO_FRONT 把本页拉回前台，
     * 原地继续出题，无需重建进程。
     *
     * 注意：不能用「透明窗口 + FLAG_NOT_FOCUSABLE」方案——电视上本应用仍是
     * 前台焦点应用，遥控器按键会派发给没有焦点窗口的应用，5 秒即 ANR
     * （2026-11-08 20:55:45 实证）。
     *
     * 退后台前必须先把悬浮窗摘掉。2026-11-09 21:55 实证（logcat）：
     *   moveTaskToBack  20:55:25.909
     *   Force stopping  20:55:26.021（112ms 后）
     *   MitvWindowManager: com.kidslock.tv has system window, so kill it
     * 也就是说「退到后台还挂着倒计时悬浮窗」会被小米清理器直接强停整个包，
     * 包 stopped 后闹钟/广播全失效，观看期结束没人拉起答题页——正是家长
     * 反馈的「答对以后应用彻底挂了」。倒计时因此改由前台服务通知承载。
     */
    private fun applyWatchMode(watching: Boolean) {
        if (watching == watchMode) return
        watchMode = watching
        if (watching) {
            // 与 tick 循环的 removeView 竞态：实测 112ms 就被强停，tick 还没轮到，
            // 所以这里同步摘一次。
            AppGraph.service?.prepareWatchMode()
            // 退后台之前先把前台服务升起来。
            // 2026-11-09 21:02 日志（0.3.6 实测）：
            //   AppsRelaunchController: Refused to start foreground service
            //   (startServiceLocked / setServiceForegroundLocked), isCallerSystem=false
            //   ActivityManager: freezing 1319 com.kidslock.tv   ← 退后台 10 秒后
            // 进程一旦变成 cached 就再也升不了前台，10 秒后被冻结，服务 tick 停摆：
            // 倒计时不走、归零也不拉回答题页，家长看到的就是「应用彻底挂了」。
            // 应用还可见时调用是可以起来的，所以先启动、宽限几百毫秒再退后台。
            LockOverlayService.start(this)
            window.decorView.postDelayed(
                { runCatching { moveTaskToBack(true) } },
                FOREGROUND_GRACE_MILLIS
            )
        }
    }

    private fun hideSystemBars() {
        WindowCompat.setDecorFitsSystemWindows(window, false)
        WindowInsetsControllerCompat(window, window.decorView).apply {
            hide(WindowInsetsCompat.Type.systemBars())
            systemBarsBehavior =
                WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
        }
    }

    private fun requestNotificationPermission() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) return
        val granted = ContextCompat.checkSelfPermission(
            this,
            Manifest.permission.POST_NOTIFICATIONS
        ) == PackageManager.PERMISSION_GRANTED
        if (!granted) {
            ActivityCompat.requestPermissions(
                this,
                arrayOf(Manifest.permission.POST_NOTIFICATIONS),
                NOTIFICATION_PERMISSION_REQUEST
            )
        }
    }

    private companion object {
        const val MENU_LONG_PRESS_MILLIS = 5000L
        const val NOTIFICATION_PERMISSION_REQUEST = 100
        /**
         * 退后台前留给前台服务升起来的时间。
         * 小米的 AppsRelaunchController 拒绝后台应用启动前台服务，只在应用还可见时放行。
         */
        const val FOREGROUND_GRACE_MILLIS = 300L
        /** 长按方向键时，两格之间的最小间隔。 */
        const val REPEAT_STEP_MILLIS = 90L
        /**
         * 按键日志开关，跟着构建类型走：debug 包实时打印，发布包静默，
         * 不用每次发版前手动改回来。
         */
        val DEBUG_KEYS = BuildConfig.DEBUG
    }
}
