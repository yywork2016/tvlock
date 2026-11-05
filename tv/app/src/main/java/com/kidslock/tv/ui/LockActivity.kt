package com.kidslock.tv.ui

import android.Manifest
import android.app.AppOpsManager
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
import com.kidslock.tv.core.Children
import com.kidslock.tv.core.LockPhase
import com.kidslock.tv.session.PinResult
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
                    onOpenOverlaySettings = { openOverlaySettings() },
                    onOpenUsageSettings = { openUsageSettings() },
                    onRefreshCode = {
                        if (AppGraph.api.isConfigured()) {
                            AppGraph.link.refreshTicket()
                        } else {
                            pairingCode = AppGraph.config.rotatePairingCode()
                        }
                    },
                    onConfigureServer = { value -> AppGraph.link.applyServerUrl(value) },
                    onContinue = { AppGraph.session.completeLocalSetup() }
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
                    title = if (AppGraph.session.hasPin()) "请输入家长 PIN" else "设置家长 PIN",
                    hasPin = AppGraph.session.hasPin(),
                    errorText = gateError,
                    onCancel = { closeParentGate() },
                    onSubmit = { pin -> handlePinSubmit(pin) }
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
                    onResetSettings = { AppGraph.session.resetSettings() },
                    onOpenOverlaySettings = { openOverlaySettings() },
                    onClose = { parentPanel = false }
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
    }

    private fun closeParentGate() {
        parentGate = false
        pendingChildId = null
        gateError = null
    }

    private fun handlePinSubmit(pin: String) {
        if (!AppGraph.session.hasPin()) {
            AppGraph.session.setPin(pin)
            finishGateSuccess()
            return
        }
        when (val result = AppGraph.session.verifyPin(pin)) {
            PinResult.Ok -> finishGateSuccess()
            is PinResult.Wrong -> gateError = "PIN 错误，还有 ${result.attemptsLeft} 次机会"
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
            AppGraph.session.chooseChild(childId)
        } else {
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
