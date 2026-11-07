package com.kidslock.tv.ui.screens

import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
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
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.kidslock.tv.net.LinkState
import com.kidslock.tv.net.LinkStatus
import com.kidslock.tv.net.buildPairingQrBitmap
import com.kidslock.tv.ui.components.FocusableSurface
import com.kidslock.tv.ui.components.TvButton
import com.kidslock.tv.ui.theme.KidsLockColors
import kotlinx.coroutines.delay

/**
 * S0 配对页：展示服务端下发的一次性配对码 + 二维码，家长用小程序扫码或手输 6 位码。
 *
 * 这里不再提供「先本地使用」的兜底入口（方案 §TV-08：未绑定不进入答题）。
 * 否则孩子只要清一次应用数据就能跳过配对，拿到一台不受家长管的电视。
 */
@Composable
fun PairingScreen(
    code: String,
    clientId: String,
    linkState: LinkState,
    overlayGranted: Boolean,
    usageGranted: Boolean,
    accessibilityGranted: Boolean,
    deviceAdminActive: Boolean,
    deviceOwnerActive: Boolean,
    onOpenOverlaySettings: () -> Unit,
    onOpenUsageSettings: () -> Unit,
    onOpenAccessibilitySettings: () -> Unit,
    onActivateDeviceAdmin: () -> Unit,
    onStartPermissionGuide: () -> Unit,
    onRefreshCode: () -> Unit,
    onConfigureServer: (String) -> Unit,
    refreshCooldownSeconds: Int = 0
) {
    val continueRequester = remember { FocusRequester() }
    var showServerDialog by remember { mutableStateOf(false) }

    LaunchedEffect(Unit) {
        delay(250)
        runCatching { continueRequester.requestFocus() }
    }

    val (badge, badgeColor) = when (linkState.status) {
        LinkStatus.BOUND -> "已绑定" to KidsLockColors.green
        LinkStatus.WAITING -> "等待绑定" to KidsLockColors.amber
        LinkStatus.CONNECTING -> "连接中" to KidsLockColors.amber
        LinkStatus.ERROR -> "连接异常" to KidsLockColors.red
        LinkStatus.UNCONFIGURED -> "本地模式" to KidsLockColors.muted
    }

    Box(modifier = Modifier.fillMaxSize()) {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(horizontal = 56.dp, vertical = 26.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            Row(
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(16.dp)
            ) {
                Text(
                    text = "家庭电视管控助手 · 电视端",
                    fontSize = 26.sp,
                    fontWeight = FontWeight.Bold,
                    color = KidsLockColors.text
                )
                Text(
                    text = badge,
                    fontSize = 12.sp,
                    color = badgeColor,
                    modifier = Modifier
                        .clip(RoundedCornerShape(999.dp))
                        .background(KidsLockColors.surfaceAlt)
                        .padding(horizontal = 10.dp, vertical = 4.dp)
                )
            }

            Text(
                text = linkState.message.ifEmpty {
                    "首次使用：家长用小程序扫码绑定后，电视立即进入答题锁屏；建议把下面四项授权都开启。"
                },
                fontSize = 15.sp,
                color = KidsLockColors.muted
            )

            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .weight(1f),
                horizontalArrangement = Arrangement.spacedBy(24.dp)
            ) {
                Column(
                    modifier = Modifier
                        .weight(1f)
                        .fillMaxHeight()
                        .clip(RoundedCornerShape(18.dp))
                        .background(KidsLockColors.surface)
                        .border(1.dp, KidsLockColors.line, RoundedCornerShape(18.dp))
                        .padding(24.dp),
                    verticalArrangement = Arrangement.spacedBy(10.dp)
                ) {
                    Text("设备配对码", fontSize = 14.sp, color = KidsLockColors.muted)
                    Text(
                        text = code.chunked(3).joinToString(" "),
                        fontSize = 44.sp,
                        fontWeight = FontWeight.Bold,
                        letterSpacing = 6.sp,
                        color = KidsLockColors.text
                    )
                    Text("client_id：$clientId", fontSize = 12.sp, color = KidsLockColors.muted)
                    Text(
                        text = "服务器：${linkState.serverUrl.ifEmpty { "未配置（本地模式）" }}",
                        fontSize = 12.sp,
                        color = KidsLockColors.muted
                    )

                    val bitmap = remember(linkState.qrPayload) {
                        buildPairingQrBitmap(linkState.qrPayload)
                    }
                    if (bitmap != null) {
                        Image(
                            bitmap = bitmap.asImageBitmap(),
                            contentDescription = "家长端扫码绑定二维码",
                            modifier = Modifier
                                .size(150.dp)
                                .clip(RoundedCornerShape(8.dp))
                                .background(Color.White)
                        )
                        Text("家长端小程序扫此码，或输入上方 6 位配对码", fontSize = 12.sp, color = KidsLockColors.muted)
                    } else {
                        Text(
                            text = "二维码需联网后由服务端生成；离线时仍可本地使用。",
                            fontSize = 12.sp,
                            color = KidsLockColors.muted
                        )
                    }

                    Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                        TvButton(text = "设置服务器地址", onClick = { showServerDialog = true })
                    }
                }

                Column(
                    modifier = Modifier
                        .weight(1f)
                        .fillMaxHeight()
                        .clip(RoundedCornerShape(18.dp))
                        .background(KidsLockColors.surface)
                        .border(1.dp, KidsLockColors.line, RoundedCornerShape(18.dp))
                        .padding(24.dp)
                        .verticalScroll(rememberScrollState()),
                    verticalArrangement = Arrangement.spacedBy(10.dp)
                ) {
                    Text("必需授权", fontSize = 14.sp, color = KidsLockColors.muted)
                    PermissionRow(
                        label = "无障碍服务",
                        hint = "锁定期吞掉返回键、切走即抢回前台",
                        granted = accessibilityGranted,
                        onAction = onOpenAccessibilitySettings
                    )
                    if (!accessibilityGranted) {
                        TvButton(text = "逐项引导开启", primary = true, onClick = onStartPermissionGuide)
                    }
                    if (deviceOwnerActive) {
                        Text(
                            text = "设备所有者已激活：锁定期由系统强制 kiosk。",
                            fontSize = 12.sp,
                            color = KidsLockColors.green
                        )
                    }
                    Text("增强授权（可选，缺少时自动降级）", fontSize = 14.sp, color = KidsLockColors.muted)
                    PermissionRow(
                        label = "设备管理员",
                        granted = deviceAdminActive,
                        optional = true,
                        onAction = onActivateDeviceAdmin
                    )
                    PermissionRow(
                        label = "悬浮窗权限",
                        granted = overlayGranted,
                        optional = true,
                        onAction = onOpenOverlaySettings
                    )
                    PermissionRow(
                        label = "使用情况访问",
                        granted = usageGranted,
                        optional = true,
                        onAction = onOpenUsageSettings
                    )
                    // 家长入口在锁屏界面上完全不显示，所以把用法留在配对页这一次说明里。
                    Text(
                        text = "维护入口：长按「菜单」键 5 秒，输入家长 PIN。",
                        fontSize = 12.sp,
                        color = KidsLockColors.amber
                    )
                }
            }

            Row(
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(18.dp)
            ) {
                Text(
                    text = if (linkState.status == LinkStatus.BOUND) {
                        "已绑定，正在同步家长配置…"
                    } else {
                        "等待家长扫码绑定：绑定成功后电视自动进入答题锁屏，无需在电视上做任何操作。"
                    },
                    fontSize = 14.sp,
                    color = if (linkState.status == LinkStatus.BOUND) KidsLockColors.green else KidsLockColors.amber,
                    modifier = Modifier.weight(1f)
                )
                if (linkState.status != LinkStatus.BOUND) {
                    TvButton(
                        text = if (refreshCooldownSeconds > 0) "刷新配对码（${refreshCooldownSeconds}s）" else "刷新配对码",
                        primary = true,
                        focusRequester = continueRequester,
                        onClick = onRefreshCode
                    )
                }
            }
        }

        if (showServerDialog) {
            ServerAddressDialog(
                current = linkState.serverUrl,
                onDismiss = { showServerDialog = false },
                onConfirm = { value ->
                    showServerDialog = false
                    onConfigureServer(value)
                }
            )
        }
    }
}

