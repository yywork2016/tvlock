package com.kidslock.tv.ui.screens

import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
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
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.kidslock.tv.net.LinkState
import com.kidslock.tv.net.LinkStatus
import com.kidslock.tv.net.buildPairingQrBitmap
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
    onOpenOverlaySettings: () -> Unit,
    onOpenUsageSettings: () -> Unit,
    onOpenAccessibilitySettings: () -> Unit,
    onActivateDeviceAdmin: () -> Unit,
    onRefreshCode: () -> Unit,
    onConfigureServer: (String) -> Unit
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
                        TvButton(text = "刷新配对码", onClick = onRefreshCode)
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
                        .padding(24.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp)
                ) {
                    Text("必要授权", fontSize = 14.sp, color = KidsLockColors.muted)
                    PermissionRow(
                        label = "悬浮窗权限（锁屏遮罩）",
                        granted = overlayGranted,
                        onAction = onOpenOverlaySettings
                    )
                    PermissionRow(
                        label = "使用情况访问（前台应用检测）",
                        granted = usageGranted,
                        onAction = onOpenUsageSettings
                    )
                    PermissionRow(
                        label = "无障碍服务（锁定期拦返回键、秒级抢回前台）",
                        granted = accessibilityGranted,
                        onAction = onOpenAccessibilitySettings
                    )
                    PermissionRow(
                        label = "设备管理员（防止孩子卸载本应用）",
                        granted = deviceAdminActive,
                        onAction = onActivateDeviceAdmin
                    )
                    Text(
                        text = "开机自启由系统广播完成，无需手动设置。四项里悬浮窗与无障碍最关键：前者负责盖住画面，后者负责把 BACK 键吞掉并在切走时立刻抢回前台。",
                        fontSize = 12.sp,
                        color = KidsLockColors.muted
                    )
                    Text(
                        text = "联网后：家长下发的时长、每日上限、连对题数会自动同步；答题记录与观看状态会上报，断网时排队补传。",
                        fontSize = 12.sp,
                        color = KidsLockColors.muted
                    )
                    // 家长入口在锁屏界面上完全不显示，所以把用法留在配对页这一次说明里。
                    Text(
                        text = "以后在电视前维护：长按遥控器「菜单」键 5 秒，输入家长 PIN 即可进入设置。该入口不会提示给孩子。",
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
                        text = "刷新配对码",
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
                .padding(28.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp),
            horizontalAlignment = Alignment.CenterHorizontally
        ) {
            Text("设置服务器地址", fontSize = 22.sp, fontWeight = FontWeight.Bold, color = KidsLockColors.text)
            Text(
                "输入电脑/服务器的 IP:端口，例如 192.168.1.10:8080",
                fontSize = 13.sp,
                color = KidsLockColors.muted
            )
            Text(
                text = "http://${input.ifEmpty { "（未填写）" }}",
                fontSize = 24.sp,
                fontWeight = FontWeight.SemiBold,
                color = KidsLockColors.text,
                modifier = Modifier.padding(vertical = 6.dp)
            )

            keys.chunked(3).forEach { row ->
                Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    row.forEach { key ->
                        TvButton(
                            text = key,
                            modifier = Modifier.width(150.dp).height(54.dp),
                            onClick = { if (input.length < 48) input += key }
                        )
                    }
                }
            }

            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                TvButton(
                    text = "删除",
                    modifier = Modifier.width(150.dp).height(54.dp),
                    onClick = { input = input.dropLast(1) }
                )
                TvButton(
                    text = "清空",
                    modifier = Modifier.width(150.dp).height(54.dp),
                    onClick = { input = "" }
                )
                TvButton(
                    text = "取消",
                    modifier = Modifier.width(150.dp).height(54.dp),
                    onClick = onDismiss
                )
            }
            TvButton(
                text = "保存并连接",
                primary = true,
                modifier = Modifier.fillMaxWidth().height(58.dp),
                onClick = { onConfirm(input) }
            )
            Text("留空保存即回到本地模式", fontSize = 12.sp, color = KidsLockColors.muted)
        }
    }
}

@Composable
private fun PermissionRow(
    label: String,
    granted: Boolean,
    onAction: () -> Unit
) {
    Row(
        modifier = Modifier.fillMaxWidth(),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp)
    ) {
        Text(
            text = if (granted) "已开启" else "未开启",
            fontSize = 13.sp,
            fontWeight = FontWeight.SemiBold,
            color = if (granted) KidsLockColors.green else KidsLockColors.amber
        )
        Text(
            text = label,
            fontSize = 14.sp,
            color = KidsLockColors.text,
            modifier = Modifier.weight(1f)
        )
        TvButton(text = "去开启", onClick = onAction)
    }
}
