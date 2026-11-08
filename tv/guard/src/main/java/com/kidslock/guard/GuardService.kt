package com.kidslock.guard

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.Service
import android.content.Context
import android.content.Intent
import android.os.Handler
import android.os.Looper
import android.os.SystemClock
import android.provider.Settings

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
            GuardReceiver.wakeMainApp(this@GuardService)
            // 小米电视会周期性撤销无障碍授权（enabled_accessibility_services 变 null），
            // 撤销后锁屏无法监听前台应用、打视频 App 不会自动弹题。守护包有
            // WRITE_SECURE_SETTINGS（装机时 pm grant 一次性授予，随覆盖安装保留）
            // 就顺手补回来；没授权时这里抛 SecurityException 被吞掉，行为同旧版。
            restoreAccessibility()
            // 闹钟兜底同时续期：服务意外被杀后，下次闹钟仍会启动本服务。
            GuardReceiver.scheduleNextAlarm(this@GuardService)
            handler.postDelayed(this, INTERVAL_MILLIS)
        }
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
        const val CHANNEL_ID = "guard"
        const val NOTIFICATION_ID = 1
        const val INTERVAL_MILLIS = 15_000L
        const val FIRST_TICK_DELAY_MILLIS = 1_000L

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
