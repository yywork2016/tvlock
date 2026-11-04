package com.kidslock.tv

import android.app.Application
import android.app.NotificationChannel
import android.app.NotificationManager
import android.os.Build
import com.kidslock.tv.core.AppGraph
import com.kidslock.tv.service.LockOverlayService
import com.kidslock.tv.service.WatchdogReceiver

class KidsLockApp : Application() {

    override fun onCreate() {
        super.onCreate()
        AppGraph.init(this)
        createNotificationChannel()
        WatchdogReceiver.schedule(this)
    }

    private fun createNotificationChannel() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) return
        val manager = getSystemService(NotificationManager::class.java) ?: return
        val channel = NotificationChannel(
            LockOverlayService.CHANNEL_ID,
            "锁屏守护",
            NotificationManager.IMPORTANCE_LOW
        ).apply {
            description = "保持电视端锁屏服务运行"
            setShowBadge(false)
        }
        manager.createNotificationChannel(channel)
    }
}
