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
            // 闹钟兜底同时续期：服务意外被杀后，下次闹钟仍会启动本服务。
            GuardReceiver.scheduleNextAlarm(this@GuardService)
            handler.postDelayed(this, INTERVAL_MILLIS)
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
