package com.kidslock.tv.core

import android.content.Context
import android.provider.Settings
import android.util.Log

/**
 * 自愈无障碍授权。
 *
 * 2026-11-09 实机：小米电视会周期性把 `enabled_accessibility_services` 清成 null
 * （guard 包里早有同样注释，这次实测到主应用侧后果）。授权一掉线，系统就不再
 * 绑定本应用的无障碍服务，进程从「被系统绑定」退化成普通 cached 进程——
 * `ActivityManager: freezing <pid> com.kidslock.tv`，服务里的 500ms tick 停摆：
 *
 *   观看倒计时不再推进 → 归零时刻永远不到 → 不会拉回答题页；
 *   家长看到的就是「答对以后应用彻底挂了」。
 *
 * 只有持有 WRITE_SECURE_SETTINGS 才写得回去（装机脚本 pm grant 一次，
 * 覆盖安装保留）。没有权限时 runCatching 静默失败，行为与旧版一致。
 */
object AccessibilityGuard {

    private const val TAG = "KidsLockA11y"
    private const val COMPONENT =
        "com.kidslock.tv/com.kidslock.tv.service.LockAccessibilityService"

    /** 检查并把本应用的无障碍条目补回系统授权列表。 */
    fun ensure(context: Context) {
        runCatching {
            val resolver = context.contentResolver
            val current = Settings.Secure.getString(
                resolver,
                Settings.Secure.ENABLED_ACCESSIBILITY_SERVICES
            ).orEmpty()
            val entries = current.split(':').filter { it.isNotEmpty() }.toMutableList()
            if (entries.none { it.equals(COMPONENT, ignoreCase = true) }) {
                entries.add(COMPONENT)
                Settings.Secure.putString(
                    resolver,
                    Settings.Secure.ENABLED_ACCESSIBILITY_SERVICES,
                    entries.joinToString(":")
                )
                Log.i(TAG, "补回无障碍条目")
            }
            val enabled = Settings.Secure.getInt(
                resolver,
                Settings.Secure.ACCESSIBILITY_ENABLED,
                0
            )
            if (enabled != 1) {
                Settings.Secure.putInt(resolver, Settings.Secure.ACCESSIBILITY_ENABLED, 1)
                Log.i(TAG, "补回 accessibility_enabled")
            }
        }
    }
}
