package com.kidslock.guard

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.Service
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.os.Handler
import android.os.Looper
import android.os.SystemClock
import android.provider.Settings
import android.util.Log

/**
 * 常驻前台服务：每 15 秒向主应用发一条显式拉活广播。
 *
 * 为什么不用纯闹钟方案：onReceive 返回后守护进程退化为 cached，
 * 会被 Android 缓存冻结机制冻结（2026-11-08 实证 am_freeze com.kidslock.guard），
 * 闹钟到点也无法送达，守护链断裂。前台服务进程不会被冻结，
 * Handler 循环确定性强；闹钟仅作为服务被杀后的兜底（由 GuardReceiver 续期）。
 */
class GuardService : Service() {

    private val handler = Handler(Looper.getMainLooper())
    private var running = false

    private val tick = object : Runnable {
        override fun run() {
            // 待机（STR）期间静默等待：本包已加入系统省电白名单（装机脚本写入），
            // 不再被清理器 force-stop，因此可以一直活着等 SCREEN_ON 动态广播。
            // 注意 SCREEN_ON 是 FLAG_RECEIVER_REGISTERED_ONLY，只有活着的进程能收到，
            // 所以「待机常驻」是唤醒的第一通道；退出反而会让通道彻底断掉。
            if (!isInteractive()) {
                handler.postDelayed(this, INTERVAL_MILLIS)
                return
            }
            // 待机期间照常拉活主应用：主应用只保留服务、不显示界面
            // （LockOverlayService 在熄屏时不覆盖锁屏页），这样它能活到系统
            // suspend，唤醒瞬间动态注册的 SCREEN_ON 就能立刻把答题页恢复出来。
            // 若「待机不拉活」，主应用已退出，唤醒后只能等闹钟兜底（实测 60 秒）。
            GuardReceiver.wakeMainApp(this@GuardService)
            // 小米电视会周期性撤销无障碍授权（enabled_accessibility_services 变 null），
            // 撤销后锁屏无法监听前台应用、打视频 App 不会自动弹题。守护包有
            // WRITE_SECURE_SETTINGS（装机时 pm grant 一次性授予，随覆盖安装保留）
            // 就顺手补回来；没授权时这里抛 SecurityException 被吞掉，行为同旧版。
            restoreAccessibility()
            // 不再排兜底闹钟：待机中闹钟会把进程叫醒，随即被清理器强停并置
            // stopped state，反而砸掉整条唤起链路。唤醒由 com.kidslock.wake 负责。
            handler.postDelayed(this, INTERVAL_MILLIS)
        }
    }

    private fun isInteractive(): Boolean {
        val power = getSystemService(Context.POWER_SERVICE) as? android.os.PowerManager
        return power?.isInteractive ?: true
    }

    /**
     * 立刻退出：先撤闹钟再去掉前台通知，最后在独立线程里杀进程。
     * 必须用独立线程——stopSelf() 触发的 onDestroy 会清空 handler，
     * 用 Handler 排的退出动作会被一起取消，进程只退化成 cached 仍会被清理器杀掉。
     */
    private fun exitNow(reason: String) {
        Log.i(TAG, "exit: $reason")
        runCatching { stopForeground(true) }
        stopSelf()
        Thread {
            Thread.sleep(100L)
            android.os.Process.killProcess(android.os.Process.myPid())
        }.start()
    }

    /**
     * 确保主应用的无障碍服务在系统授权列表里。
     *
     * 只做「补回自己的条目」，不动别的无障碍服务，也不会在家长主动关闭后
     * 抢夺焦点——它只是恢复被系统清理掉的授权。
     */
    private fun restoreAccessibility() {
        runCatching {
            val current = Settings.Secure.getString(
                contentResolver,
                Settings.Secure.ENABLED_ACCESSIBILITY_SERVICES
            ).orEmpty()
            val entries = current.split(':').filter { it.isNotEmpty() }.toMutableList()
            val present = entries.any { it.equals(A11Y_COMPONENT, ignoreCase = true) }
            if (!present) {
                entries.add(A11Y_COMPONENT)
                Settings.Secure.putString(
                    contentResolver,
                    Settings.Secure.ENABLED_ACCESSIBILITY_SERVICES,
                    entries.joinToString(":")
                )
            }
            val enabled = Settings.Secure.getInt(
                contentResolver,
                Settings.Secure.ACCESSIBILITY_ENABLED,
                0
            )
            if (enabled != 1) {
                Settings.Secure.putInt(contentResolver, Settings.Secure.ACCESSIBILITY_ENABLED, 1)
            }
        }
    }

