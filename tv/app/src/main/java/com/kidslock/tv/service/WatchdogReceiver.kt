package com.kidslock.tv.service

import android.app.AlarmManager
import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.os.SystemClock

/** 每分钟自检一次：若服务已被系统回收则重新拉起。 */
class WatchdogReceiver : BroadcastReceiver() {

    override fun onReceive(context: Context, intent: Intent) {
        // 进程被冻结时闹钟是唯一还能把它叫醒的东西（冻结不清闹钟，force-stop 才清）。
        // 醒来第一件事把无障碍授权补回去，否则下一次退后台又是「cached -> 冻结」，
        // 服务 tick 停摆，观看倒计时不走。
        com.kidslock.tv.core.AccessibilityGuard.ensure(context)
        LockOverlayService.start(context, fromBoot = true)
        schedule(context)
    }

    companion object {
        private const val REQUEST_CODE = 2001
        private const val BOOT_RETRY_REQUEST_BASE = 3001
        private const val INTERVAL_MILLIS = 60_000L

        /** 开机时系统桌面往往还没起来，只拉一次会被盖住，需要按递增间隔补拉。 */
        private val BOOT_RETRY_DELAYS = longArrayOf(4_000L, 10_000L, 20_000L, 40_000L)

        fun schedule(context: Context) {
            schedule(context, 0L)
        }

        fun schedule(context: Context, delayMillis: Long) {
            val manager = context.getSystemService(AlarmManager::class.java) ?: return
            val pendingIntent = PendingIntent.getBroadcast(
                context,
                REQUEST_CODE,
                Intent(context, WatchdogReceiver::class.java),
                PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
            )
            val firstTrigger = SystemClock.elapsedRealtime() +
                if (delayMillis > 0L) delayMillis else INTERVAL_MILLIS

            // 必须带 WAKEUP：普通 ELAPSED_REALTIME 在电视待机时不会触发，服务被杀后就再也回不来。
            runCatching {
                if (delayMillis > 0L) {
                    manager.set(AlarmManager.ELAPSED_REALTIME_WAKEUP, firstTrigger, pendingIntent)
                } else {
                    manager.setRepeating(
                        AlarmManager.ELAPSED_REALTIME_WAKEUP,
                        firstTrigger,
                        INTERVAL_MILLIS,
                        pendingIntent
                    )
                }
            }
        }

        /** 开机/应用更新后的短时补拉，覆盖系统桌面启动把锁屏页盖掉的时间窗。 */
        fun scheduleBootRetries(context: Context) {
            val manager = context.getSystemService(AlarmManager::class.java) ?: return
            BOOT_RETRY_DELAYS.forEachIndexed { index, delayMillis ->
                val pendingIntent = PendingIntent.getBroadcast(
                    context,
                    BOOT_RETRY_REQUEST_BASE + index,
                    Intent(context, WatchdogReceiver::class.java),
                    PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
                )
                runCatching {
                    manager.set(
                        AlarmManager.ELAPSED_REALTIME_WAKEUP,
                        SystemClock.elapsedRealtime() + delayMillis,
                        pendingIntent
                    )
                }
            }
        }
    }
}
