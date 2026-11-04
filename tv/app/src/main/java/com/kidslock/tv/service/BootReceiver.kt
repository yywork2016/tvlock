package com.kidslock.tv.service

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent

/** 开机 / 应用更新广播：直接拉起前台服务，由服务按持久化状态决定是否继续锁定。 */
class BootReceiver : BroadcastReceiver() {

    override fun onReceive(context: Context, intent: Intent) {
        when (intent.action) {
            Intent.ACTION_BOOT_COMPLETED,
            Intent.ACTION_MY_PACKAGE_REPLACED -> {
                LockOverlayService.start(context, fromBoot = true)
                WatchdogReceiver.schedule(context)
                // 桌面可能随后才启动并盖住锁屏页，补拉几次。
                WatchdogReceiver.scheduleBootRetries(context)
            }
        }
    }
}
