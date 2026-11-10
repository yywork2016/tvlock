package com.kidslock.tv.service

import android.app.AppOpsManager
import android.app.Notification
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.app.usage.UsageEvents
import android.app.usage.UsageStatsManager
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.graphics.Color
import android.graphics.PixelFormat
import android.graphics.Typeface
import android.os.Build
import android.os.Handler
import android.os.IBinder
import android.os.Looper
import android.os.PowerManager
import android.os.Process
import android.os.SystemClock
import android.provider.Settings
import android.view.Gravity
import android.view.KeyEvent
import android.view.View
import android.view.WindowManager
import android.widget.FrameLayout
import android.widget.LinearLayout
import android.widget.TextView
import androidx.core.app.NotificationCompat
import androidx.core.content.ContextCompat
import com.kidslock.tv.R
import com.kidslock.tv.core.AppGraph
import com.kidslock.tv.core.AccessibilityGuard
import com.kidslock.tv.core.AuditLog
import com.kidslock.tv.core.LockPhase
import com.kidslock.tv.ui.LockActivity
import java.util.Locale

/**
 * 前台守护服务：负责计时、休眠唤醒、锁屏页拉起与悬浮窗兜底。
 *
 * 注意：HOME 键无法被悬浮窗消费，本服务只保证「被切走后尽量 2 秒内重新覆盖」。
 */
class LockOverlayService : Service() {

    companion object {
        const val CHANNEL_ID = "kidslock_lock"
        const val NOTIFICATION_ID = 1001
        const val EXTRA_FROM_BOOT = "from_boot"

        private const val TICK_INTERVAL_MILLIS = 500L
        /** 熄屏后多久主动退出：实测小米在熄屏后 1.6 秒 force-stop，留出落盘余量。 */
        private const val STANDBY_EXIT_DELAY_MILLIS = 400L
        private const val REASSERT_THROTTLE_MILLIS = 2000L
        private const val BLOCKER_FALLBACK_MILLIS = 3000L
        private const val USAGE_POLL_EVERY_TICKS = 4
        /** 30 秒一次无障碍授权自检（tick 是 500ms）。 */
        private const val A11Y_CHECK_EVERY_TICKS = 60L
        private const val FOREGROUND_WINDOW_MILLIS = 60_000L
        private const val COVERAGE_WARN_MILLIS = 1500L
        private const val REMAINING_MODE_NEVER = 2

        /**
         * 无障碍服务一旦开启，窗口切换会主动通知我们，
         * 此时把节流压到 500ms、兜底从 3s 降到 1.2s，
         * 覆盖耗时从「秒级」变成「几百毫秒」；没开启则维持保守值。
         */
        private const val A11Y_REASSERT_THROTTLE_MILLIS = 500L
        private const val A11Y_BLOCKER_FALLBACK_MILLIS = 1200L

        fun start(context: Context, fromBoot: Boolean = false) {
            val intent = Intent(context, LockOverlayService::class.java)
                .putExtra(EXTRA_FROM_BOOT, fromBoot)
            try {
                ContextCompat.startForegroundService(context, intent)
            } catch (_: Throwable) {
                // 后台限制下可能失败；若服务已在运行会走 onStartCommand 的幂等分支。
                runCatching { context.startService(intent) }
            }
        }
    }

    private val mainHandler = Handler(Looper.getMainLooper())
    private var windowManager: WindowManager? = null

    private var blockerView: View? = null

    /** 上一次写进通知栏的剩余秒数，避免 500ms 一次无谓刷新。 */
    private var notifiedSeconds = -1

    private var initialized = false
    private var screenOn = true
    private var tickCount = 0L
    private var lastLaunchAttemptMillis = 0L
    private var pendingAttemptAt = 0L
    private var usagePollCounter = 0

    /** 上一次同步过的相位，用于「进入静默期」时排时段边界闹钟（只排一次）。 */
    private var lastSyncedPhase: LockPhase? = null

    /** 检测到「锁屏被切走」的时刻，用于统计实际覆盖耗时（方案 §TV-06）。 */
    private var coverageStartAt = 0L

