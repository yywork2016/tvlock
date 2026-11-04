package com.kidslock.tv.core

/** 科目分类，与自定义题库的段名一一对应。 */
enum class Subject(val label: String) {
    MATH("数学"),
    PINYIN("拼音"),
    ENGLISH("英语"),
    POETRY("古诗"),
    CUSTOM("自定义")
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

/** 一道单选四选一的题目，options 已经过随机打乱。 */
data class QuizQuestion(
    val id: String,
    val subject: Subject,
    val stem: String,
    val options: List<String>,
    val correctIndex: Int,
    val explanation: String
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
    WRONG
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