/**
 * 电视上输入网址很不友好，所以只让家长敲 IP:端口（数字 + . + :），http:// 自动补齐。
 * 复用遥控器方向键 + OK 键，不依赖系统输入法。
 */
@Composable
private fun ServerAddressDialog(
    current: String,
    onDismiss: () -> Unit,
    onConfirm: (String) -> Unit
) {
    var input by remember {
        mutableStateOf(
            current.removePrefix("https://").removePrefix("http://").trimEnd('/')
        )
    }
    val keys = listOf("1", "2", "3", "4", "5", "6", "7", "8", "9", ".", "0", ":")

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(Color(0xE0070C15)),
        contentAlignment = Alignment.Center
    ) {
        Column(
            modifier = Modifier
                .width(620.dp)
                .clip(RoundedCornerShape(20.dp))
                .background(KidsLockColors.surface)
                .border(1.dp, KidsLockColors.line, RoundedCornerShape(20.dp))
                .padding(horizontal = 24.dp, vertical = 20.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp),
            horizontalAlignment = Alignment.CenterHorizontally
        ) {
            Text("设置服务器地址", fontSize = 20.sp, fontWeight = FontWeight.Bold, color = KidsLockColors.text)
            Text(
                "输入 IP:端口，例如 192.168.1.10:8080（留空保存即回到本地模式）",
                fontSize = 12.sp,
                color = KidsLockColors.muted
            )
            Text(
                text = "http://${input.ifEmpty { "（未填写）" }}",
                fontSize = 20.sp,
                fontWeight = FontWeight.SemiBold,
                color = KidsLockColors.text
            )

            keys.chunked(3).forEach { row ->
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    row.forEach { key ->
                        TvButton(
                            text = key,
                            modifier = Modifier.width(150.dp).height(46.dp),
                            onClick = { if (input.length < 48) input += key }
                        )
                    }
                }
            }

            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                TvButton(
                    text = "删除",
                    modifier = Modifier.width(150.dp).height(46.dp),
                    onClick = { input = input.dropLast(1) }
                )
                TvButton(
                    text = "清空",
                    modifier = Modifier.width(150.dp).height(46.dp),
                    onClick = { input = "" }
                )
                TvButton(
                    text = "取消",
                    modifier = Modifier.width(150.dp).height(46.dp),
                    onClick = onDismiss
                )
            }
            TvButton(
                text = "保存并连接",
                primary = true,
                modifier = Modifier.fillMaxWidth().height(50.dp),
                onClick = { onConfirm(input) }
            )
        }
    }
}

