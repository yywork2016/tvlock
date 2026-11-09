package com.kidslock.tv.service

import android.app.AlarmManager
import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.os.Build
import android.util.Log
import com.kidslock.tv.core.AccessibilityGuard
import com.kidslock.tv.core.AppGraph
import com.kidslock.tv.ui.LockActivity

/**
 * 时段边界的硬件闹钟：到点把锁屏页拉起来。
 *
 * 为什么不能只靠 500ms tick：
 * - tick 跑在服务的主线程上，进程一旦被系统冻结（cached + 无障碍授权掉线），
 *   Handler 队列就停在那里，静默期再长也等不到「到点」那一跳；
 * - 而静默期恰恰是一天里最长的一段（17:00–20:00 之外有 21 小时），
 *   孩子在这段时间里正常看电视，应用一直待在后台，被冻结的概率最高。
 *
 * 所以这里用 [AlarmManager.setExactAndAllowWhileIdle] 的 RTC_WAKEUP 闹钟做第二条独立通路：
 * 闹钟由系统持有，不依赖本进程是否活着；到点即使进程已被冻结/回收，
 * 系统也会把广播投递进来（进程不存在就新建），由这里直接把锁屏页拉起。
 *
 * 只排「时段开始」这一种边界：时段结束不需要任何动作（本来就该回到静默），
 * 由 tick 自己处理即可。
 */
class ScheduleStartReceiver : BroadcastReceiver() {

    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action != ACTION_SCHEDULE_START) return
        Log.i(TAG, "schedule start alarm fired")

        // 闹钟可能唤醒一个刚重建的进程：先让状态机按当前墙钟重新判定，
        // 再决定是否拉页面。session.start() 是幂等的，服务随后再调用也不会重复开局。
        if (AppGraph.isReady()) {
            AccessibilityGuard.ensure(context)
            AppGraph.session.start(fromBoot = true)
        }
        LockOverlayService.start(context, fromBoot = true)

        // 只有确实进入了「需要拦着孩子」的相位才拉页面；
        // 时钟被改、闹钟提前到时这里会是 QUIET，拉起反而会闪一下答题页。
        val enforces = AppGraph.isReady() && AppGraph.session.ui.value.phase.enforcesLock
        if (enforces) {
            val launch = Intent(context, LockActivity::class.java).apply {
                addFlags(
                    Intent.FLAG_ACTIVITY_NEW_TASK or
                        Intent.FLAG_ACTIVITY_SINGLE_TOP or
                        Intent.FLAG_ACTIVITY_REORDER_TO_FRONT
                )
            }
            runCatching { context.startActivity(launch) }
                .onFailure { Log.w(TAG, "launch failed: ${it.message}") }
        }

        // 排下一天的边界：静默期一天只过一次这里，顺手把明天的闹钟设好。
        schedule(context)
    }

    companion object {
        private const val TAG = "KidsLockSchedule"
        private const val REQUEST_CODE = 4001
        private const val ACTION_SCHEDULE_START = "com.kidslock.tv.action.SCHEDULE_START"

        /** 已经排过的触发时刻，避免 guard 每 15 秒拉活时反复重设闹钟。 */
        @Volatile
        private var scheduledAt = 0L

        /** 按当前配置排「下一个时段开始」的闹钟；时段功能关闭时取消。 */
        fun schedule(context: Context) {
            if (!AppGraph.isReady()) return
            val target = AppGraph.config.lockSchedule().nextStartAt(AppGraph.config.calibratedNow())
            if (target == null) {
                cancel(context)
                return
            }
            if (target == scheduledAt) return
            val manager = context.getSystemService(AlarmManager::class.java) ?: return
            val pending = pendingIntent(context)
            runCatching {
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S &&
                    !manager.canScheduleExactAlarms()
                ) {
                    // 精确闹钟权限被撤销：退到「允许待机唤醒」的不精确闹钟，
                    // 误差可能有几分钟，但总比完全等不到强。
                    manager.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, target, pending)
                } else {
                    manager.setExactAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, target, pending)
                }
                scheduledAt = target
                Log.i(TAG, "scheduled start alarm at $target")
            }.onFailure { Log.w(TAG, "schedule failed: ${it.message}") }
        }

        fun cancel(context: Context) {
            scheduledAt = 0L
            val manager = context.getSystemService(AlarmManager::class.java) ?: return
            runCatching { manager.cancel(pendingIntent(context)) }
        }

        private fun pendingIntent(context: Context): PendingIntent =
            PendingIntent.getBroadcast(
                context,
                REQUEST_CODE,
                Intent(context, ScheduleStartReceiver::class.java).setAction(ACTION_SCHEDULE_START),
                PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
            )
    }
}
