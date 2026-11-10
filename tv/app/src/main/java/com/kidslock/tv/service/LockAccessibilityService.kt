package com.kidslock.tv.service

import android.accessibilityservice.AccessibilityService
import android.accessibilityservice.AccessibilityServiceInfo
import android.content.ComponentName
import android.content.Context
import android.provider.Settings
import android.text.TextUtils
import android.util.Log
import android.view.KeyEvent
import android.view.accessibility.AccessibilityEvent
import com.kidslock.tv.core.AppGraph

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
        private const val TAG = "KidsLockA11y"

        /** 服务是否已连接（家长在系统设置里开启后由系统绑定）。 */
        @Volatile
        var connected: Boolean = false
            private set

        /** 当前服务实例，用于运行时调整「是否参与按键过滤」。 */
        @Volatile
        private var instance: LockAccessibilityService? = null

        /**
         * 是否让本服务参与系统按键过滤。
         *
         * 开着的时候，系统每派发一个按键都要先跨进程问一遍本服务；本服务随主应用
         * 一起在后台、可能被小米冻结，这一步就会把按键拖慢几十毫秒甚至触发超时重投。
         * 用户这边表现为「按了没反应」，手再补一下——落到电视界面上就是焦点跳两格。
         *
         * 只有需要拦着孩子的相位（锁屏页）才需要过滤：那里要吞返回键、感知 HOME。
         * 观看期与静默期一律关掉，把输入链路还给系统自己。
         */
        fun setKeyFilterEnabled(enabled: Boolean) {
            val svc = instance ?: return
            svc.applyKeyFilter(enabled)
        }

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
        instance = this
        // 系统重新绑定后 flags 会回到 XML 里的默认值（带过滤），
        // 这里按当前相位纠一次，避免观看期又把按键路径接到本服务上。
        applyKeyFilter(isLocked())
    }

    override fun onUnbind(intent: android.content.Intent?): Boolean {
        connected = false
        instance = null
        return super.onUnbind(intent)
    }

    override fun onDestroy() {
        connected = false
        instance = null
        super.onDestroy()
    }

    /**
     * 运行时增删 `FLAG_REQUEST_FILTER_KEY_EVENTS`。
     *
     * XML 里声明了 `canRequestFilterKeyEvents` 才能改这个 flag；改完系统会立刻
     * 更新输入分发策略，不需要重新绑定服务。
     */
    private fun applyKeyFilter(enabled: Boolean) {
        val info: AccessibilityServiceInfo = runCatching { serviceInfo }.getOrNull() ?: return
        val flag = AccessibilityServiceInfo.FLAG_REQUEST_FILTER_KEY_EVENTS
        val has = info.flags and flag != 0
        if (has == enabled) return
        info.flags = if (enabled) info.flags or flag else info.flags and flag.inv()
        runCatching { serviceInfo = info }
            .onSuccess { Log.i(TAG, if (enabled) "开启按键过滤" else "关闭按键过滤") }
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

    /** 只有「需要拦着孩子」的相位才拦截；静默期与观看期都不该挡键。 */
    private fun isLocked(): Boolean {
        if (!AppGraph.isReady()) return false
        return AppGraph.session.ui.value.phase.enforcesLock
    }
}
