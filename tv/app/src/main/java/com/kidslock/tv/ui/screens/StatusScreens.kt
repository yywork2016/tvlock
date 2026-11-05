package com.kidslock.tv.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.kidslock.tv.core.SessionUi
import com.kidslock.tv.ui.components.TvButton
import com.kidslock.tv.ui.theme.KidsLockColors
import kotlinx.coroutines.delay

/** S4 今日结束：答题也无法解锁，只能家长 PIN。 */
@Composable
fun TodayEndScreen(
    ui: SessionUi,
    onParentPin: () -> Unit
) {
    val requester = remember { FocusRequester() }
    LaunchedEffect(Unit) {
        delay(250)
        runCatching { requester.requestFocus() }
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(64.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(14.dp, Alignment.CenterVertically)
    ) {
        Box(
            modifier = Modifier
                .size(96.dp)
                .clip(CircleShape)
                .background(KidsLockColors.surfaceAlt),
            contentAlignment = Alignment.Center
        ) {
            Text(text = "终", fontSize = 36.sp, color = KidsLockColors.amber)
        }
        Text(
            text = "今天的电视时间用完啦",
            fontSize = 38.sp,
            fontWeight = FontWeight.Bold,
            color = KidsLockColors.text
        )
        Text(
            text = "已看 ${ui.dailyUsedSeconds / 60} 分钟，上限 ${ui.dailyLimitSeconds / 60} 分钟。明天 0 点重新开始。",
            fontSize = 17.sp,
            color = KidsLockColors.muted,
            textAlign = TextAlign.Center
        )
        TvButton(
            text = "家长输 PIN 临时解锁",
            primary = true,
            focusRequester = requester,
            onClick = onParentPin
        )
        // 不下发「长按菜单键」之类的提示：入口对普通操作不可见（方案 §TV-10）。
        Text(
            text = "需要更多时间？家长可以在手机上调整或临时解锁。",
            fontSize = 13.sp,
            color = KidsLockColors.muted
        )
    }
}

/** S5 家长暂停：不显示题目，只能家长恢复。 */
@Composable
fun ParentPausedScreen(
    onParentPin: () -> Unit
) {
    val requester = remember { FocusRequester() }
    LaunchedEffect(Unit) {
        delay(250)
        runCatching { requester.requestFocus() }
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(64.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(14.dp, Alignment.CenterVertically)
    ) {
        Box(
            modifier = Modifier
                .size(96.dp)
                .clip(CircleShape)
                .background(KidsLockColors.surfaceAlt),
            contentAlignment = Alignment.Center
        ) {
            Text(text = "停", fontSize = 36.sp, color = KidsLockColors.amber)
        }
        Text(
            text = "家长暂停了电视",
            fontSize = 38.sp,
            fontWeight = FontWeight.Bold,
            color = KidsLockColors.text
        )
        Text(
            text = "恢复观看需要家长输入 PIN。",
            fontSize = 17.sp,
            color = KidsLockColors.muted
        )
        TvButton(
            text = "家长输 PIN 恢复",
            primary = true,
            focusRequester = requester,
            onClick = onParentPin
        )
    }
}
