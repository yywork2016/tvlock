package com.kidslock.tv.ui

import android.Manifest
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
import android.provider.Settings
import android.view.KeyEvent
import android.view.WindowManager
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Brush
import androidx.core.app.ActivityCompat
import androidx.core.content.ContextCompat
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import com.kidslock.tv.core.AppGraph
import com.kidslock.tv.core.AuditLog
import com.kidslock.tv.core.Children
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
    }

    override fun onResume() {
        super.onResume()
        AppGraph.lockActivityVisible = true
        AppGraph.clearReassertSuppression()
        refreshPermissions()
        pairingCode = AppGraph.config.currentPairingCode()
        if (AppGraph.session.ui.value.phase == LockPhase.UNLOCKED) {
            finish()
        }
    }

    override fun onPause() {
        super.onPause()
        AppGraph.lockActivityVisible = false
        if (AppGraph.session.ui.value.phase != LockPhase.UNLOCKED) {
            AppGraph.requestReassert("activity_pause", 1500L)
        }
    }

    override fun onUserLeaveHint() {
        super.onUserLeaveHint()
        if (AppGraph.session.ui.value.phase != LockPhase.UNLOCKED) {
            AppGraph.requestReassert("home_key", 1200L)
        }
    }

    override fun onDestroy() {
        menuHandler.removeCallbacksAndMessages(null)
        AppGraph.parentUiOpen = false
        super.onDestroy()
    }

    override fun dispatchKeyEvent(event: KeyEvent): Boolean {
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

    @Composable
    private fun LockContent() {
        val ui by AppGraph.session.ui.collectAsState()
        val linkState by AppGraph.link.state.collectAsState()

        // 无障碍服务靠这个标记决定要不要吞返回键，家长开着面板时必须放行。
        LaunchedEffect(parentGate, parentPanel) {
            AppGraph.parentUiOpen = parentGate || parentPanel
        }

        LaunchedEffect(ui.phase) {
            if (ui.phase == LockPhase.UNLOCKED) {
                parentGate = false
                parentPanel = false
                pendingChildId = null
                finish()
            }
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
                    onOpenOverlaySettings = { openOverlaySettings() },
                    onOpenUsageSettings = { openUsageSettings() },
                    onOpenAccessibilitySettings = { openAccessibilitySettings() },
                    onActivateDeviceAdmin = { activateDeviceAdmin() },
                    onRefreshCode = {
                        if (AppGraph.api.isConfigured()) {
                            AppGraph.link.refreshTicket()
                        } else {
                            pairingCode = AppGraph.config.rotatePairingCode()
                        }
                    },
                    onConfigureServer = { value -> AppGraph.link.applyServerUrl(value) }
                )

                LockPhase.CHILD_SELECT -> ChildSelectScreen(
                    children = Children.all,
                    defaultChildId = AppGraph.config.defaultChildId,
                    onPick = { childId -> handlePickChild(childId) }
                )

                LockPhase.LOCKED -> QuizScreen(
                    ui = ui,
                    showExplanation = AppGraph.config.explanationEnabled,
                    onAnswer = { index -> AppGraph.session.answer(index) },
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
    }
}
