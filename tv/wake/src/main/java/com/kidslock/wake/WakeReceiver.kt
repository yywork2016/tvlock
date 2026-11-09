package com.kidslock.wake

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.util.Log

/**
 * 冷启动唤醒包。
 *
 * 背景（2026-11-09 实证）：小米电视熄屏瞬间（STR 待机）由
 * `PowerManagerService killAllThirdApp` 把当时仍在运行的所有第三方应用
 * force-stop，并把它们的包置为 stopped state。包一旦 stopped：
 * 闹钟被清空、静态广播不再投递，主应用和守护包都再也起不来。
 * 之前「熄屏后主动退出」的守护策略仍然输在起跑线——清理发生在熄屏的
 * 同一时刻（日志里 Force stopping 与 熄屏 同秒），守护包来不及退出。
 *
 * 本包的设计前提是「待机期间进程数为 0」：
 * - 不声明任何 Service / Alarm / Job，安装后由 ADB 显式拉起一次即进入可接收状态；
 * - 只在亮屏/开机这类系统广播到来时被拉起（此时系统自动创建进程）；
 * - 处理完立刻自杀，避免留下 cached 进程在下一次熄屏时被清理器 force-stop。
 *
 * 因为待机时根本没有进程可杀，本包永远不会变成 stopped state，
 * 亮屏广播也就永远能把它叫醒——这是整条自愈链路的最后一道保险。
 */
class WakeReceiver : BroadcastReceiver() {

    override fun onReceive(context: Context, intent: Intent) {
        val action = intent.action ?: return
        Log.i(TAG, "action=$action")

        // 熄屏途中不要启动任何东西：小米在熄屏那一刻由 com.xiaomi.mitv.settings
        // 主动 force-stop 所有第三方应用（日志：goToSleepByMitv →
        // Force stopping com.kidslock.tv ... from pid <settings>），本包若正在
        // 处理广播就会被一起停掉；stopped=true 之后连显式广播也收不到，
        // 整条唤醒链就断了。宁可这次不处理，也不能让包被打上 stopped。
        if (!isInteractive(context) && action != ACTION_PING) {
            exitSoon()
            return
        }

        when (action) {
            Intent.ACTION_SCREEN_ON,
            Intent.ACTION_USER_PRESENT,
            Intent.ACTION_BOOT_COMPLETED,
            Intent.ACTION_MY_PACKAGE_REPLACED,
            QUICKBOOT_POWERON,
            HTC_QUICKBOOT_POWERON,
            STR_BOOT_COMPLETED,
            MITV_BOOT_COMPLETED,
            PATCHWALL_START_COMPLETED,
            // 小米电视唤醒时真正会「广播给所有应用」的几条（SCREEN_ON 是
            // FLAG_RECEIVER_REGISTERED_ONLY，静态注册收不到，实测
            // dumpsys activity broadcasts：SCREEN_ON flg=0x50200010）。
            // 下面这些在唤醒时 flg=0x10，可送达冷进程。
            MILINK_SECURITY_CHANGED,
            MIplay_SCREENSAVER,
            MIplay_PLAY_VIDEO_CHANGE,
            MIplay_LOCK_SCREEN,
            XIAOAI_MODE_ENTER,
            XIAOAI_MODE_EXIT,
            MTK_NOTIFY,
            // 装机自检用：ADB 无法发送受保护的 SCREEN_ON，用这个自定义动作验证链路。
            ACTION_PING -> {
                wakeMainActivity(context)
                wakeMainApp(context)
                wakeGuard(context)
            }
        }
        // 处理完立刻退出：待机期间必须零进程，否则下一次熄屏会被清理器抓住。
        exitSoon()
    }

    private fun isInteractive(context: Context): Boolean {
        val power = context.getSystemService(Context.POWER_SERVICE) as? android.os.PowerManager
        return power?.isInteractive ?: true
    }

