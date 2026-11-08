package com.kidslock.tv.ui.screens

import android.content.pm.PackageManager
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.State
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.kidslock.tv.core.FeedbackKind
import com.kidslock.tv.core.SessionUi
import com.kidslock.tv.core.gradeLabel
import com.kidslock.tv.ui.components.TvButton
import com.kidslock.tv.ui.components.tapClick
import com.kidslock.tv.ui.theme.KidsLockColors

/** S2 答题页：题干一次性呈现，选中即提交，不允许跳过。 */
@Composable
fun QuizScreen(
    ui: SessionUi,
    showExplanation: Boolean,
    selectedState: State<Int>,
    onPick: (Int) -> Unit,
    onDismissWrong: () -> Unit
) {
    // 在 QuizScreen 内部读取选中状态：读取点就在本组合范围内，
    // 索引变化时一定能触发本页重组（外部读到的值再传参可能被跳过）。
    val selected = selectedState.value
    // 平板/手机没有方向键，操作提示按设备能力切换。
    val touchDevice = LocalContext.current.packageManager
        .hasSystemFeature(PackageManager.FEATURE_TOUCHSCREEN)
    val question = ui.question
    // 答题反馈期间隐藏选中框，避免遮罩下误触；冷却期仍保留选中，仅仅忽略提交。
    val inputLocked = ui.feedback != FeedbackKind.NONE
    val optionCount = question?.options?.size ?: 0

    Box(modifier = Modifier.fillMaxSize()) {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(horizontal = 48.dp, vertical = 26.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp)
        ) {
            QuizHeader(ui)

            if (question == null) {
                Text(
                    text = "题目暂时用完了，请家长补充题库。",
                    fontSize = 24.sp,
                    color = KidsLockColors.muted
                )
            } else {
                Column(
                    modifier = Modifier
                        .fillMaxWidth()
                        .weight(1f)
                        .clip(RoundedCornerShape(20.dp))
                        .background(KidsLockColors.surface)
                        .border(1.dp, KidsLockColors.line, RoundedCornerShape(20.dp))
                        .padding(horizontal = 28.dp, vertical = 20.dp),
                    verticalArrangement = Arrangement.spacedBy(14.dp)
                ) {
                    Text(
                        text = "科目 · ${question.subject.label}",
                        fontSize = 13.sp,
                        color = KidsLockColors.amber
                    )
                    Text(
                        text = question.stem,
                        fontSize = 32.sp,
                        // 小米电视的 CJK 字体 ascent/descent 度量很紧，默认行距在长题干换行时
                        // 第二行几乎贴着第一行，必须显式给行高（约 1.45 倍）。
                        lineHeight = 46.sp,
                        fontWeight = FontWeight.Bold,
                        color = KidsLockColors.text
                    )

                    // 选项区纯展示：选中索引由 LockActivity 在 dispatchKeyEvent 里维护。
                    // 这台电视上 Compose 的 focusable 节点经常拿不到焦点（冷启动、切回前台后
                    // 首次按键只用来抢焦点），所以方向键改在 Activity 层统一接管，
                    // 与多数电视应用的按键处理方式一致，行为完全确定。
                    Column(
                        modifier = Modifier.fillMaxWidth(),
                        verticalArrangement = Arrangement.spacedBy(12.dp)
                    ) {
                        for (rowIndex in 0 until (optionCount + 1) / 2) {
                            Row(
                                modifier = Modifier.fillMaxWidth(),
                                horizontalArrangement = Arrangement.spacedBy(14.dp)
                            ) {
                                for (columnIndex in 0..1) {
                                    val optionIndex = rowIndex * 2 + columnIndex
                                    if (optionIndex < optionCount) {
                                        OptionCard(
                                            text = "${'A' + optionIndex}. ${question.options[optionIndex]}",
                                            selected = !inputLocked && selected == optionIndex,
                                            onTap = { if (!inputLocked) onPick(optionIndex) },
                                            modifier = Modifier
                                                .weight(1f)
                                                .height(82.dp)
                                        )
                                    } else {
                                        Spacer(modifier = Modifier.weight(1f))
                                    }
                                }
                            }
                        }
                    }
                }
            }

            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically
            ) {
                Text(
                    text = ui.notice ?: "答对可观看 ${ui.rewardMinutes} 分钟",
                    fontSize = 14.sp,
                    color = if (ui.notice != null) KidsLockColors.amber else KidsLockColors.muted
                )
                // 家长入口刻意不在这里提示（方案 §TV-10「普通操作不可见入口」）：
                // 孩子看不到入口，也就不会去试着按。家长侧引导在配对页与小程序里。
                Text(
                    text = if (touchDevice) "点按选项即可作答" else "方向键选择，OK 键确认",
                    fontSize = 12.sp,
                    color = KidsLockColors.muted
                )
            }
        }

        when {
            ui.feedback == FeedbackKind.CORRECT -> CorrectFeedback(ui)
            ui.feedback == FeedbackKind.WRONG -> WrongFeedback(ui, showExplanation, onDismissWrong)
            ui.feedback == FeedbackKind.GRADING -> GradingFeedback("正在批改，请稍候…", null)
            ui.feedback == FeedbackKind.GRADING_FAILED -> GradingFeedback("判分失败，请检查网络后换一题", onDismissWrong)
            ui.cooldownSeconds > 0 -> CooldownFeedback(ui.cooldownSeconds)
        }
    }
}