    private val ticker = object : Runnable {
        override fun run() {
            if (!initialized) return
            // 无障碍授权是「进程不被冻结」的唯一支点：掉线后系统不再绑定本应用，
            // 退后台 10 秒就被 freezing，倒计时停摆（见 AccessibilityGuard 注释）。
            // 每 30 秒自检一次，成本就是两次 Settings 读。
            tickCount += 1
            if (tickCount % A11Y_CHECK_EVERY_TICKS == 0L) {
                AccessibilityGuard.ensure(this@LockOverlayService)
            }
            // 屏幕广播可能丢：进程常在唤醒瞬间才被拉起，此时 SCREEN_ON 已经发完，
            // 只信广播会永远停在「熄屏」分支，界面和倒计时再也不出现。
            // 每 500ms 用系统电源态兜底对齐一次。
            val interactive = getSystemService(PowerManager::class.java)?.isInteractive ?: true
            if (interactive != screenOn) {
                screenOn = interactive
                AppGraph.session.setScreenOn(interactive)
                if (interactive) {
                    ScheduleStartReceiver.schedule(this@LockOverlayService)
                    requestReassert("poll_screen_on", 300L)
                } else {
                    // 待机期间不需要锁屏，把 RTC 闹钟摘掉，避免到点把电视从 STR 唤醒。
                    // 下次亮屏时按当前配置重排（见上面的 schedule）。
                    ScheduleStartReceiver.cancel(this@LockOverlayService)
                    scheduleStandbyExit()
                }
                syncSurfaces()
            }
            // 熄屏（待机）期间既不倒计时也不累计用量，避免没人看电视还在扣时间。
            if (screenOn) {
                AppGraph.session.tick()
                syncSurfaces()
                pollForegroundApp()
            }
            mainHandler.postDelayed(this, TICK_INTERVAL_MILLIS)
        }
    }

    private val screenReceiver = object : BroadcastReceiver() {
        override fun onReceive(context: Context?, intent: Intent?) {
            when (intent?.action) {
                Intent.ACTION_SCREEN_OFF -> {
                    screenOn = false
                    AppGraph.session.setScreenOn(false)
                    // 待机时摘掉时段闹钟：RTC_WAKEUP 会把电视从 STR 里叫醒，
                    // 而待机期间本来就不需要锁屏。亮屏时重排。
                    ScheduleStartReceiver.cancel(this@LockOverlayService)
                    scheduleStandbyExit()
                }

                Intent.ACTION_SCREEN_ON -> {
                    screenOn = true
                    AppGraph.session.setScreenOn(true)
                    ScheduleStartReceiver.schedule(this@LockOverlayService)
                    requestReassert("screen_on", 500L)
                }
            }
        }
    }

    override fun onCreate() {
        super.onCreate()
        windowManager = getSystemService(WindowManager::class.java)
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        startForeground(NOTIFICATION_ID, buildNotification())
        AppGraph.service = this

        if (!initialized) {
            initialized = true
            val fromBoot = intent?.getBooleanExtra(EXTRA_FROM_BOOT, false) ?: false
            AppGraph.session.start(fromBoot)
            // 看门狗可能在待机中拉起服务，此时收不到 SCREEN_OFF，只能主动查一次屏幕状态，
            // 否则会把整段待机时间当成观看时长扣掉。
            screenOn = getSystemService(PowerManager::class.java)?.isInteractive ?: true
            if (!screenOn) AppGraph.session.setScreenOn(false)
            ContextCompat.registerReceiver(
                this,
                screenReceiver,
                IntentFilter().apply {
                    addAction(Intent.ACTION_SCREEN_ON)
                    addAction(Intent.ACTION_SCREEN_OFF)
                },
                ContextCompat.RECEIVER_NOT_EXPORTED
            )
            mainHandler.post(ticker)
            syncSurfaces()
        }
        return START_STICKY
    }

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onTaskRemoved(rootIntent: Intent?) {
        super.onTaskRemoved(rootIntent)
        WatchdogReceiver.schedule(this, 1000L)
    }

    override fun onDestroy() {
        initialized = false
        mainHandler.removeCallbacksAndMessages(null)
        runCatching { unregisterReceiver(screenReceiver) }
        removeBlocker()
        if (AppGraph.service === this) AppGraph.service = null
        super.onDestroy()
    }

