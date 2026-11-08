package com.kidslock.tv.ui.components

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.focusable
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.key.KeyEventType
import androidx.compose.ui.input.key.key
import androidx.compose.ui.input.key.onKeyEvent
import androidx.compose.ui.input.key.type
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.kidslock.tv.ui.theme.KidsLockColors

/**
 * 电视端可聚焦容器：遥控器方向键移动，OK / Enter 触发。
 * 选中态使用橙色描边 + 高亮填充，保证远距离可辨识。
 */
@Composable
fun FocusableSurface(
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
    focusRequester: FocusRequester? = null,
    fillColor: Color? = null,
    contentPadding: PaddingValues = PaddingValues(horizontal = 26.dp, vertical = 16.dp),
    onClick: () -> Unit,
    content: @Composable BoxScope.() -> Unit
) {
    var focused by remember { mutableStateOf(false) }
    val requester = focusRequester ?: remember { FocusRequester() }
    val targetFill = fillColor ?: if (focused) KidsLockColors.surfaceAlt else KidsLockColors.surface
    val shape = RoundedCornerShape(16.dp)

    Box(
        modifier = modifier
            .focusRequester(requester)
            .onFocusChanged { focused = it.isFocused }
            .onKeyEvent { event ->
                if (!enabled) return@onKeyEvent false
                if (event.type != KeyEventType.KeyUp) return@onKeyEvent false
                val key = event.key
                if (key == Key.DirectionCenter ||
                    key == Key.Enter ||
                    key == Key.NumPadEnter
                ) {
                    onClick()
                    true
                } else {
                    false
                }
            }
            .focusable(enabled)
            .tapClick(enabled, onClick)
            .clip(shape)
            .background(targetFill)
            .border(1.dp, KidsLockColors.line, shape),
        contentAlignment = Alignment.Center
    ) {
        Box(
            modifier = Modifier.fillMaxSize().padding(contentPadding),
            contentAlignment = Alignment.Center
        ) {
            content()
        }

        // 焦点框单独做成一班子节点：获得/失去焦点时增删这一层会触发布局与重绘。
        // 只改 border 的宽度/颜色属于纯绘制变更，个别电视上会漏掉首帧刷新，
        // 表现为「有焦点但看不到橙色选中框」。
        if (focused) {
            Box(
                modifier = Modifier
                    .matchParentSize()
                    .border(3.dp, KidsLockColors.focus, shape)
            )
        }
    }
}

/** 触摸屏点击：与遥控器按键通道并行，互不干扰（平板没有方向键时靠它）。 */
internal fun Modifier.tapClick(enabled: Boolean, onClick: () -> Unit): Modifier =
    if (!enabled) {
        this
    } else {
        pointerInput(onClick) {
            detectTapGestures(onTap = { onClick() })
        }
    }

@Composable
fun TvButton(
    text: String,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
    primary: Boolean = false,
    focusRequester: FocusRequester? = null,
    onClick: () -> Unit
) {
    FocusableSurface(
        modifier = modifier.defaultMinSize(minWidth = 140.dp, minHeight = 60.dp),
        enabled = enabled,
        focusRequester = focusRequester,
        fillColor = if (primary) KidsLockColors.accent else null,
        onClick = onClick
    ) {
        Text(
            text = text,
            color = if (enabled) KidsLockColors.text else KidsLockColors.muted,
            fontSize = 20.sp,
            fontWeight = FontWeight.SemiBold,
            textAlign = TextAlign.Center
        )
    }
}
