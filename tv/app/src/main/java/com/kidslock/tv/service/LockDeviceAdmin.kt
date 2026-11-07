package com.kidslock.tv.service

import android.app.admin.DeviceAdminReceiver
import android.app.admin.DevicePolicyManager
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import com.kidslock.tv.core.AuditLog

/**
 * 设备管理员（方案 §TV-09 / §TV-13 防卸载）。
 *
 * 激活后系统不允许直接卸载应用，必须先到「设置 → 安全 → 设备管理员」取消激活，
 * 而取消这一步要过系统确认页；孩子随手点两下是卸不掉的。
 * 这里不申请任何远程控制类策略，只保留 force-lock 以符合最低权限原则。
 */
class LockDeviceAdmin : DeviceAdminReceiver() {

    companion object {
        fun component(context: Context): ComponentName =
            ComponentName(context.applicationContext, LockDeviceAdmin::class.java)

        fun isActive(context: Context): Boolean {
            val manager = context.getSystemService(DevicePolicyManager::class.java) ?: return false
            return runCatching { manager.isAdminActive(component(context)) }.getOrDefault(false)
        }

        /** 部分 TV ROM 裁掉了设备管理员；没有对应系统服务时只降级提示，不阻塞使用。 */
        fun isSupported(context: Context): Boolean =
            context.getSystemService(DevicePolicyManager::class.java) != null && isActive(context) ||
                context.getSystemService(DevicePolicyManager::class.java) != null

        /**
         * 是否为设备所有者（DO）。
         *
         * DO 只能用 `adb shell dpm set-device-owner` 一次性设置，装完应用后由装机脚本完成；
         * 置为 DO 后系统才允许应用自己进入 lockTask（kiosk），HOME/BACK 由系统直接拦掉。
         */
        fun isDeviceOwner(context: Context): Boolean {
            val manager = context.getSystemService(DevicePolicyManager::class.java) ?: return false
            return runCatching { manager.isDeviceOwnerApp(context.packageName) }.getOrDefault(false)
        }

        /** 只有 DO 才能免确认进入 kiosk；失败时返回 false，界面按普通模式降级。 */
        fun enableKiosk(context: Context): Boolean {
            val manager = context.getSystemService(DevicePolicyManager::class.java) ?: return false
            if (!isDeviceOwner(context)) return false
            return runCatching {
                manager.setLockTaskPackages(component(context), arrayOf(context.packageName))
                true
            }.getOrDefault(false)
        }
    }

    override fun onEnabled(context: Context, intent: Intent) {
        AuditLog.record("device_admin_enabled")
    }

    override fun onDisabled(context: Context, intent: Intent) {
        AuditLog.record("device_admin_disabled")
    }
}
