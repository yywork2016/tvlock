package com.kidslock.guard

import android.app.AlarmManager
import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.os.SystemClock

/**
 * StudyOnTV（题了个题）开源项目同类问题参考后的守护实现。
 *
 * 参考：github.com/chadyi/StudyOnTV docs/install.md —— 其方案是
 * 「自启动/后台白名单 + 开机广播 + 承认系统强制停止无解，需人工重开」。
 * 本守护在其基础上补齐自动化：小米电视清理器 force-stop 主应用后
 * （解锁进入观看期时可能发生），由本包按周期把主应用拉活。
 *
 * 原理：
 * - force-stop 只作用于 com.kidslock.tv：置 stopped state + 取消其闹钟；
 *   本包（独立 UID）的闹钟与前台服务不受影响。
 * - 显式广播 + FLAG_INCLUDE_STOPPED_PACKAGES 可穿透主应用的 stopped state，
 *   主应用进程被重新拉起并恢复前台服务。
 * - 主应用恢复后按「重启跟随」续接观看时长；锁定态则由其服务自动覆盖答题页。
 */
class GuardReceiver : BroadcastReceiver() {

    override fun onReceive(context: Context, intent: Intent) {
        when (intent.action) {
            Intent.ACTION_BOOT_COMPLETED,
            Intent.ACTION_MY_PACKAGE_REPLACED,
            ACTION_TICK,
            QUICKBOOT_POWERON,
            HTC_QUICKBOOT_POWERON -> {
                // 前台服务为主通道（进程不被缓存冻结，循环发拉活广播）；
                // 闹钟兜底续期，服务意外被杀时下次闹钟会重新拉起服务。
                GuardService.start(context)
                scheduleNextAlarm(context)
            }

            // 待机唤醒。电视遥控器关机是 STR 待机（不是重启），
            // 系统不发 BOOT_COMPLETED，只发下面这些屏幕/私有广播。
            // 收到后立刻拉活主应用，不等下一个 15 秒 tick。
            Intent.ACTION_SCREEN_ON,
            Intent.ACTION_USER_PRESENT,
            STR_BOOT_COMPLETED,
            MITV_BOOT_COMPLETED,
            PATCHWALL_START_COMPLETED -> {
                GuardService.start(context)
                wakeMainApp(context)
                scheduleNextAlarm(context)
            }

            Intent.ACTION_SCREEN_OFF -> {
                // 熄屏不清除任何东西：小米的关机清理会在这之后 force-stop 我们，
                // 主动退出也来不及（实测清理发生在 power_sleep_requested 前 34ms）。
            }
        }
    }

    companion object {
        const val ACTION_TICK = "com.kidslock.guard.ALARM_TICK"
        const val ACTION_KEEP_ALIVE = "com.kidslock.tv.action.KEEP_ALIVE"
        const val MAIN_PACKAGE = "com.kidslock.tv"
        const val MAIN_RECEIVER = "com.kidslock.tv.service.KeepAliveReceiver"
        const val REQUEST_CODE = 1001

        /** 小米电视快速开机 / STR 待机恢复 / 桌面启动完成。 */
        const val QUICKBOOT_POWERON = "android.intent.action.QUICKBOOT_POWERON"
        const val HTC_QUICKBOOT_POWERON = "com.htc.intent.action.QUICKBOOT_POWERON"
        const val STR_BOOT_COMPLETED = "mitv.action.STR_BOOT_COMPLETED"
        const val MITV_BOOT_COMPLETED = "mitv.intent.action.BOOT_COMPLETED"
        const val PATCHWALL_START_COMPLETED = "com.mitv.tvhome.action.PATCHWALL_START_COMPLETED"

        /** 前台服务主周期 15 秒；闹钟兜底 5 秒。
         *
         * 闹钟刻意压到 5 秒：遥控器关电视是 STR 待机，熄屏后会被系统清理，
         * 之后唤醒时 SCREEN_ON 静态广播并不可靠（实测有时 115ms 内送达、
         * 有时完全收不到，只能等兜底闹钟）。5 秒能保证「关掉再打开」
         * 这类快速开关也有机会把服务拉起来，唤醒体验接近即时。
         * 电视待机时 CPU 每 5 秒唤醒约百毫秒，功耗增量可忽略。
         */
        const val BACKUP_INTERVAL_MILLIS = 5_000L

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

        fun scheduleNextAlarm(context: Context) {
            val manager = context.getSystemService(Context.ALARM_SERVICE) as? AlarmManager ?: return
            val pending = PendingIntent.getBroadcast(
                context,
                REQUEST_CODE,
                Intent(ACTION_TICK).setClassName(context.packageName, GuardReceiver::class.java.name),
                PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
            )
            manager.setExactAndAllowWhileIdle(
                AlarmManager.ELAPSED_REALTIME_WAKEUP,
                SystemClock.elapsedRealtime() + BACKUP_INTERVAL_MILLIS,
                pending
            )
        }

        /** 首次安装 / 手动启用时调用一次，启动前台服务与闹钟兜底。 */
        fun start(context: Context) {
            GuardService.start(context)
        }
    }
}
