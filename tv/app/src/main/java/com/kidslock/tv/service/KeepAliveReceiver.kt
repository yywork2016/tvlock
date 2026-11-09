package com.kidslock.tv.service

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent

/**
 * 独立守护包（com.kidslock.guard）的拉活入口。
 *
 * 小米电视的清理器会在应用失去最后一个可见窗口后 force-stop 整个包
 * （2026-11-08 实证：每次解锁进入观看期后 80ms 内被 stop，且 force-stop
 * 会取消本包全部闹钟并置 stopped state，WatchdogReceiver 自救失效）。
 *
 * 守护包是独立 APK：force-stop 只针对 com.kidslock.tv，守护包的闹钟不受影响。
 * 它每 15 秒向本接收器发一条显式广播（FLAG_INCLUDE_STOPPED_PACKAGES 可穿透
 * stopped state），本接收器被调用时进程必然已重新拉起，直接恢复前台服务：
 * - phase == UNLOCKED：按「重启跟随」续上剩余观看时长，倒计时继续；
 * - phase == LOCKED：服务 tick 循环会把答题页重新覆盖到前台。
 */
class KeepAliveReceiver : BroadcastReceiver() {

    override fun onReceive(context: Context, intent: Intent) {
        // 守护包每 15 秒一条，顺带把被小米清掉的无障碍授权补回去：
        // 授权在，系统就绑定着本应用，进程不会退化成 cached 被冻结。
        com.kidslock.tv.core.AccessibilityGuard.ensure(context)
        LockOverlayService.start(context, fromBoot = true)
        WatchdogReceiver.schedule(context)
    }
}
