package com.kidslock.tv.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.kidslock.tv.ui.components.TvButton
import com.kidslock.tv.ui.theme.KidsLockColors
import kotlinx.coroutines.delay

/** S0 配对页：只展示配对码，不出现任何账号 / 密码 / 第三方登录入口。 */
@Composable
fun PairingScreen(
    code: String,
    clientId: String,
    overlayGranted: Boolean,
    usageGranted: Boolean,
    onOpenOverlaySettings: () -> Unit,
    onOpenUsageSettings: () -> Unit,
    onRefreshCode: () -> Unit,
    onContinue: () -> Unit
) {
    val continueRequester = remember { FocusRequester() }
    LaunchedEffect(Unit) {
        delay(250)
        runCatching { continueRequester.requestFocus() }
    }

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
                text = "锁屏小课堂 · 电视端",
                fontSize = 26.sp,
                fontWeight = FontWeight.Bold,
                color = KidsLockColors.text
            )
            Text(
                text = "本地模式",
                fontSize = 12.sp,
                color = KidsLockColors.amber,
                modifier = Modifier
                    .clip(RoundedCornerShape(999.dp))
                    .background(KidsLockColors.surfaceAlt)
                    .padding(horizontal = 10.dp, vertical = 4.dp)
            )
        }

        Text(
            text = "首次使用：完成必要授权后，电视会立即进入答题锁屏。",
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
                    text = "配对码每 5 分钟自动刷新。绑定与远程配置需家长端上线后启用，当前版本离线运行。",
                    fontSize = 12.sp,
                    color = KidsLockColors.muted
                )
                TvButton(text = "刷新配对码", onClick = onRefreshCode)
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
                Text(
                    text = "开机自启由系统广播完成，无需手动设置。部分品牌需要在设置中允许「显示在其他应用上层」。",
                    fontSize = 12.sp,
                    color = KidsLockColors.muted
                )
            }
        }

        Row(
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(18.dp)
        ) {
            TvButton(
                text = "先本地使用（进入锁屏）",
                primary = true,
                focusRequester = continueRequester,
                onClick = onContinue
            )
            Text(
                text = "进入后电视会立即锁定，答对题目才会放开观看。",
                fontSize = 13.sp,
                color = KidsLockColors.muted
            )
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
