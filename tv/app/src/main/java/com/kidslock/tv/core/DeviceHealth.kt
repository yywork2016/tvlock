package com.kidslock.tv.core

import android.Manifest
import android.app.AppOpsManager
import android.content.Context
import android.content.pm.PackageManager
import android.os.Build
import android.os.PowerManager
import android.os.Process
import android.provider.Settings
import com.kidslock.tv.BuildConfig
import com.kidslock.tv.service.LockAccessibilityService
import com.kidslock.tv.service.LockDeviceAdmin
import org.json.JSONObject

/**
 * 管控能力快照，随心跳上报，供家长端「设备管理 → 管控能力」展示。
 *
 * 借鉴 StudyOnTV 家长面板按项列出服务/悬浮窗/使用情况/无障碍状态的做法；
 * 本项目是云端架构，判定仍在 TV 本机做，服务端只按白名单保存快照。
 * 检不出来的能力（例如厂商自启动白名单）**不写键**，让家长端显示「未上报」，
 * 不伪造「已开启」，避免误导排查。
 */
object DeviceHealth {

    fun snapshot(): JSONObject {
        val context = AppGraph.contextOrNull()
        val permissions = JSONObject()
        if (context != null) {
            permissions.put("overlay", overlayGranted(context))
            permissions.put("usage_access", usageAccessGranted(context))
            permissions.put("accessibility", LockAccessibilityService.isEnabled(context))
            permissions.put("device_admin", LockDeviceAdmin.isActive(context))
            permissions.put("battery_optimization_exempt", batteryExempt(context))
            permissions.put("foreground_service", AppGraph.service != null)
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
                permissions.put(
                    "notifications",
                    context.checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) ==
                        PackageManager.PERMISSION_GRANTED
                )
            }
        }
        return JSONObject()
            .put("app_version", BuildConfig.VERSION_NAME)
            .put("android_version", Build.VERSION.RELEASE.orEmpty())
            .put("sdk_int", Build.VERSION.SDK_INT)
            .put("permissions", permissions)
    }

    private fun overlayGranted(context: Context): Boolean =
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) Settings.canDrawOverlays(context) else true

    private fun usageAccessGranted(context: Context): Boolean = runCatching {
        val appOps = context.getSystemService(AppOpsManager::class.java) ?: return false
        appOps.checkOpNoThrow(
            AppOpsManager.OPSTR_GET_USAGE_STATS,
            Process.myUid(),
            context.packageName
        ) == AppOpsManager.MODE_ALLOWED
    }.getOrDefault(false)

    private fun batteryExempt(context: Context): Boolean = runCatching {
        val power = context.getSystemService(PowerManager::class.java) ?: return false
        power.isIgnoringBatteryOptimizations(context.packageName)
    }.getOrDefault(false)
}
