package com.kidslock.tv.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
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
import androidx.compose.runtime.key
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.kidslock.tv.core.FeedbackKind
import com.kidslock.tv.core.SessionUi
import com.kidslock.tv.ui.components.FocusableSurface
import com.kidslock.tv.ui.components.TvButton
import com.kidslock.tv.ui.theme.KidsLockColors
import kotlinx.coroutines.delay

/** S2 答题页：题干一次性呈现，选中即提交，不允许跳过。 */
@Composable
fun QuizScreen(
    ui: SessionUi,
    showExplanation: Boolean,
    onAnswer: (Int) -> Unit,
    onDismissWrong: () -> Unit
) {
    val question = ui.question
    // 答题反馈期间关闭选项焦点，避免遮罩下误触；冷却期仍保留焦点，仅仅忽略提交。
    val inputLocked = ui.feedback != FeedbackKind.NONE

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
                        fontWeight = FontWeight.Bold,
                        color = KidsLockColors.text
                    )

                    key(question.id) {
                        val requesters = remember {
                            List(question.options.size) { FocusRequester() }
                        }
                        LaunchedEffect(Unit) {
                            delay(200)
                            requesters.firstOrNull()?.let { runCatching { it.requestFocus() } }
                        }
                        Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                            for (rowIndex in 0 until (question.options.size + 1) / 2) {
                                Row(
                                    modifier = Modifier.fillMaxWidth(),
                                    horizontalArrangement = Arrangement.spacedBy(14.dp)
                                ) {
                                    for (columnIndex in 0..1) {
                                        val optionIndex = rowIndex * 2 + columnIndex
                                        if (optionIndex < question.options.size) {
                                            FocusableSurface(
                                                modifier = Modifier
                                                    .weight(1f)
                                                    .height(82.dp),
                                                enabled = !inputLocked,
                                                focusRequester = requesters.getOrNull(optionIndex),
                                                contentPadding = PaddingValues(horizontal = 18.dp, vertical = 8.dp),
                                                onClick = { onAnswer(optionIndex) }
                                            ) {
                                                Text(
                                                    text = "${'A' + optionIndex}. ${question.options[optionIndex]}",
                                                    fontSize = 20.sp,
                                                    color = KidsLockColors.text
                                                )
                                            }
                                        } else {
                                            Spacer(modifier = Modifier.weight(1f))
                                        }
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
                    text = "方向键选择，OK 键确认",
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
                text = "${ui.child?.name.orEmpty()} · ${ui.child?.grade ?: 0} 年级",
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
            fontWeight = FontWeight.SemiBold,
            color = KidsLockColors.text
        )
        if (showExplanation) {
            Text(
                text = question.explanation,
                fontSize = 16.sp,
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
