package com.kidslock.tv.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.kidslock.tv.ui.components.FocusableSurface
import com.kidslock.tv.ui.components.TvButton
import com.kidslock.tv.ui.theme.KidsLockColors
import kotlinx.coroutines.delay

/** 家长 PIN 入口：应用内置数字键盘，完全不依赖系统输入法。 */
@Composable
fun ParentGateOverlay(
    title: String,
    hasPin: Boolean,
    errorText: String?,
    onCancel: () -> Unit,
    onSubmit: (String) -> Unit,
    /** 非空时只展示说明，不出现键盘（例如 PIN 只能由手机端下发）。 */
    blockedMessage: String? = null
) {
    var input by remember { mutableStateOf("") }
    val firstRequester = remember { FocusRequester() }
    LaunchedEffect(Unit) {
        delay(200)
        runCatching { firstRequester.requestFocus() }
    }

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(Color(0xE6070C15)),
        contentAlignment = Alignment.Center
    ) {
        Column(
            modifier = Modifier
                .clip(RoundedCornerShape(22.dp))
                .background(KidsLockColors.surface)
                .border(1.dp, KidsLockColors.line, RoundedCornerShape(22.dp))
                .padding(horizontal = 40.dp, vertical = 20.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            Text(
                text = title,
                fontSize = 22.sp,
                fontWeight = FontWeight.Bold,
                color = KidsLockColors.text
            )
            Text(
                text = when {
                    blockedMessage != null -> blockedMessage
                    hasPin -> "方向键移动，OK 键输入；连续 5 次错误将锁定 10 分钟。"
                    else -> "请先在家长小程序设置 6 位 PIN，设置后会同步到这台电视。"
                },
                fontSize = 12.sp,
                color = KidsLockColors.muted,
                textAlign = TextAlign.Center
            )

            if (blockedMessage != null) {
                TvButton(text = "关闭", onClick = onCancel)
                return@Column
            }

            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                repeat(6) { index ->
                    Box(
                        modifier = Modifier
                            .size(44.dp)
                            .clip(RoundedCornerShape(9.dp))
                            .background(KidsLockColors.surfaceAlt)
                            .border(1.dp, KidsLockColors.line, RoundedCornerShape(9.dp)),
                        contentAlignment = Alignment.Center
                    ) {
                        Text(
                            text = input.getOrNull(index)?.toString().orEmpty(),
                            fontSize = 20.sp,
                            fontWeight = FontWeight.Bold,
                            color = KidsLockColors.text
                        )
                    }
                }
            }

            if (!errorText.isNullOrEmpty()) {
                Text(
                    text = errorText,
                    fontSize = 13.sp,
                    color = KidsLockColors.red
                )
            }

            val digits = listOf("1", "2", "3", "4", "5", "6", "7", "8", "9")
            for (rowIndex in 0..2) {
                Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    for (columnIndex in 0..2) {
                        val digit = digits[rowIndex * 3 + columnIndex]
                        PinKey(
                            text = digit,
                            focusRequester = if (rowIndex == 0 && columnIndex == 0) firstRequester else null,
                            onClick = {
                                if (input.length < 6) input += digit
                            }
                        )
                    }
                }
            }
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                PinKey(text = "删除", onClick = { input = input.dropLast(1) })
                PinKey(text = "0", onClick = { if (input.length < 6) input += "0" })
                PinKey(
                    text = "确认",
                    enabled = input.length == 6,
                    onClick = {
                        val pin = input
                        input = ""
                        onSubmit(pin)
                    }
                )
            }

            TvButton(text = "取消", onClick = onCancel)
        }
    }
}

@Composable
private fun PinKey(
    text: String,
    enabled: Boolean = true,
    focusRequester: FocusRequester? = null,
    onClick: () -> Unit
) {
    FocusableSurface(
        modifier = Modifier.size(width = 96.dp, height = 48.dp),
        enabled = enabled,
        focusRequester = focusRequester,
        contentPadding = PaddingValues(horizontal = 6.dp, vertical = 2.dp),
        onClick = onClick
    ) {
        Text(
            text = text,
            fontSize = 18.sp,
            fontWeight = FontWeight.SemiBold,
            color = if (enabled) KidsLockColors.text else KidsLockColors.muted
        )
    }
}