    /**
     * 遥控器关电视 = STR 待机，不是重启。小米在熄屏后 1~2 秒会 force-stop
     * 仍在后台的应用（实测 am_kill: stop ... from pid 561），包被置为
     * stopped state——此后开机/唤醒广播一律不会投递，电视就再也起不来。
     *
     * 对策：熄屏后主动退出进程。正常退出不会置 stopped，守护包的
     * SCREEN_ON 静态广播（targetSdk 25 才能静态收隐式广播）才能在下次
     * 唤醒时把应用重新拉起来。期间若已唤醒则取消退出。
     */
    private fun scheduleStandbyExit() {
        mainHandler.postDelayed({
            if (screenOn) return@postDelayed
            runCatching {
                stopForeground(true)
                stopSelf()
                if (AppGraph.service === this) AppGraph.service = null
            }
            // 用独立线程退出：stopSelf() 触发的 onDestroy 会清空 mainHandler，
            // 用 Handler 排的动作会被一起取消，进程只退化成 cached 仍被 force-stop。
            Thread {
                Thread.sleep(200L)
                android.os.Process.killProcess(android.os.Process.myPid())
            }.start()
        }, STANDBY_EXIT_DELAY_MILLIS)
    }

    /** 供 Activity 在 HOME/息屏/失焦时请求尽快重新覆盖。 */
    fun requestReassert(reason: String, delayMillis: Long = 0L) {
        if (AppGraph.session.ui.value.phase.enforcesLock) recordCoverageLatency()
        mainHandler.postDelayed({
            // 熄屏（待机）期间绝不拉起锁屏页：待机时本应用会主动退出以保持
            // stopped=false，这里再把 Activity 拉起来只会被系统 force-stop。
            if (!screenOn) return@postDelayed
            if (AppGraph.isReassertSuppressed()) return@postDelayed
            // 静默期（不在答题时段）一律不覆盖：拉起锁屏页等于把功能又打开了。
            if (!AppGraph.session.ui.value.phase.enforcesLock) return@postDelayed
            pendingAttemptAt = SystemClock.elapsedRealtime()
            launchLockActivity()
        }, delayMillis)
    }

    private fun syncSurfaces() {
        // 熄屏（待机）期间只清理悬浮窗，不拉起锁屏页：这里拉起 Activity 会让
        // 系统认为应用仍在前台活跃，进而被小米清理器 force-stop（包被置为
        // stopped 后，唤醒广播全部失效）。界面留给系统黑屏，唤醒时由
        // 动态注册的 SCREEN_ON 立刻重新覆盖。
        if (!screenOn) {
            removeBlocker()
            pendingAttemptAt = 0L
            coverageStartAt = 0L
            return
        }
        val ui = AppGraph.session.ui.value
        // 时段边界闹钟：静默期没有界面、也没有任何用户操作，进程最容易被冻结，
        // 到点只能靠系统 RTC 闹钟叫醒（tick 一旦停摆就再也跳不到「进时段」那一帧）。
        // 进入 QUIET 时立刻排，之后每分钟兜底对齐一次——家长在手机上改时段后
        // 不必等进程重启，闹钟会在下一次对齐时重设。
        if (ui.phase != lastSyncedPhase) {
            lastSyncedPhase = ui.phase
            // 只有锁屏页需要拦按键：观看期/静默期把无障碍的按键过滤关掉，
            // 否则系统每派发一个按键都要先跨进程问一遍本服务。服务跟着主应用
            // 在后台、偶发被冻结时，这一步会把按键拖慢或超时重投，用户看到的是
            // 「按一次焦点跳两格」。关掉以后观看期的输入链路完全不经过本应用。
            LockAccessibilityService.setKeyFilterEnabled(ui.phase.enforcesLock)
            if (ui.phase == LockPhase.QUIET) ScheduleStartReceiver.schedule(this)
        } else if (ui.phase == LockPhase.QUIET && tickCount % 120 == 0L) {
            ScheduleStartReceiver.schedule(this)
        }
        when {
            // 静默期：既没有挂件也没有遮罩，更不能把锁屏页拉起来。
            ui.phase == LockPhase.QUIET -> {
                removeBlocker()
                pendingAttemptAt = 0L
                coverageStartAt = 0L
            }

            ui.phase == LockPhase.UNLOCKED -> {
                removeBlocker()
                // 观看期绝不能持有悬浮窗。2026-11-09 实机日志：
                //   moveTaskToBack -> 112ms 后 ActivityManager: Force stopping
                //   -> MitvWindowManager: com.kidslock.tv has system window, so kill it
                // 小米清理器把「退到后台还挂着 TYPE_APPLICATION_OVERLAY」当作清理条件，
                // 而那个挂件正是这里的倒计时 chip。包被 force-stop 后 stopped=true，
                // 闹钟/广播全失效，观看期结束就没人拉起答题页——家长看到的就是「应用彻底挂了」。
                // 剩余时间改由前台服务通知承载（通知不是窗口，不触发这条清理）。
                updateWatchNotification(ui.remainingSeconds)
                pendingAttemptAt = 0L
                coverageStartAt = 0L
            }

            else -> {
                if (AppGraph.lockActivityVisible) finishCoverageLatency()
                ensureLockSurface()
            }
        }
    }

