package com.kidslock.tv.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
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
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.kidslock.tv.core.ChildProfile
import com.kidslock.tv.core.gradeLabel
import com.kidslock.tv.ui.components.FocusableSurface
import com.kidslock.tv.ui.theme.KidsLockColors
import kotlinx.coroutines.delay

/** TV-11 谁在看：多孩家庭先选档案，本次会话固定。 */
@Composable
fun ChildSelectScreen(
    children: List<ChildProfile>,
    defaultChildId: String?,
    onPick: (String) -> Unit
) {
    val requesters = remember { children.map { FocusRequester() } }
    LaunchedEffect(Unit) {
        delay(250)
        requesters.firstOrNull()?.let { runCatching { it.requestFocus() } }
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(horizontal = 64.dp, vertical = 56.dp),
        verticalArrangement = Arrangement.spacedBy(20.dp)
    ) {
        Text(
            text = "谁在看电视？",
            fontSize = 34.sp,
            fontWeight = FontWeight.Bold,
            color = KidsLockColors.text
        )
        Text(
            text = "选择后本次会话固定在该档案；从默认档案切到其他档案需要家长 PIN。",
            fontSize = 16.sp,
            color = KidsLockColors.muted
        )

        Row(horizontalArrangement = Arrangement.spacedBy(24.dp)) {
            children.forEachIndexed { index, child ->
                FocusableSurface(
                    modifier = Modifier
                        .width(280.dp)
                        .height(230.dp),
                    focusRequester = requesters.getOrNull(index),
                    onClick = { onPick(child.id) }
                ) {
                    Column(
                        horizontalAlignment = Alignment.CenterHorizontally,
                        verticalArrangement = Arrangement.spacedBy(10.dp)
                    ) {
                        Box(
                            modifier = Modifier
                                .size(92.dp)
                                .clip(CircleShape)
                                .background(KidsLockColors.accent),
                            contentAlignment = Alignment.Center
                        ) {
                            Text(
                                text = child.name.take(1),
                                fontSize = 40.sp,
                                fontWeight = FontWeight.Bold,
                                color = KidsLockColors.text
                            )
                        }
                        Text(
                            text = child.name,
                            fontSize = 26.sp,
                            fontWeight = FontWeight.Bold,
                            color = KidsLockColors.text
                        )
                        Text(
                            text = gradeLabel(child.grade),
                            fontSize = 15.sp,
                            color = KidsLockColors.muted
                        )
                        if (child.id == defaultChildId) {
                            Text(
                                text = "默认档案",
                                fontSize = 12.sp,
                                color = KidsLockColors.amber
                            )
                        }
                    }
                }
            }
        }
    }
}