    override fun onCreate() {
        super.onCreate()
        startInForeground()
        // 动态注册（服务存活时比静态广播更及时）。
        // 遥控器关电视 = STR 待机，小米会在熄屏后 1~2 秒 force-stop 后台应用，
        // 包一旦置为 stopped 就连开机/唤醒广播都收不到。主动退出可保住
        // stopped=false，让下一次唤醒的 SCREEN_ON 静态广播把守护重新拉起。
        runCatching {
            registerReceiver(
                screenReceiver,
                IntentFilter().apply {
                    addAction(Intent.ACTION_SCREEN_OFF)
                    addAction(Intent.ACTION_SCREEN_ON)
                }
            )
        }
        // 待机中被拉起也保持存活：等 SCREEN_ON 动态广播（registered-only）。
    }

    private val screenReceiver = object : BroadcastReceiver() {
        override fun onReceive(context: Context?, intent: Intent?) {
            when (intent?.action) {
                Intent.ACTION_SCREEN_ON -> {
                    // 唤醒即拉活主应用，不等 15 秒周期。
                    GuardReceiver.wakeMainApp(this@GuardService)
                }

                Intent.ACTION_SCREEN_OFF -> standbyExit()
            }
        }
    }

    /**
     * 熄屏不再退出。
     *
     * 2026-11-09 实证：加入系统省电白名单（`cmd deviceidle whitelist +pkg`）后，
     * 小米清理器不再 force-stop 本包，`stopped` 保持 false；而 SCREEN_ON 是
     * registered-only 广播，只有活着的进程收得到——退出等于自断唤醒通道。
     */
    private fun standbyExit() {
        // 保留钩子：后续如果发现白名单失效，可在这里恢复「主动退出」策略。
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (!running) {
            running = true
            handler.postDelayed(tick, FIRST_TICK_DELAY_MILLIS)
        }
        return START_STICKY
    }

    override fun onDestroy() {
        running = false
        handler.removeCallbacksAndMessages(null)
        runCatching { unregisterReceiver(screenReceiver) }
        super.onDestroy()
    }

    override fun onBind(intent: Intent?) = null

    private fun startInForeground() {
        val manager = getSystemService(Context.NOTIFICATION_SERVICE) as? NotificationManager
        if (android.os.Build.VERSION.SDK_INT >= 26) {
            manager?.createNotificationChannel(
                NotificationChannel(
                    CHANNEL_ID,
                    "KidsLock 守护",
                    NotificationManager.IMPORTANCE_MIN
                ).apply { setShowBadge(false) }
            )
        }
        val builder = if (android.os.Build.VERSION.SDK_INT >= 26) {
            Notification.Builder(this, CHANNEL_ID)
        } else {
            @Suppress("DEPRECATION") Notification.Builder(this)
        }
        val notification: Notification = builder
            .setContentTitle("KidsLock 守护运行中")
            .setContentText("保障电视端管控服务在线")
            .setSmallIcon(android.R.drawable.ic_lock_idle_lock)
            .setOngoing(true)
            .build()
        startForeground(NOTIFICATION_ID, notification)
    }

    companion object {
        const val TAG = "KidsLockGuard"
        const val CHANNEL_ID = "guard"
        const val NOTIFICATION_ID = 1
        const val INTERVAL_MILLIS = 15_000L
        const val FIRST_TICK_DELAY_MILLIS = 1_000L
        /** 熄屏后多久主动退出（实测小米在熄屏后约 1.6 秒 force-stop）。 */
        const val STANDBY_EXIT_DELAY_MILLIS = 120L
        /** 熄屏/启动瞬间的判定宽限：屏幕状态翻转有几十到几百毫秒的延迟。 */
        const val STANDBY_GRACE_MILLIS = 1_200L

        /** 主应用的无障碍服务组件名，必须与 AndroidManifest 声明一致。 */
        const val A11Y_COMPONENT =
            "com.kidslock.tv/com.kidslock.tv.service.LockAccessibilityService"

        fun start(context: Context) {
            val intent = Intent(context, GuardService::class.java)
            runCatching {
                if (android.os.Build.VERSION.SDK_INT >= 26) {
                    context.startForegroundService(intent)
                } else {
                    context.startService(intent)
                }
            }
        }
    }
}
