package com.kidslock.tv.service

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent

/**
 * 部分电视 ROM（如小米电视）的快速开机广播不是受保护广播，
 * 只有 exported 的接收器才收得到；系统侧 BOOT_COMPLETED 仍留在 BootReceiver 里。
 */
class QuickBootReceiver : BroadcastReceiver() {

    override fun onReceive(context: Context, intent: Intent) {
        when (intent.action) {
            ACTION_QUICKBOOT_POWERON,
            ACTION_HTC_QUICKBOOT_POWERON -> {
                LockOverlayService.start(context, fromBoot = true)
                WatchdogReceiver.schedule(context)
                WatchdogReceiver.scheduleBootRetries(context)
            }
        }
    }

    private companion object {
        const val ACTION_QUICKBOOT_POWERON = "android.intent.action.QUICKBOOT_POWERON"
        const val ACTION_HTC_QUICKBOOT_POWERON = "com.htc.intent.action.QUICKBOOT_POWERON"
    }
}