@Composable
private fun PermissionRow(
    label: String,
    hint: String = "",
    granted: Boolean,
    optional: Boolean = false,
    onAction: () -> Unit
) {
    Row(
        modifier = Modifier.fillMaxWidth(),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(10.dp)
    ) {
        Column(
            modifier = Modifier.weight(1f),
            verticalArrangement = Arrangement.spacedBy(2.dp)
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(
                    text = label,
                    fontSize = 15.sp,
                    fontWeight = FontWeight.SemiBold,
                    color = KidsLockColors.text,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                    modifier = Modifier.weight(1f, fill = false)
                )
                Text(
                    text = when {
                        granted -> "已开启"
                        optional -> "未开启（可选）"
                        else -> "未开启"
                    },
                    fontSize = 12.sp,
                    color = when {
                        granted -> KidsLockColors.green
                        optional -> KidsLockColors.muted
                        else -> KidsLockColors.amber
                    },
                    modifier = Modifier.padding(start = 8.dp)
                )
            }
            if (hint.isNotEmpty()) {
                Text(
                    text = hint,
                    fontSize = 11.sp,
                    color = KidsLockColors.muted,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis
                )
            }
        }
        if (!granted) {
            FocusableSurface(
                modifier = Modifier
                    .width(84.dp)
                    .height(36.dp),
                contentPadding = PaddingValues(horizontal = 6.dp, vertical = 2.dp),
                onClick = onAction
            ) {
                Text(
                    text = "去开启",
                    fontSize = 14.sp,
                    fontWeight = FontWeight.SemiBold,
                    color = KidsLockColors.text
                )
            }
        }
    }
}
