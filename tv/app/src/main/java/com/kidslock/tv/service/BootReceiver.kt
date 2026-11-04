package com.kidslock.tv.service

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent

/** 开机广播：直接拉起前台服务，由服务按持久化状态决定是否继续锁定。 */
class BootReceiver : BroadcastReceiver() {

    override fun onReceive(context: Context, intent: Intent) {
        val action = intent.action ?: return
        if (action == Intent.ACTION_BOOT_COMPLETED || action == "android.intent.action.QUICKBOOT_POWERON") {
            LockOverlayService.start(context, fromBoot = true)
            WatchdogReceiver.schedule(context)
        }
    }
}