    private fun recordCoverageLatency() {
        if (coverageStartAt == 0L) coverageStartAt = SystemClock.elapsedRealtime()
    }

    private fun finishCoverageLatency() {
        if (coverageStartAt <= 0L) return
        val cost = SystemClock.elapsedRealtime() - coverageStartAt
        coverageStartAt = 0L
        if (cost > COVERAGE_WARN_MILLIS) AuditLog.record("cover_slow ${cost}ms")
    }

    private fun ensureLockSurface() {
        if (AppGraph.isReassertSuppressed()) {
            removeBlocker()
            return
        }
        if (AppGraph.lockActivityVisible) {
            removeBlocker()
            return
        }

        val a11y = LockAccessibilityService.connected
        val throttle = if (a11y) A11Y_REASSERT_THROTTLE_MILLIS else REASSERT_THROTTLE_MILLIS
        val fallback = if (a11y) A11Y_BLOCKER_FALLBACK_MILLIS else BLOCKER_FALLBACK_MILLIS

        val now = SystemClock.elapsedRealtime()
        if (now - lastLaunchAttemptMillis >= throttle) {
            lastLaunchAttemptMillis = now
            pendingAttemptAt = now
            launchLockActivity()
        }

        if (pendingAttemptAt > 0L && now - pendingAttemptAt >= fallback) {
            pendingAttemptAt = 0L
            showBlocker()
        }
    }

    private fun launchLockActivity() {
        val intent = Intent(this, LockActivity::class.java).apply {
            addFlags(
                Intent.FLAG_ACTIVITY_NEW_TASK or
                    Intent.FLAG_ACTIVITY_SINGLE_TOP or
                    Intent.FLAG_ACTIVITY_REORDER_TO_FRONT
            )
        }
        try {
            startActivity(intent)
        } catch (_: Throwable) {
            showBlocker()
        }
    }

    /**
     * 观看期的剩余时间写进常驻通知，不再用悬浮窗。
     *
     * 悬浮窗（TYPE_APPLICATION_OVERLAY）会被小米清理器当作「后台持有系统窗口」的
     * force-stop 依据，代价是整个进程被停、观看期结束无人拉起。
     * 通知不是窗口，不触发这条规则，而且前台服务的通知本来就在。
     *
     * 节流：每 10 秒刷一次；最后一分钟每秒刷，让「剩 30 秒」这种提醒够准。
     */
    private fun updateWatchNotification(remainingSeconds: Int) {
        val mode = AppGraph.config.remainingMode
        val text = if (mode == REMAINING_MODE_NEVER) {
            "观看中"
        } else {
            "剩余 " + formatDuration(remainingSeconds)
        }
        val key = if (mode == REMAINING_MODE_NEVER) -2 else remainingSeconds
        if (key == notifiedSeconds) return
        if (mode != REMAINING_MODE_NEVER && remainingSeconds > 60) {
            val last = notifiedSeconds
            if (last >= 0 && kotlin.math.abs(last - remainingSeconds) < 10) return
        }
        notifiedSeconds = key
        getSystemService(NotificationManager::class.java)
            ?.notify(NOTIFICATION_ID, buildNotification(text))
    }

