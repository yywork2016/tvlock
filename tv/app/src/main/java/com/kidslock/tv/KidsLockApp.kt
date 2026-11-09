package com.kidslock.tv

import android.app.Application
import android.app.NotificationChannel
import android.app.NotificationManager
import android.os.Build
import com.kidslock.tv.core.AccessibilityGuard
import com.kidslock.tv.core.AppGraph
import com.kidslock.tv.service.LockOverlayService
import com.kidslock.tv.service.ScheduleStartReceiver
import com.kidslock.tv.service.WatchdogReceiver

class KidsLockApp : Application() {

    override fun onCreate() {
        super.onCreate()
        AppGraph.init(this)
        createNotificationChannel()
        // 无障碍授权被系统清掉后进程会退化成 cached 并被冻结（tick 停摆，
        // 观看倒计时不走、到点也不拉回答题页）。每次进程起来先自检补回，
        // 没拿到 WRITE_SECURE_SETTINGS 时静默失败。
        AccessibilityGuard.ensure(this)
        WatchdogReceiver.schedule(this)
        // 时段边界闹钟：进程被冻结或回收后，到点靠这条系统闹钟把锁屏页拉起来。
        // 每次进程启动都排一次（幂等），覆盖开机、守护包拉活、闹钟自己拉起三种入口。
        ScheduleStartReceiver.schedule(this)
        // 配对轮询 / 心跳 / WS 与 Application 同生命周期，不随锁屏页重建而中断。
        AppGraph.startNetwork()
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
