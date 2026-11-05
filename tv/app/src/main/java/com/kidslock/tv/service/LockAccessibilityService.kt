package com.kidslock.tv.service

import android.accessibilityservice.AccessibilityService
import android.content.ComponentName
import android.content.Context
import android.provider.Settings
import android.text.TextUtils
import android.view.KeyEvent
import android.view.accessibility.AccessibilityEvent
import com.kidslock.tv.core.AppGraph
import com.kidslock.tv.core.LockPhase

/**
 * 增强层：锁定期间抢回前台（方案 §TV-09 第 ② 项、§TV-13）。
 *
 * Android 不允许普通应用彻底吞掉 HOME 键，所以这里做两件见效最快的事：
 * 1. 消费返回键 —— 孩子没法用 BACK 退出锁屏页；
 * 2. 监听窗口切换 —— 前台一旦换成别的应用立刻请求重新覆盖，
 *    比 2 秒轮询快一个数量级，覆盖耗时从「秒级」压到「百毫秒级」。
 *
 * 未开启无障碍时，悬浮窗 + 锁屏 Activity + 轮询仍然兜底，只是会慢一些。
 */
class LockAccessibilityService : AccessibilityService() {

    companion object {
        /** 服务是否已连接（家长在系统设置里开启后由系统绑定）。 */
        @Volatile
        var connected: Boolean = false
            private set

        /**
         * 是否已在系统设置里启用。
         *
         * 部分机型把服务禁用后进程不会立刻收到回调，
         * 所以设置页只认这个系统列表，不看内存标记。
         */
        fun isEnabled(context: Context): Boolean {
            val expected = ComponentName(context, LockAccessibilityService::class.java)
            val enabled = Settings.Secure.getString(
                context.contentResolver,
                Settings.Secure.ENABLED_ACCESSIBILITY_SERVICES
            ) ?: return false
            val splitter = TextUtils.SimpleStringSplitter(':')
            splitter.setString(enabled)
            while (splitter.hasNext()) {
                val item = ComponentName.unflattenFromString(splitter.next()) ?: continue
                if (item == expected) return true
            }
            return false
        }
    }

    override fun onServiceConnected() {
        super.onServiceConnected()
        connected = true
    }

    override fun onUnbind(intent: android.content.Intent?): Boolean {
        connected = false
        return super.onUnbind(intent)
    }

    override fun onDestroy() {
        connected = false
        super.onDestroy()
    }

    override fun onInterrupt() = Unit

    override fun onAccessibilityEvent(event: AccessibilityEvent?) {
        val e = event ?: return
        if (!isLocked()) return
        if (e.eventType != AccessibilityEvent.TYPE_WINDOW_STATE_CHANGED) return
        val pkg = e.packageName?.toString().orEmpty()
        if (pkg.isEmpty() || pkg == packageName) return
        AppGraph.requestReassert("a11y_window_$pkg")
    }

    override fun onKeyEvent(event: KeyEvent): Boolean {
        if (!isLocked()) return false
        // 家长面板/输入 PIN 时返回键要留给界面自己用。
        if (AppGraph.parentUiOpen) return false
        // 家长正在系统设置里（授权、取消设备管理员），绝不能吞掉那边的返回键。
        if (AppGraph.isReassertSuppressed()) return false
        return when (event.keyCode) {
            KeyEvent.KEYCODE_BACK -> true
            KeyEvent.KEYCODE_HOME -> {
                // 吞不掉，但可以第一时间请求重覆盖。
                if (event.action == KeyEvent.ACTION_DOWN) {
                    AppGraph.requestReassert("a11y_home", 150L)
                }
                false
            }

            else -> false
        }
    }

    /** 只有「未解锁」才拦截；家长临时解锁/暂停后不应继续挡键。 */
    private fun isLocked(): Boolean {
        if (!AppGraph.isReady()) return false
        return AppGraph.session.ui.value.phase != LockPhase.UNLOCKED
    }
}