    private fun showBlocker() {
        if (!canDrawOverlays() || blockerView != null) return
        val manager = windowManager ?: return

        val root = FrameLayout(this).apply {
            setBackgroundColor(Color.parseColor("#F2070C15"))
            isFocusable = true
            isFocusableInTouchMode = true
            setOnClickListener { launchLockActivity() }
            setOnKeyListener { _, _, _ ->
                launchLockActivity()
                true
            }
        }
        val column = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER_HORIZONTAL
        }
        column.addView(TextView(this).apply {
            text = "电视已锁定"
            textSize = 32f
            typeface = Typeface.DEFAULT_BOLD
            setTextColor(Color.parseColor("#E7EEFA"))
            gravity = Gravity.CENTER_HORIZONTAL
        })
        column.addView(TextView(this).apply {
            text = "按遥控器 OK 继续答题"
            textSize = 18f
            setTextColor(Color.parseColor("#93A1BA"))
            gravity = Gravity.CENTER_HORIZONTAL
        })
        root.addView(
            column,
            FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.WRAP_CONTENT,
                FrameLayout.LayoutParams.WRAP_CONTENT,
                Gravity.CENTER
            )
        )

        val params = WindowManager.LayoutParams(
            WindowManager.LayoutParams.MATCH_PARENT,
            WindowManager.LayoutParams.MATCH_PARENT,
            overlayWindowType(),
            WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN,
            PixelFormat.TRANSLUCENT
        )
        runCatching { manager.addView(root, params) }
        blockerView = root
        root.requestFocus()
    }

    private fun removeBlocker() {
        val view = blockerView ?: return
        runCatching { windowManager?.removeView(view) }
        blockerView = null
    }

    @Suppress("DEPRECATION")
    private fun overlayWindowType(): Int =
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY
        } else {
            WindowManager.LayoutParams.TYPE_PHONE
        }

    private fun canDrawOverlays(): Boolean =
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) Settings.canDrawOverlays(this) else true

    /** 有使用情况访问权限时，锁定态下前台不是本应用就立刻重新覆盖。 */
    private fun pollForegroundApp() {
        usagePollCounter += 1
        // 无障碍已开启时窗口切换会实时回调，轮询只作低频兜底。
        val every = if (LockAccessibilityService.connected) USAGE_POLL_EVERY_TICKS * 2 else USAGE_POLL_EVERY_TICKS
        if (usagePollCounter % every != 0) return
        if (!hasUsageAccess()) return
        if (!AppGraph.session.ui.value.phase.enforcesLock) return

        val manager = getSystemService(UsageStatsManager::class.java) ?: return
        val now = System.currentTimeMillis()
        // 只看最近 4 秒会漏掉「孩子停在别的 App 里一直不动」的情况，
        // 所以取 60 秒窗口里最后一个进入前台的包名，它才是当前前台。
        val startedAt = SystemClock.uptimeMillis()
        val events = manager.queryEvents(now - FOREGROUND_WINDOW_MILLIS, now)
        val event = UsageEvents.Event()
        var foregroundPackage: String? = null
        while (events.hasNextEvent()) {
            events.getNextEvent(event)
            val type = event.eventType
            val resumed = type == UsageEvents.Event.MOVE_TO_FOREGROUND ||
                (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q && type == UsageEvents.Event.ACTIVITY_RESUMED)
            if (resumed) foregroundPackage = event.packageName
        }
        val cost = SystemClock.uptimeMillis() - startedAt
        if (cost > 8) {
            // 这次查询是在主线程上做的，超过 8ms 就会顶掉一帧（遥控器手感上就是一次卡顿）。
            AuditLog.record("usage_poll_slow ${cost}ms")
        }
        if (foregroundPackage != null && foregroundPackage != packageName) {
            requestReassert("foreground_$foregroundPackage")
            recordCoverageLatency()
        }
    }

    private fun hasUsageAccess(): Boolean {
        val appOps = getSystemService(AppOpsManager::class.java) ?: return false
        val mode = appOps.checkOpNoThrow(
            AppOpsManager.OPSTR_GET_USAGE_STATS,
            Process.myUid(),
            packageName
        )
        return mode == AppOpsManager.MODE_ALLOWED
    }

    /**
     * 退到后台前先把所有悬浮窗摘干净。
     *
     * 小米清理器的判定是「应用退到后台时仍持有 system window」（日志原文
     * `MitvWindowManager: com.kidslock.tv has system window, so kill it`），
     * 而 moveTaskToBack 与 tick 循环里的 removeView 是并发的——实测按键解锁后
     * 112ms 就被 force-stop，tick 还没轮到。所以由 Activity 在退后台前同步调用。
     */
    fun prepareWatchMode() {
        removeBlocker()
        pendingAttemptAt = 0L
        coverageStartAt = 0L
    }

    private fun buildNotification(text: String? = null): Notification {
        val contentIntent = PendingIntent.getActivity(
            this,
            0,
            Intent(this, LockActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK),
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        )
        return NotificationCompat.Builder(this, CHANNEL_ID)
            .setSmallIcon(R.drawable.ic_notification)
            .setContentTitle("家庭电视管控助手")
            .setContentText(text ?: "锁屏守护运行中")
            .setContentIntent(contentIntent)
            .setOngoing(true)
            .setPriority(NotificationCompat.PRIORITY_LOW)
            .setCategory(NotificationCompat.CATEGORY_SERVICE)
            .build()
    }

    private fun formatDuration(totalSeconds: Int): String {
        val seconds = maxOf(0, totalSeconds)
        return String.format(Locale.CHINA, "%02d:%02d", seconds / 60, seconds % 60)
    }
}
