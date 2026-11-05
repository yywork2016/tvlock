package com.kidslock.tv.session

import android.os.SystemClock
import com.kidslock.tv.core.ChildProfile
import com.kidslock.tv.core.Children
import com.kidslock.tv.core.ConfigStore
import com.kidslock.tv.core.FeedbackKind
import com.kidslock.tv.core.LockPhase
import com.kidslock.tv.core.PinHasher
import com.kidslock.tv.core.QuizEngine
import com.kidslock.tv.core.QuizQuestion
import com.kidslock.tv.core.SessionUi
import com.kidslock.tv.net.ApiClient
import com.kidslock.tv.net.RemoteQuiz
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlin.math.max

/** 家长 PIN 校验结果。 */
sealed class PinResult {
    data object Ok : PinResult()
    data object NoPin : PinResult()
    data class Wrong(val attemptsLeft: Int) : PinResult()
    data class LockedOut(val secondsLeft: Int) : PinResult()
}

/**
 * 锁屏会话状态机。
 *
 * 计时一律使用 SystemClock.elapsedRealtime()，避免孩子改系统时间绕过；
 * 每日累计观看秒数按「孩子 + Asia/Shanghai 自然日」落本地。
 */
class SessionController(
    private val config: ConfigStore,
    private val quizEngine: QuizEngine,
    private val remoteQuiz: RemoteQuiz? = null
) {

    private val _ui = MutableStateFlow(SessionUi())
    val ui: StateFlow<SessionUi> = _ui.asStateFlow()

    private var phase: LockPhase = LockPhase.PAIRING
    private var child: ChildProfile? = null
    private var question: QuizQuestion? = null
    private var notice: String? = null

    private var streak = 0
    private var wrongCount = 0
    private var requiredCorrect = 1

    private var feedback = FeedbackKind.NONE
    private var feedbackAt = 0L
    private var cooldownUntil = 0L
    private var pendingUnlockAt = 0L
    private var pendingNextAt = 0L

    private var remainingSeconds = 0
    private var sessionDurationSeconds = 600
    private var unlockStartRealtime = 0L
    private var unlockRemainingAtStart = 0
    private var usageAccumMillis = 0L
    private var lastUsageTick = 0L
    private var lastPersistAt = 0L
    private var dailyLimitBypassed = false
    private var started = false
    private var screenOffAt = 0L
    private var questionShownAt = 0L
    private var todayEndDayKey: String = ""

    /**
     * fromBoot = true 时按「重启跟随」恢复：已锁定继续锁定，未锁定续上剩余时间；
     * fromBoot = false 时是冷启动，按 R-01 一律从锁定待答开始。
     */
    fun start(fromBoot: Boolean) {
        if (started) return
        started = true

        child = Children.find(config.lastChildId) ?: Children.find(config.defaultChildId)

        if (!config.setupDone) {
            phase = LockPhase.PAIRING
            publish()
            return
        }
        if (config.parentPaused) {
            phase = LockPhase.PARENT_PAUSED
            publish()
            return
        }
        if (child == null) {
            if (Children.all.size <= 1) {
                child = Children.all.firstOrNull()
            } else {
                phase = LockPhase.CHILD_SELECT
                publish()
                return
            }
        }

        if (!fromBoot) {
            beginRound()
            return
        }

        // 系统时间被往回调时，日界 / 关机时长 / PIN 锁定全部不可信，直接重新锁定。
        if (clockRolledBack()) {
            beginRound()
            return
        }
        val shutdownGap = if (config.lastSeenWallMillis > 0L) {
            System.currentTimeMillis() - config.lastSeenWallMillis
        } else {
            Long.MAX_VALUE
        }
        when {
            config.locked -> beginRound()
            config.remainingSeconds <= 0L -> beginRound()
            // 关机超过一个观看时段 = 先答题再看，绝不能白送一整段时长。
            shutdownGap > config.baseMinutes * 60L -> beginRound()
            else -> startUnlocked(config.remainingSeconds.toInt())
        }
    }

    fun completeLocalSetup() {
        config.setupDone = true
        if (config.parentPaused) {
            phase = LockPhase.PARENT_PAUSED
            publish()
            return
        }
        if (child == null) {
            if (Children.all.size <= 1) {
                child = Children.all.firstOrNull()
            } else {
                phase = LockPhase.CHILD_SELECT
                publish()
                return
            }
        }
        beginRound()
    }

    fun chooseChild(childId: String) {
        val profile = Children.find(childId) ?: return
        child = profile
        config.lastChildId = childId
        if (config.defaultChildId == null) config.defaultChildId = childId
        config.parentPaused = false
        beginRound()
    }

    fun answer(optionIndex: Int) {
        val current = question ?: return
        if (phase != LockPhase.LOCKED || feedback != FeedbackKind.NONE) return
        val now = SystemClock.elapsedRealtime()
        if (now < cooldownUntil) return

        val quiz = remoteQuiz
        if (current.correctIndex < 0) {
            // 新版服务端不在下发题目时暴露答案：交给 /attempts/check 同步判分。
            if (quiz == null) {
                feedback = FeedbackKind.GRADING_FAILED
                feedbackAt = now
                publish()
                return
            }
            feedback = FeedbackKind.GRADING
            feedbackAt = now
            publish()
            val record = quiz.newAttempt(
                question = current,
                answerIndex = optionIndex,
                durationMs = (now - questionShownAt).coerceAtLeast(0L),
                answeredAt = ApiClient.nowServerTs()
            )
            quiz.check(
                record,
                onResult = { result ->
                    if (question === current && phase == LockPhase.LOCKED && feedback == FeedbackKind.GRADING) {
                        if (result.explanation.isNotEmpty()) {
                            question = current.copy(explanation = result.explanation)
                        }
                        applyAnswerResult(result.isCorrect)
                    }
                },
                onError = {
                    // 判分失败一律不解锁；记录入队补传（幂等），允许换一题重试。
                    quiz.submit(record)
                    if (question === current && phase == LockPhase.LOCKED && feedback == FeedbackKind.GRADING) {
                        feedback = FeedbackKind.GRADING_FAILED
                        feedbackAt = SystemClock.elapsedRealtime()
                        publish()
                    }
                }
            )
            return
        }

        applyAnswerResult(optionIndex == current.correctIndex)
        // 旧版服务端 / 本地判分：在线题仍走批量上报，本地题服务端不认识。
        if (current.serveId != null) {
            quiz?.submit(
                quiz.newAttempt(
                    question = current,
                    answerIndex = optionIndex,
                    durationMs = (now - questionShownAt).coerceAtLeast(0L),
                    answeredAt = ApiClient.nowServerTs()
                )
            )
        }
    }

    private fun applyAnswerResult(isCorrect: Boolean) {
        val now = SystemClock.elapsedRealtime()
        if (isCorrect) {
            streak += 1
            feedback = FeedbackKind.CORRECT
            feedbackAt = now
            if (streak >= requiredCorrectFor(child)) {
                pendingUnlockAt = now + CORRECT_FEEDBACK_MS
            } else {
                pendingNextAt = now + CORRECT_FEEDBACK_MS
            }
        } else {
            wrongCount += 1
            streak = 0
            feedback = FeedbackKind.WRONG
            feedbackAt = now
        }
        publish()
    }

    fun dismissWrongFeedback() {
        if (phase != LockPhase.LOCKED) return
        val now = SystemClock.elapsedRealtime()
        when (feedback) {
            FeedbackKind.GRADING_FAILED -> moveToNextQuestion(now)
            FeedbackKind.WRONG -> {
                if (now - feedbackAt < WRONG_DISMISS_MS) return
                moveToNextQuestion(now)
            }
            else -> return
        }
        publish()
    }

    /** 由前台服务每 500ms 调用一次。 */
    fun tick() {
        val now = SystemClock.elapsedRealtime()
        if (clockRolledBack()) {
            beginRound()
            return
        }
        if (phase == LockPhase.TODAY_END) {
            val day = config.todayKey()
            if (todayEndDayKey.isEmpty()) {
                todayEndDayKey = day
            } else if (day != todayEndDayKey) {
                todayEndDayKey = ""
                beginRound()
                return
            }
        } else {
            todayEndDayKey = ""
        }
        when (phase) {
            LockPhase.UNLOCKED -> tickUnlocked(now)
            LockPhase.LOCKED -> tickLocked(now)
            else -> if (feedback != FeedbackKind.NONE) {
                feedback = FeedbackKind.NONE
                publish()
            }
        }
    }

    /**
     * 屏幕熄灭期间停止累计观看时长；亮起后把这段熄屏时间整体顺延掉，
     * 避免电视待机时「没人看也在扣时间」。
     */
    fun setScreenOn(on: Boolean) {
        val now = SystemClock.elapsedRealtime()
        if (!on) {
            if (screenOffAt == 0L) screenOffAt = now
            return
        }
        val offSince = screenOffAt
        if (offSince == 0L) return
        screenOffAt = 0L

        val paused = (now - offSince).coerceAtLeast(0L)
        if (phase == LockPhase.UNLOCKED) {
            unlockStartRealtime += paused
            lastUsageTick = now
            usageAccumMillis = 0L
            lastPersistAt = now
            remainingSeconds = max(0, unlockRemainingAtStart - ((now - unlockStartRealtime) / 1000).toInt())
        }
    }

    fun pauseProtection() {
        config.parentPaused = true
        config.locked = true
        phase = LockPhase.PARENT_PAUSED
        question = null
        feedback = FeedbackKind.NONE
        publish()
    }

    fun resumeProtection() {
        config.parentPaused = false
        beginRound()
    }

    /** 家长临时解锁（当日上限也一并放行），主要用于家长自己想看电视。 */
    fun parentUnlock(minutes: Int = 10) {
        config.parentPaused = false
        dailyLimitBypassed = true
        startUnlocked(max(60, minutes * 60), bypassDailyLimit = true)
    }

    fun resetSettings() {
        config.resetDefaults()
        publish()
    }

    /** 家长解绑 / 服务端吊销设备：回到配对页重新等待绑定，不自动解锁。 */
    fun onServerRevoked() {
        config.setupDone = false
        config.parentPaused = false
        config.locked = true
        phase = LockPhase.PAIRING
        question = null
        feedback = FeedbackKind.NONE
        publish()
    }

    fun verifyPin(pin: String): PinResult {
        val verifier = config.pinVerifier ?: return PinResult.NoPin
        val nowWall = System.currentTimeMillis()
        if (config.pinLockUntil > nowWall) {
            return PinResult.LockedOut(((config.pinLockUntil - nowWall) / 1000).toInt())
        }
        if (PinHasher.verify(pin, verifier)) {
            config.pinFailCount = 0
            config.pinLockUntil = 0L
            return PinResult.Ok
        }

        val failures = config.pinFailCount + 1
        if (failures >= MAX_PIN_ATTEMPTS) {
            config.pinFailCount = 0
            config.pinLockUntil = nowWall + PIN_LOCKOUT_MILLIS
            return PinResult.LockedOut((PIN_LOCKOUT_MILLIS / 1000).toInt())
        }
        config.pinFailCount = failures
        return PinResult.Wrong(MAX_PIN_ATTEMPTS - failures)
    }

    fun setPin(pin: String) {
        config.pinVerifier = PinHasher.create(pin)
        config.pinFailCount = 0
        config.pinLockUntil = 0L
    }

    fun hasPin(): Boolean = !config.pinVerifier.isNullOrEmpty()

    /** 从默认档案切到其他档案需要家长 PIN。 */
    fun needsPinToSwitch(childId: String): Boolean {
        val defaultId = config.defaultChildId ?: return false
        return defaultId != childId
    }

    private fun beginRound() {
        val childNow = child
        wrongCount = 0
        streak = 0
        feedback = FeedbackKind.NONE
        feedbackAt = 0L
        cooldownUntil = 0L
        pendingUnlockAt = 0L
        pendingNextAt = 0L
        usageAccumMillis = 0L
        lastUsageTick = 0L
        remainingSeconds = 0
        sessionDurationSeconds = computeDurationSeconds(childNow)
        dailyLimitBypassed = false
        config.locked = true
        config.remainingSeconds = 0L
        config.lastSeenWallMillis = System.currentTimeMillis()
        phase = LockPhase.LOCKED

        if (config.parentPaused) {
            phase = LockPhase.PARENT_PAUSED
            question = null
            publish()
            return
        }
        if (childNow == null) {
            phase = LockPhase.CHILD_SELECT
            question = null
            publish()
            return
        }
        if (dailyLimitReached(childNow)) {
            phase = LockPhase.TODAY_END
            question = null
            publish()
            return
        }

        loadQuestion(childNow)
        publish()
    }

    private fun startUnlocked(seconds: Int, bypassDailyLimit: Boolean = false) {
        val childNow = child
        if (!bypassDailyLimit && dailyLimitReached(childNow)) {
            phase = LockPhase.TODAY_END
            question = null
            publish()
            return
        }

        val now = SystemClock.elapsedRealtime()
        dailyLimitBypassed = bypassDailyLimit
        phase = LockPhase.UNLOCKED
        remainingSeconds = seconds
        sessionDurationSeconds = seconds
        unlockStartRealtime = now
        unlockRemainingAtStart = seconds
        lastUsageTick = now
        usageAccumMillis = 0L
        lastPersistAt = now
        feedback = FeedbackKind.NONE
        feedbackAt = 0L
        pendingUnlockAt = 0L
        pendingNextAt = 0L
        config.locked = false
        config.remainingSeconds = seconds.toLong()
        config.lastSeenWallMillis = System.currentTimeMillis()
        publish()
    }

    private fun tickLocked(now: Long) {
        if (feedback == FeedbackKind.GRADING && now - feedbackAt >= GRADING_TIMEOUT_MS) {
            feedback = FeedbackKind.GRADING_FAILED
            feedbackAt = now
        }
        if (feedback == FeedbackKind.WRONG && now - feedbackAt >= WRONG_FEEDBACK_MILLIS) {
            moveToNextQuestion(now)
        }
        if (pendingUnlockAt > 0L && now >= pendingUnlockAt) {
            pendingUnlockAt = 0L
            doUnlock()
        } else if (pendingNextAt > 0L && now >= pendingNextAt) {
            pendingNextAt = 0L
            feedback = FeedbackKind.NONE
            loadQuestion(child)
        }
        publish()
    }

    private fun tickUnlocked(now: Long) {
        val childNow = child ?: return
        val elapsedSeconds = ((now - unlockStartRealtime) / 1000).toInt()
        remainingSeconds = max(0, unlockRemainingAtStart - elapsedSeconds)

        accumulateUsage(now, childNow)

        if (!dailyLimitBypassed && dailyLimitReached(childNow)) {
            phase = LockPhase.TODAY_END
            remainingSeconds = 0
            config.locked = true
            config.remainingSeconds = 0L
            publish()
            return
        }

        if (remainingSeconds <= 0) {
            beginRound()
            return
        }

        if (now - lastPersistAt >= PERSIST_INTERVAL_MILLIS) {
            lastPersistAt = now
            config.remainingSeconds = remainingSeconds.toLong()
            config.lastSeenWallMillis = System.currentTimeMillis()
        }
        publish()
    }

    private fun doUnlock() {
        val childNow = child ?: return
        if (dailyLimitReached(childNow)) {
            phase = LockPhase.TODAY_END
            question = null
            feedback = FeedbackKind.NONE
            config.locked = true
            publish()
            return
        }
        startUnlocked(computeDurationSeconds(childNow))
    }

    private fun moveToNextQuestion(now: Long) {
        feedback = FeedbackKind.NONE
        feedbackAt = 0L
        if (wrongCount >= 3 && config.cooldownEnabled) {
            cooldownUntil = now + THINK_COOLDOWN_MILLIS
        }
        loadQuestion(child)
    }

    private fun accumulateUsage(now: Long, childNow: ChildProfile) {
        if (lastUsageTick == 0L) {
            lastUsageTick = now
            return
        }
        val delta = now - lastUsageTick
        if (delta <= 0L) return
        lastUsageTick = now
        usageAccumMillis += delta

        val wholeSeconds = (usageAccumMillis / 1000L).toInt()
        if (wholeSeconds > 0) {
            usageAccumMillis -= wholeSeconds * 1000L
            config.addUsageToday(childNow.id, wholeSeconds)
        }
    }

    private fun loadQuestion(childNow: ChildProfile?) {
        if (childNow == null) {
            question = null
            return
        }
        val easy = wrongCount >= EASY_MODE_WRONG_COUNT
        // 在线题优先，取不到（断网 / 题库耗尽 / 未预取完成）立刻回退本地题库。
        val loaded = remoteQuiz?.take() ?: quizEngine.nextQuestion(childNow, easy)
        question = loaded
        questionShownAt = SystemClock.elapsedRealtime()
        notice = if (easy) "连续答错 8 次了，叫家长来帮一下吧" else null
        config.markSeen(loaded.id)
    }

    private fun dailyLimitReached(childNow: ChildProfile?): Boolean {
        if (childNow == null) return false
        val limitMinutes = config.dailyLimitMinutes
        if (limitMinutes <= 0) return false
        return config.usageToday(childNow.id) >= limitMinutes * 60
    }

    private fun computeDurationSeconds(childNow: ChildProfile?): Int {
        val base = max(MIN_DURATION_SECONDS, config.baseMinutes * 60)
        if (childNow == null) return base
        if (requiredCorrectFor(childNow) > 1) return base
        if (!config.wrongReductionEnabled) return base
        if (wrongCount < 2) return base
        return max(MIN_DURATION_SECONDS, (config.baseMinutes - config.wrongPenaltyMinutes * (wrongCount - 1)) * 60)
    }

    private fun requiredCorrectFor(childNow: ChildProfile?): Int {
        val override = config.requiredCorrectOverride
        if (override > 0) return override.coerceIn(1, 3)
        if (childNow == null) return 1
        return if (childNow.grade >= 3) 2 else 1
    }

    /** 家长「发起验证 / 提前结束」：中断当前观看，立即回到答题锁屏。 */
    fun interruptWatching() {
        if (phase == LockPhase.UNLOCKED) {
            remainingSeconds = 0
            config.remainingSeconds = 0L
            config.locked = true
            beginRound()
        }
    }

    /** 墙钟被往回调超过 5 分钟时，所有基于日期的限制都要重新校验。 */
    private fun clockRolledBack(): Boolean {
        val last = config.lastSeenWallMillis
        return last > 0L && System.currentTimeMillis() + CLOCK_TOLERANCE_MS < last
    }

    private fun publish() {
        val now = SystemClock.elapsedRealtime()
        val childNow = child
        requiredCorrect = requiredCorrectFor(childNow)

        val feedbackElapsed = if (feedback == FeedbackKind.NONE) 0L else now - feedbackAt
        val durationNow = computeDurationSeconds(childNow)

        _ui.value = SessionUi(
            phase = phase,
            child = childNow,
            question = question,
            notice = notice,
            streak = streak,
            requiredCorrect = requiredCorrect,
            feedback = feedback,
            feedbackSecondsLeft = if (feedback == FeedbackKind.NONE) 0 else {
                max(0, ((WRONG_FEEDBACK_MILLIS - feedbackElapsed) / 1000L).toInt())
            },
            feedbackDismissible = feedback == FeedbackKind.WRONG &&
                feedbackElapsed >= WRONG_DISMISS_MS,
            cooldownSeconds = max(0, ((cooldownUntil - now) / 1000L).toInt()),
            remainingSeconds = remainingSeconds,
            sessionDurationSeconds = if (phase == LockPhase.UNLOCKED) sessionDurationSeconds else durationNow,
            rewardMinutes = max(2, durationNow / 60),
            dailyUsedSeconds = childNow?.let { config.usageToday(it.id) } ?: 0,
            dailyLimitSeconds = max(0, config.dailyLimitMinutes * 60),
            parentPaused = config.parentPaused
        )
    }

    private companion object {
        const val CORRECT_FEEDBACK_MS = 1500L
        const val GRADING_TIMEOUT_MS = 8_000L
        const val CLOCK_TOLERANCE_MS = 5 * 60 * 1000L
        const val WRONG_FEEDBACK_MILLIS = 5000L
        const val WRONG_DISMISS_MS = 3000L
        const val THINK_COOLDOWN_MILLIS = 5000L
        const val PERSIST_INTERVAL_MILLIS = 10_000L
        const val MIN_DURATION_SECONDS = 120
        const val EASY_MODE_WRONG_COUNT = 8
        const val MAX_PIN_ATTEMPTS = 5
        const val PIN_LOCKOUT_MILLIS = 10 * 60 * 1000L
    }
}
