package com.kidslock.tv.service

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.util.Log

/**
 * 亮屏 / 待机恢复时把服务拉回来（主应用自己的唤醒入口）。
 *
 * 为什么需要它——2026-11-09 连续开关机实测：
 *  - 熄屏瞬间 `PowerManagerService killAllThirdApp` 会把守护包、唤醒包一起
 *    force-stop 并把包置 stopped=true；
 *  - 唤醒时 `SCREEN_ON` 是 FLAG_RECEIVER_REGISTERED_ONLY，静态注册收不到；
 *  - 结果只有本应用里那个 60 秒一次的看门狗闹钟兜底 ——「开电视后要等一分钟
 *    才锁屏」，家长看起来就是「应用不再拉起了」。
 *
 * 主应用在熄屏时是主动退出的（不是被强停），`stopped` 保持 false，
 * 所以系统发的小米私有广播（非受保护、flg=0x10，冷进程可收）能直接送到这里，
 * 不依赖任何中间包。这些 action 是 wake 包实测可送达的同一批。
 */
class WakeReceiver : BroadcastReceiver() {

    override fun onReceive(context: Context, intent: Intent) {
        val action = intent.action ?: return
        Log.i(TAG, "wake action=$action")
        // 熄屏途中不启动：此刻小米正由 com.xiaomi.mitv.settings force-stop 所有
        // 第三方应用，起来也只会立刻被打上 stopped=true。
        val power = context.getSystemService(Context.POWER_SERVICE) as? android.os.PowerManager
        if (power?.isInteractive == false) return
        LockOverlayService.start(context, fromBoot = true)
        WatchdogReceiver.schedule(context)
    }

    private companion object {
        const val TAG = "KidsLockWake"
    }
}