/** 家长设置面板：配对码、网络、今日用量、四项授权、暂停/恢复、临时解锁、恢复默认、审计。 */
@Composable
fun ParentPanelScreen(
    pairingCode: String,
    clientId: String,
    online: Boolean,
    childName: String?,
    dailyUsedSeconds: Int,
    dailyLimitSeconds: Int,
    parentPaused: Boolean,
    overlayGranted: Boolean,
    accessibilityGranted: Boolean,
    deviceAdminActive: Boolean,
    auditLines: List<String>,
    onRefreshCode: () -> Unit,
    onPause: () -> Unit,
    onResume: () -> Unit,
    onTempUnlock: () -> Unit,
    onResetSettings: () -> Unit,
    onOpenOverlaySettings: () -> Unit,
    onOpenAccessibilitySettings: () -> Unit,
    onActivateDeviceAdmin: () -> Unit,
    onClose: () -> Unit
) {
    val closeRequester = remember { FocusRequester() }
    LaunchedEffect(Unit) {
        delay(200)
        runCatching { closeRequester.requestFocus() }
    }

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(Color(0xE6070C15)),
        contentAlignment = Alignment.Center
    ) {
        Column(
            modifier = Modifier
                .clip(RoundedCornerShape(24.dp))
                .background(KidsLockColors.surface)
                .border(1.dp, KidsLockColors.line, RoundedCornerShape(24.dp))
                .padding(horizontal = 40.dp, vertical = 24.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp)
        ) {
            Text(
                text = "家长设置",
                fontSize = 24.sp,
                fontWeight = FontWeight.Bold,
                color = KidsLockColors.text
            )

            Row(horizontalArrangement = Arrangement.spacedBy(16.dp)) {
                InfoBox("配对码", pairingCode.chunked(3).joinToString(" "), 22.sp)
                InfoBox("当前档案", childName ?: "未选择", 18.sp)
                InfoBox("今日已看", "${dailyUsedSeconds / 60} / ${dailyLimitSeconds / 60} 分钟", 18.sp)
                InfoBox("网络", if (online) "已连接" else "未连接", 18.sp)
            }

            Row(horizontalArrangement = Arrangement.spacedBy(14.dp)) {
                InfoBox("client_id", clientId, 12.sp, width = 240.dp)
                InfoBox("悬浮窗", if (overlayGranted) "已开启" else "未开启", 15.sp, width = 140.dp)
                InfoBox("无障碍", if (accessibilityGranted) "已开启" else "未开启", 15.sp, width = 140.dp)
                InfoBox("防卸载", if (deviceAdminActive) "已激活" else "未激活", 15.sp, width = 140.dp)
            }

            Row(horizontalArrangement = Arrangement.spacedBy(14.dp)) {
                TvButton(text = "刷新配对码", onClick = onRefreshCode)
                if (parentPaused) {
                    TvButton(text = "恢复保护", primary = true, onClick = onResume)
                } else {
                    TvButton(text = "暂停保护", onClick = onPause)
                }
                TvButton(text = "临时解锁 10 分钟", onClick = onTempUnlock)
            }

            Row(horizontalArrangement = Arrangement.spacedBy(14.dp)) {
                TvButton(text = "恢复默认设置", onClick = onResetSettings)
                if (!overlayGranted) {
                    TvButton(text = "开启悬浮窗权限", onClick = onOpenOverlaySettings)
                }
                if (!accessibilityGranted) {
                    TvButton(text = "开启无障碍守卫", onClick = onOpenAccessibilitySettings)
                }
                if (!deviceAdminActive) {
                    TvButton(text = "开启防卸载", onClick = onActivateDeviceAdmin)
                }
                TvButton(text = "退出设置", primary = true, focusRequester = closeRequester, onClick = onClose)
            }

            // 方案 §TV-10：入口不可见，但进出都要留痕，家长在面板里能直接看到。
            Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
                Text(text = "最近操作审计", fontSize = 12.sp, color = KidsLockColors.muted)
                if (auditLines.isEmpty()) {
                    Text(text = "暂无记录", fontSize = 11.sp, color = KidsLockColors.muted)
                } else {
                    auditLines.take(4).forEach { line ->
                        Text(text = line, fontSize = 11.sp, color = KidsLockColors.muted)
                    }
                }
            }
        }
    }
}

@Composable
private fun InfoBox(
    label: String,
    value: String,
    valueSize: androidx.compose.ui.unit.TextUnit,
    width: androidx.compose.ui.unit.Dp = 190.dp
) {
    Column(
        modifier = Modifier
            .width(width)
            .clip(RoundedCornerShape(14.dp))
            .background(KidsLockColors.surfaceAlt)
            .padding(horizontal = 16.dp, vertical = 12.dp),
        verticalArrangement = Arrangement.spacedBy(4.dp)
    ) {
        Text(text = label, fontSize = 12.sp, color = KidsLockColors.muted)
        Text(
            text = value,
            fontSize = valueSize,
            fontWeight = FontWeight.SemiBold,
            color = KidsLockColors.text
        )
    }
}
