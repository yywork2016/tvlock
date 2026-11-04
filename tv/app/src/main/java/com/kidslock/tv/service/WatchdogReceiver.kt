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
        LockOverlayService.start(context, fromBoot = true)
        schedule(context)
    }

    companion object {
        private const val REQUEST_CODE = 2001
        private const val INTERVAL_MILLIS = 60_000L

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

            if (delayMillis > 0L) {
                manager.set(AlarmManager.ELAPSED_REALTIME, firstTrigger, pendingIntent)
            } else {
                manager.setRepeating(
                    AlarmManager.ELAPSED_REALTIME,
                    firstTrigger,
                    INTERVAL_MILLIS,
                    pendingIntent
                )
            }
        }
    }
}
