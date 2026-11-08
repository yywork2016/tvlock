package com.kidslock.guard

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.util.Log

/**
 * StudyOnTV（题了个题）开源项目同类问题参考后的守护实现。
 *
 * 参考：github.com/chadyi/StudyOnTV docs/install.md —— 其方案是
 * 「自启动/后台白名单 + 开机广播 + 承认系统强制停止无解，需人工重开」。
 *
 * 2026-11-09 实测补充：小米电视熄屏（STR 待机）的同一秒，系统清理器就会
 * `Force stopping` 所有仍在运行的第三方应用，并把包置为 stopped state。
 * 本包带前台服务，熄屏时必然在运行，因此**必然被强制停止**；
 * 之后它的闹钟被清空、静态广播不再投递，任何自救都无效。
 *
 * 所以本包不再尝试自己复活（以前的 5 秒闹钟反而会在待机中把进程叫醒，
 * 让清理器再强停一次），唤醒完全交给独立、待机零进程的 `com.kidslock.wake`：
 * 它在亮屏时用显式广播（FLAG_INCLUDE_STOPPED_PACKAGES）把本包重新拉起来。
 *
 * 本包职责因此收敛为：
 * - 亮屏后常驻前台服务，每 15 秒拉活主应用（观看期主应用会被反复 force-stop）；
 * - 顺手补齐被小米清掉的无障碍授权。
 */
class GuardReceiver : BroadcastReceiver() {

    override fun onReceive(context: Context, intent: Intent) {
        val action = intent.action ?: return
        Log.i(TAG, "action=$action interactive=${powerInteractive(context)}")

        when (action) {
            // 唤醒包 / 开机 / 亮屏：启动前台服务。
            // 亮屏瞬间 isInteractive 可能还没翻转，GuardService 内有 1.2 秒宽限重检。
            ACTION_WAKE,
            Intent.ACTION_BOOT_COMPLETED,
            Intent.ACTION_MY_PACKAGE_REPLACED,
            QUICKBOOT_POWERON,
            HTC_QUICKBOOT_POWERON,
            Intent.ACTION_SCREEN_ON,
            Intent.ACTION_USER_PRESENT,
            STR_BOOT_COMPLETED,
            MITV_BOOT_COMPLETED,
            PATCHWALL_START_COMPLETED -> {
                wakeMainApp(context)
                GuardService.start(context)
            }

            Intent.ACTION_SCREEN_OFF -> {
                // 熄屏不动任何东西：清理器会立刻强停本包（stopped=true），
                // 这是当前 ROM 的既定行为，靠唤醒包在下次亮屏时重建。
            }
        }
    }

    private fun powerInteractive(context: Context): Boolean {
        val power = context.getSystemService(Context.POWER_SERVICE) as? android.os.PowerManager
        return power?.isInteractive ?: true
    }

    companion object {
        const val TAG = "KidsLockGuard"
        const val ACTION_WAKE = "com.kidslock.guard.WAKE"
        const val ACTION_KEEP_ALIVE = "com.kidslock.tv.action.KEEP_ALIVE"
        const val MAIN_PACKAGE = "com.kidslock.tv"
        const val MAIN_RECEIVER = "com.kidslock.tv.service.KeepAliveReceiver"

        /** 小米电视快速开机 / STR 待机恢复 / 桌面启动完成。 */
        const val QUICKBOOT_POWERON = "android.intent.action.QUICKBOOT_POWERON"
        const val HTC_QUICKBOOT_POWERON = "com.htc.intent.action.QUICKBOOT_POWERON"
        const val STR_BOOT_COMPLETED = "mitv.action.STR_BOOT_COMPLETED"
        const val MITV_BOOT_COMPLETED = "mitv.intent.action.BOOT_COMPLETED"
        const val PATCHWALL_START_COMPLETED = "com.mitv.tvhome.action.PATCHWALL_START_COMPLETED"

        /**
         * 拉活主应用。进程存活时这条广播是幂等空操作（服务已在运行），
         * 被杀后则重新拉起进程并恢复服务，最坏延迟一个周期（15 秒）。
         */
        fun wakeMainApp(context: Context) {
            val intent = Intent(ACTION_KEEP_ALIVE).apply {
                setClassName(MAIN_PACKAGE, MAIN_RECEIVER)
                addFlags(Intent.FLAG_INCLUDE_STOPPED_PACKAGES)
            }
            runCatching { context.sendBroadcast(intent) }
        }

        /** 首次安装 / 手动启用时调用一次，启动前台服务。 */
        fun start(context: Context) {
            GuardService.start(context)
        }
    }
}