/** 选项卡片：选中状态完全由外部索引决定，不参与 Compose 焦点竞争。 */
@Composable
private fun OptionCard(
    text: String,
    selected: Boolean,
    onTap: () -> Unit,
    modifier: Modifier = Modifier
) {
    val shape = RoundedCornerShape(16.dp)
    // 选中态用短促的动画过渡。
    // 除了视觉更顺，这台电视的合成器在「纯静态重绘」时偶尔不真正上屏
    // （状态已更新但画面还是旧的），有动画时 Compose 会连续出帧，刷新是确定的。
    val fill by animateColorAsState(
        targetValue = if (selected) KidsLockColors.surfaceAlt else KidsLockColors.surface,
        animationSpec = tween(durationMillis = 120),
        label = "optionFill"
    )
    val ringColor by animateColorAsState(
        targetValue = if (selected) KidsLockColors.focus else KidsLockColors.line,
        animationSpec = tween(durationMillis = 120),
        label = "optionRingColor"
    )
    val ringWidth by animateDpAsState(
        targetValue = if (selected) 3.dp else 1.dp,
        animationSpec = tween(durationMillis = 120),
        label = "optionRingWidth"
    )

    Box(
        modifier = modifier
            .clip(shape)
            .background(fill)
            .border(ringWidth, ringColor, shape)
            .tapClick(enabled = true, onClick = onTap),
        contentAlignment = Alignment.Center
    ) {
        Text(
            text = text,
            fontSize = 20.sp,
            lineHeight = 28.sp,
            color = KidsLockColors.text,
            modifier = Modifier.padding(horizontal = 18.dp, vertical = 8.dp)
        )
    }
}

