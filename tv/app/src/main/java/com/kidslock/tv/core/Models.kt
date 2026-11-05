package com.kidslock.tv.core

/** 科目分类，与自定义题库的段名一一对应。 */
enum class Subject(val label: String) {
    MATH("数学"),
    PINYIN("拼音"),
    ENGLISH("英语"),
    POETRY("古诗"),
    CUSTOM("自定义");

    companion object {
        /** 服务端 questions.subject 取值 → 本地科目标签。未知题型归到自定义。 */
        fun fromServer(value: String?): Subject = when (value?.lowercase()) {
            "math" -> MATH
            "pinyin", "chinese", "hanzi" -> PINYIN
            "english" -> ENGLISH
            "poetry" -> POETRY
            else -> CUSTOM
        }
    }
}

/** 孩子档案。M0 只内置本地示例档案，后续由家长端下发。 */
data class ChildProfile(
    val id: String,
    val name: String,
    val grade: Int
)

object Children {
    val all: List<ChildProfile> = listOf(
        ChildProfile("child_ming", "小明", 3),
        ChildProfile("child_lan", "小兰", 1)
    )

    fun find(id: String?): ChildProfile? = all.firstOrNull { it.id == id }
}

/**
 * 一道选择题。options 已打乱，正确下标以本次下发的顺序为准。
 *
 * serveId 非空表示这道题来自服务端（/device/quiz/next），上报答题时要原样回传，
 * 服务端据此用 question_serves.correct_index 判分；本地题不上报，避免把本地 ID 灌进服务端题库。
 */
data class QuizQuestion(
    val id: String,
    val subject: Subject,
    val stem: String,
    val options: List<String>,
    val correctIndex: Int,
    val explanation: String,
    val serveId: String? = null,
    val source: String = "local"
)

/** 锁屏状态机。S0 配对、S1 锁定待答、S3 观看中、S4 今日结束、S5 家长暂停。 */
enum class LockPhase {
    PAIRING,
    CHILD_SELECT,
    LOCKED,
    UNLOCKED,
    TODAY_END,
    PARENT_PAUSED
}

enum class FeedbackKind {
    NONE,
    CORRECT,
    WRONG,
    GRADING,
    GRADING_FAILED
}

/** UI 直接消费的只读快照，由 SessionController 单向推送。 */
data class SessionUi(
    val phase: LockPhase = LockPhase.PAIRING,
    val child: ChildProfile? = null,
    val question: QuizQuestion? = null,
    val notice: String? = null,
    val streak: Int = 0,
    val requiredCorrect: Int = 1,
    val feedback: FeedbackKind = FeedbackKind.NONE,
    val feedbackSecondsLeft: Int = 0,
    val feedbackDismissible: Boolean = false,
    val cooldownSeconds: Int = 0,
    val remainingSeconds: Int = 0,
    val sessionDurationSeconds: Int = 600,
    val rewardMinutes: Int = 10,
    val dailyUsedSeconds: Int = 0,
    val dailyLimitSeconds: Int = 3600,
    val parentPaused: Boolean = false
)