    /**
     * 直接拉起锁屏页。
     *
     * 只发广播不够：小米的 AppsRelaunchController 会拒绝后台进程启动前台服务
     * （日志 Refused to start foreground service），服务起不来就没有锁屏页。
     * 本包持有悬浮窗权限（装机脚本授予），系统对这类应用放行后台启动 Activity；
     * 页面起来后主应用回到前台，它自己的服务就能正常启动。
     */
    private fun wakeMainActivity(context: Context) {
        val intent = Intent().apply {
            setClassName(MAIN_PACKAGE, MAIN_ACTIVITY)
            addFlags(
                Intent.FLAG_ACTIVITY_NEW_TASK or
                    Intent.FLAG_ACTIVITY_REORDER_TO_FRONT or
                    Intent.FLAG_ACTIVITY_RESET_TASK_IF_NEEDED
            )
        }
        runCatching { context.startActivity(intent) }
            .onFailure { Log.w(TAG, "start activity failed: ${it.message}") }
    }

    /** 拉起主应用：显式广播可穿透 stopped state（主应用几乎总在熄屏时被 force-stop）。 */
    private fun wakeMainApp(context: Context) {
        val intent = Intent(MAIN_KEEP_ALIVE_ACTION).apply {
            setClassName(MAIN_PACKAGE, MAIN_RECEIVER)
            addFlags(Intent.FLAG_INCLUDE_STOPPED_PACKAGES)
        }
        runCatching { context.sendBroadcast(intent) }
            .onFailure { Log.w(TAG, "wake main failed: ${it.message}") }
    }

    /** 拉起守护包（它负责观看期的常驻拉活；熄屏被 stop 后由这里恢复）。 */
    private fun wakeGuard(context: Context) {
        val intent = Intent(GUARD_WAKE_ACTION).apply {
            setClassName(GUARD_PACKAGE, GUARD_RECEIVER)
            addFlags(Intent.FLAG_INCLUDE_STOPPED_PACKAGES)
        }
        runCatching { context.sendBroadcast(intent) }
            .onFailure { Log.w(TAG, "wake guard failed: ${it.message}") }
    }

    /** 延迟自杀：确保系统已把上面两条广播派发出去。 */
    private fun exitSoon() {
        Thread {
            // 800ms 太长：熄屏恰好在处理广播期间发生时，清理器会把本包一起
            // force-stop（stopped=true 后再也收不到广播）。缩到 250ms，
            // 只留系统派发那条显式广播的时间。
            Thread.sleep(250L)
            android.os.Process.killProcess(android.os.Process.myPid())
        }.start()
    }

    companion object {
        const val TAG = "KidsLockWake"
        const val MAIN_PACKAGE = "com.kidslock.tv"
        const val MAIN_RECEIVER = "com.kidslock.tv.service.KeepAliveReceiver"
        const val MAIN_ACTIVITY = "com.kidslock.tv.ui.LockActivity"
        const val MAIN_KEEP_ALIVE_ACTION = "com.kidslock.tv.action.KEEP_ALIVE"
        const val GUARD_PACKAGE = "com.kidslock.guard"
        const val GUARD_RECEIVER = "com.kidslock.guard.GuardReceiver"
        const val GUARD_WAKE_ACTION = "com.kidslock.guard.WAKE"
        const val ACTION_PING = "com.kidslock.wake.PING"

        /** 小米电视唤醒时以普通广播（flg=0x10）发出的系统事件，冷进程也能收到。 */
        const val MILINK_SECURITY_CHANGED = "com.xiaomi.mitv.settings.MILINK_SECURITY_CHANGED"
        const val MIplay_SCREENSAVER = "com.xiaomi.miplay.action.screensaver"
        const val MIplay_PLAY_VIDEO_CHANGE = "com.xiaomi.miplay.action.PLAY_VIDEO_CHANGE"
        const val MIplay_LOCK_SCREEN = "com.xiaomi.miplay.intent.action.lock_screen"
        const val XIAOAI_MODE_ENTER = "mitv.goto.xiaoai_mode"
        const val XIAOAI_MODE_EXIT = "mitv.exit.xiaoai_mode"
        const val MTK_NOTIFY = "mtk.intent.notify"

        const val QUICKBOOT_POWERON = "android.intent.action.QUICKBOOT_POWERON"
        const val HTC_QUICKBOOT_POWERON = "com.htc.intent.action.QUICKBOOT_POWERON"
        const val STR_BOOT_COMPLETED = "mitv.action.STR_BOOT_COMPLETED"
        const val MITV_BOOT_COMPLETED = "mitv.intent.action.BOOT_COMPLETED"
        const val PATCHWALL_START_COMPLETED = "com.mitv.tvhome.action.PATCHWALL_START_COMPLETED"
    }
}