@Composable
private fun GradingFeedback(text: String, onRetry: (() -> Unit)?) {
    Column(
        modifier = Modifier.fillMaxWidth().padding(vertical = 12.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(10.dp)
    ) {
        Text(text = text, fontSize = 16.sp, color = KidsLockColors.amber)
        if (onRetry != null) {
            TvButton(text = "换一题", onClick = onRetry)
        }
    }
}

@Composable
private fun QuizHeader(ui: SessionUi) {
    Row(
        modifier = Modifier.fillMaxWidth(),
        horizontalArrangement = Arrangement.SpaceBetween,
        verticalAlignment = Alignment.CenterVertically
    ) {
        Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(
                text = "${ui.child?.name.orEmpty()} · ${gradeLabel(ui.child?.grade ?: 0)}",
                fontSize = 18.sp,
                fontWeight = FontWeight.SemiBold,
                color = KidsLockColors.text
            )
            Text(
                text = "连续答对 ${ui.streak}/${ui.requiredCorrect} 题解锁",
                fontSize = 14.sp,
                color = KidsLockColors.muted
            )
        }
        Column(horizontalAlignment = Alignment.End, verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(
                text = "今日已看 ${ui.dailyUsedSeconds / 60} 分钟",
                fontSize = 14.sp,
                color = KidsLockColors.muted
            )
            Text(
                text = if (ui.dailyLimitSeconds > 0) {
                    "每日上限 ${ui.dailyLimitSeconds / 60} 分钟"
                } else {
                    "每日上限未设置"
                },
                fontSize = 12.sp,
                color = KidsLockColors.muted
            )
        }
    }
}

@Composable
private fun CorrectFeedback(ui: SessionUi) {
    FeedbackScrim {
        Text(
            text = "答对啦！",
            fontSize = 46.sp,
            fontWeight = FontWeight.Bold,
            color = KidsLockColors.green
        )
        Text(
            text = if (ui.streak >= ui.requiredCorrect) {
                "电视即将解锁 ${ui.rewardMinutes} 分钟"
            } else {
                "还差 ${ui.requiredCorrect - ui.streak} 题，继续加油"
            },
            fontSize = 20.sp,
            color = KidsLockColors.text
        )
    }
}

@Composable
private fun WrongFeedback(
    ui: SessionUi,
    showExplanation: Boolean,
    onDismissWrong: () -> Unit
) {
    val question = ui.question ?: return
    val correctText = question.options.getOrNull(question.correctIndex).orEmpty()
    val requester = remember { FocusRequester() }
    LaunchedEffect(ui.feedbackDismissible) {
        if (ui.feedbackDismissible) {
            runCatching { requester.requestFocus() }
        }
    }

    FeedbackScrim {
        Text(
            text = "答错了",
            fontSize = 42.sp,
            fontWeight = FontWeight.Bold,
            color = KidsLockColors.red
        )
        Text(
            text = "正确答案：$correctText",
            fontSize = 24.sp,
            lineHeight = 34.sp,
            fontWeight = FontWeight.SemiBold,
            color = KidsLockColors.text
        )
        // 解析文案有时本身就是「正确答案：X」，与上面一行重复，这里跳过。
        val explanation = question.explanation.trim()
        if (showExplanation && explanation.isNotEmpty() && explanation != "正确答案：$correctText") {
            Text(
                text = explanation,
                fontSize = 16.sp,
                lineHeight = 26.sp,
                color = KidsLockColors.muted
            )
        }
        TvButton(
            text = if (ui.feedbackDismissible) {
                "换一题"
            } else {
                "换一题（${ui.feedbackSecondsLeft} 秒后）"
            },
            enabled = ui.feedbackDismissible,
            primary = true,
            focusRequester = requester,
            onClick = onDismissWrong
        )
    }
}

@Composable
private fun CooldownFeedback(seconds: Int) {
    FeedbackScrim {
        Text(
            text = "再想一想…",
            fontSize = 40.sp,
            fontWeight = FontWeight.Bold,
            color = KidsLockColors.amber
        )
        Text(
            text = "$seconds 秒后才能继续作答",
            fontSize = 18.sp,
            color = KidsLockColors.muted
        )
    }
}

@Composable
private fun FeedbackScrim(content: @Composable () -> Unit) {
    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(Color(0xD9070C15)),
        contentAlignment = Alignment.Center
    ) {
        Column(
            modifier = Modifier
                .clip(RoundedCornerShape(20.dp))
                .background(KidsLockColors.surface)
                .border(1.dp, KidsLockColors.line, RoundedCornerShape(20.dp))
                .padding(horizontal = 48.dp, vertical = 34.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.spacedBy(14.dp),
            content = { content() }
        )
    }
}
