package com.kidslock.tv.session

import android.util.Log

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
import kotlin.math.min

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

    /** 家长抽查进行中：插一题、暂停计时，答对后恢复抽查前的剩余时长。 */
    private var verifyPending = false
    private var verifyRemaining = 0

    /**
     * 当前是否处于离线状态，由 DeviceLink 的心跳结果维护。
     * 离线时按 offline_rules 折减时长并限制每日轮次（R-06）。
     */
    @Volatile
    var offlineMode: Boolean = false

    /**
     * 恢复现场。
     *
     * 判定依据是落盘的现场（是否锁定 / 剩余时长 / 间断多久），不是 fromBoot：
     * 小米清理器会在解锁后几十毫秒内 force-stop 进程，而拉活入口有守护包广播、
     * 看门狗闹钟、Activity 三个，谁先到谁决定这个参数，不能拿它当真相。
     * - 未锁定且还有剩余时长、间断未超限 → 续看（fromBoot 决定间断上限）；
     * - 其余情况（锁定 / 时长用完 / 真关机太久 / 系统时间被回调）→ 重新答题（R-01）。
     */
    fun start(fromBoot: Boolean) {
        if (started) return
        started = true

        child = Children.find(config.lastChildId) ?: Children.find(config.defaultChildId)
        // 记住当前孩子：取题与上报都靠它带 child_id，不能只存在内存里。
        child?.let {
            config.lastChildId = it.id
            if (config.defaultChildId == null) config.defaultChildId = it.id
        }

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
        // 不在家长设定的答题时段内：整机静默，不锁屏也不出题。
        // 放在 parentPaused 之后、孩子档案解析之前——静默期连「谁在看电视」都不用问。
        if (!inScheduleWindow()) {
            enterQuiet()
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

        // 系统时间被往回调时，日界 / 关机时长 / PIN 锁定全部不可信，直接重新锁定。
        if (clockRolledBack()) {
            beginRound()
            return
        }
        val gap = if (config.lastSeenWallMillis > 0L) {
            System.currentTimeMillis() - config.lastSeenWallMillis
        } else {
            Long.MAX_VALUE
        }
        // 可续看条件：未锁定、还有剩余时长、中间间断没超过上限。
        // fromBoot = true（系统重启 / 守护包拉活）允许到一个完整观看时段；
        // fromBoot = false（进程刚建就被拉起）只允许几分钟，超过就算真关机。
        // 注意单位：gap 是毫秒，观看时段要 *60_000，写成 *60 会让阈值只有 600ms，
        // 等价于「只要被 kill 过就必须重新答题」。
        val gapLimit = if (fromBoot) config.baseMinutes * 60_000L else RESUME_GAP_MILLIS
        val resumable = !config.locked && config.remainingSeconds > 0L && gap <= gapLimit
        Log.i(
            TAG,
            "start(fromBoot=$fromBoot) locked=${config.locked} remaining=${config.remainingSeconds} " +
                "gap=${gap}ms limit=${gapLimit}ms child=${child?.name} resumable=$resumable"
        )
        // 注意：不能只看 fromBoot 决定是否续看。小米清理器在解锁后几十毫秒内
        // 就 force-stop 进程，拉活入口（守护包 / 看门狗 / Activity）谁先到谁就
        // 调用 start()，参数并不可靠；现场还在就一律续上，否则孩子刚答对就被
        // 弹回答题页。
        if (!resumable) {
            beginRound()
            return
        }
        startUnlocked(config.remainingSeconds.toInt())
    }
    fun completeLocalSetup() {
        val firstSetup = !config.setupDone
        config.setupDone = true
        if (config.parentPaused) {
            phase = LockPhase.PARENT_PAUSED
            publish()
            return
        }
        if (child == null) {
            if (Children.all.size <= 1) {
                child = Children.all.firstOrNull()
                child?.let { config.lastChildId = it.id }
            } else {
                phase = LockPhase.CHILD_SELECT
                publish()
                return
            }
        }
        // 这个方法不只在「首次配置完成」时调用：进程每次重启，DeviceLink 握手成功后
        // 只要当前不是活跃会话（典型情况是服务还没跑起来、phase 还停在初始 PAIRING）
        // 就会再调一次（DeviceLink.onBound）。原来这里无条件 beginRound()，于是每次
        // 开关机把应用拉起来，已落盘的观看时段都会被清零、退回答题页——孩子刚答对
        // 一关机就被要求重新答题。已有会话时一律走 start() 的续看判定，绝不无条件清零。
        // 时段外同样不能 beginRound：那会把「静默」直接变成「弹答题页」。
        if (!inScheduleWindow()) {
            enterQuiet()
            return
        }
        if (!firstSetup) {
            if (!started) {
                start(fromBoot = true)
                return
            }
            if (phase == LockPhase.UNLOCKED && remainingSeconds > 0) {
                publish()
                return
            }
            if (phase == LockPhase.LOCKED && question != null) {
                publish()
                return
            }
        }
        beginRound()
    }

    /** 当前孩子的服务端 ID；未选择时为空，上报与取题都靠它。 */
    fun currentChildId(): String = child?.id.orEmpty()

    fun chooseChild(childId: String) {
        val profile = Children.find(childId) ?: return
        child = profile
        config.lastChildId = childId
        if (config.defaultChildId == null) config.defaultChildId = childId
        // 不在这里清 parentPaused：家长锁定后换个孩子看，锁定状态必须延续，
        // beginRound 会按 parentPaused 重新进入「家长已暂停」。
        beginRound()
    }

    /**
     * 家长端下发真实孩子档案后校正当前孩子。
     * 绑定前用的是本地示例档案（child_ming / child_lan），这些 ID 在服务端并不存在，
     * 继续用会让孩子端取题 404、上报串档，所以必须在拿到真实档案后重新对齐。
     */
    fun onChildrenUpdated() {
        if (!Children.isRemote) return
        val current = child
        if (current != null && Children.find(current.id) != null) {
            // 仍在名单内：保留当前选择，只刷新显示名/年级。
            child = Children.find(current.id)
            config.lastChildId = current.id
            publish()
            return
        }
        val previousId = current?.id
        val next = Children.find(config.lastChildId)
            ?: Children.find(config.defaultChildId)
            ?: Children.all.singleOrNull()
        child = next
        if (next != null) {
            config.lastChildId = next.id
            if (config.defaultChildId == null) config.defaultChildId = next.id
            // 进程刚被拉起时 Children 还是空的，档案同步到达才会走到这里。
            // 此时正在观看的会话必须原样保留，否则「开关机 → 拉起来 → 又回答题页」；
            // 只有真正换人（档案 ID 变了）才重开一轮。
            val watching = phase == LockPhase.UNLOCKED && remainingSeconds > 0
            if (watching && (previousId == null || previousId == next.id)) {
                publish()
                return
            }
            when (phase) {
                // 档案换了就等于换人看，正在进行的答题/倒计时不能延续。
                LockPhase.LOCKED, LockPhase.UNLOCKED -> beginRound()
                // 进程被系统 kill 后重启：进入 CHILD_SELECT 只是因为档案还没同步到，
                // 现在同步到了就直接续上，不该让孩子再手动点一次「谁在看电视」。
                LockPhase.CHILD_SELECT -> beginRound()
                else -> publish()
            }
            return
        }
        if (phase != LockPhase.PAIRING && phase != LockPhase.PARENT_PAUSED) {
            phase = LockPhase.CHILD_SELECT
            question = null
            publish()
        }
    }

    /**
     * 家长远程抽查（R-04）：插一道题、暂停倒计时，答对后恢复抽查前的剩余时长。
     *
     * 与「结束临时解锁」的区别在于不清零：孩子被抽查不会丢掉已经挣到的观看时间，
     * 否则家长一抽查就等于变相惩罚，家长也不敢用这个功能。
     */
    fun beginParentVerify() {
        val childNow = child
        if (childNow == null) {
            verifyPending = false
            return
        }
        if (phase == LockPhase.UNLOCKED) {
            verifyPending = true
            verifyRemaining = remainingSeconds.coerceAtLeast(MIN_DURATION_SECONDS)
            // 切回答题态：LOCKED 不计时，相当于把倒计时原地冻结。
            config.remainingSeconds = remainingSeconds.toLong()
            config.locked = true
            question = null
            feedback = FeedbackKind.NONE
            pendingUnlockAt = 0L
            pendingNextAt = 0L
            streak = 0
            wrongCount = 0
            sessionDurationSeconds = verifyRemaining
            phase = LockPhase.LOCKED
            loadQuestion(childNow)
            publish()
            return
        }
        // 本来就在答题（或已结束/暂停）：这道当前的题即视为抽查题，
        // 答对后照常解锁，不需要额外插入。
        verifyPending = false
        verifyRemaining = 0
        publish()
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
                        // 服务端判分同时回传正确答案，答错页才能显示「正确答案：X」；
                        // 只在本地回填，绝不下发给客户端以外的地方。
                        question = current.copy(
                            correctIndex = if (result.correctIndex >= 0) result.correctIndex else current.correctIndex,
                            explanation = result.explanation.ifEmpty { current.explanation }
                        )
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
        // 记住这道题的作答结果：本地兜底出题时只重复答错的题，答对的不再出现。
        question?.let { config.markAnswer(it.id, isCorrect) }
        if (isCorrect) {
            streak += 1
            feedback = FeedbackKind.CORRECT
            feedbackAt = now
            // 抽查只要求答对一道，恢复原剩余时长；正常解锁仍按 required_correct。
            val required = if (verifyPending) 1 else requiredCorrectFor(child)
            if (streak >= required) {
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
        // 时段判断用校准后的墙钟，孩子改电视时间切不出去也进不来。
        val inWindow = inScheduleWindow()
        if (!inWindow) {
            if (phase != LockPhase.QUIET) enterQuiet()
            return
        }
        if (phase == LockPhase.QUIET) {
            // 到点进入时段：立刻出题（静默期不保留剩余时长，每天从答题开始）。
            beginRound()
            return
        }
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
        verifyPending = false
        verifyRemaining = 0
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
        // 家长主动解锁优先级高于抽查：放弃未完成的 verify 流程。
        verifyPending = false
        verifyRemaining = 0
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
        // 用校准时间：把系统时间往后调不能解除 PIN 锁定。
        val nowWall = config.calibratedNow()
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

    /** 当前是否在家长设定的答题时段内；时段功能关闭时永远为 true（保持全天锁屏）。 */
    fun inScheduleWindow(nowWallMillis: Long = config.calibratedNow()): Boolean =
        config.lockSchedule().contains(nowWallMillis)

    /**
     * 进入静默期：不在答题时段，整机不设防。
     *
     * 落盘「已锁定 + 剩余 0」，保证下一个时段开始时是从答题开始，而不是接着昨天剩下的时长；
     * 同时清掉进行中的答题/冷却状态，避免下次进入时段还带着上一轮的题。
     */
    private fun enterQuiet() {
        if (phase == LockPhase.QUIET) return
        phase = LockPhase.QUIET
        question = null
        feedback = FeedbackKind.NONE
        feedbackAt = 0L
        streak = 0
        wrongCount = 0
        verifyPending = false
        verifyRemaining = 0
        pendingUnlockAt = 0L
        pendingNextAt = 0L
        cooldownUntil = 0L
        remainingSeconds = 0
        usageAccumMillis = 0L
        lastUsageTick = 0L
        config.commitLockState(
            lockedNow = true,
            remaining = 0L,
            seenWallMillis = System.currentTimeMillis()
        )
        publish()
    }

    private fun beginRound() {
        val childNow = child
        verifyPending = false
        verifyRemaining = 0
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
        // 同步落盘：进入锁定态后系统随时可能停掉进程，不能等异步写盘。
        config.commitLockState(
            lockedNow = true,
            remaining = 0L,
            seenWallMillis = System.currentTimeMillis()
        )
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
        if (offlineRoundsExhausted(childNow)) {
            // 断网时每日轮次上限已用完：只能等联网或次日，不能靠离线无限续期。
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
        // 离线解锁按轮计数，用于 offline_max_rounds_per_day 的日上限。
        if (isOfflineNow() && !bypassDailyLimit) {
            childNow?.let { config.addOfflineRound(it.id) }
        }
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
        // 解锁瞬间正是小米清理器最常下手的时候（实证 80~130ms 内 force-stop）：
        // 必须同步落盘，否则守护包拉活后读到的还是「剩余 0、已锁定」，
        // 孩子明明还有时间却被弹回答题页。
        config.commitLockState(
            lockedNow = false,
            remaining = seconds.toLong(),
            seenWallMillis = System.currentTimeMillis()
        )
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
        // 抽查答对：恢复抽查前的剩余时长，不按本次折减重算。
        if (verifyPending) {
            val restore = verifyRemaining
            verifyPending = false
            verifyRemaining = 0
            if (restore > 0) {
                startUnlocked(restore)
            } else {
                beginRound()
            }
            return
        }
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
        // avoidId 把当前这道传下去：本地题库轮转时也不会紧接着重复同一题。
        val loaded = remoteQuiz?.take() ?: quizEngine.nextQuestion(childNow, easy, question?.id)
        question = loaded
        questionShownAt = SystemClock.elapsedRealtime()
        notice = if (easy) "连续答错 8 次了，叫家长来帮一下吧" else null
        config.markSeen(loaded.id)
    }

    private fun dailyLimitReached(childNow: ChildProfile?): Boolean {
        if (childNow == null) return false
        // 服务端判定优先：本地账本可能因断网漏报而偏低，不能因此继续放行。
        if (remoteQuiz?.dailyLimitReached == true) return true
        val limitMinutes = config.dailyLimitMinutes
        if (limitMinutes <= 0) return false
        return config.usageToday(childNow.id) >= limitMinutes * 60
    }

    /** 当前是否按离线规则运行：未绑定、心跳失败、最近一次取题失败都算离线。 */
    private fun isOfflineNow(): Boolean {
        if (!config.isBound) return true
        if (offlineMode) return true
        return remoteQuiz?.networkOk == false
    }

    private fun computeDurationSeconds(childNow: ChildProfile?): Int {
        val base = max(MIN_DURATION_SECONDS, config.baseMinutes * 60)
        // R-06：断网时按家长设置的 offline_rules.duration_scale 折减，
        // 否则拔掉网线就能拿到完整时长，离线规则形同虚设。
        val capped = if (isOfflineNow()) {
            val scale = config.offlineDurationScale.coerceIn(0.1f, 1f)
            max(MIN_DURATION_SECONDS, (base * scale).toInt())
        } else {
            base
        }
        if (childNow == null) return capped
        if (requiredCorrectFor(childNow) > 1) return capped
        if (!config.wrongReductionEnabled) return capped
        if (wrongCount < 2) return capped
        val reduced = max(
            MIN_DURATION_SECONDS,
            (config.baseMinutes - config.wrongPenaltyMinutes * (wrongCount - 1)) * 60
        )
        // 折减只能让时长更短，不能因为折减反而把离线额度抬回在线水平。
        return min(capped, reduced)
    }

    /** 离线轮次是否已用完（R-06：断网时每天最多 N 轮）。 */
    private fun offlineRoundsExhausted(childNow: ChildProfile?): Boolean {
        if (!isOfflineNow() || childNow == null) return false
        val maxRounds = config.offlineMaxRoundsPerDay
        if (maxRounds <= 0) return false
        return config.offlineRoundsToday(childNow.id) >= maxRounds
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
        const val TAG = "KidsLockSession"
        const val CORRECT_FEEDBACK_MS = 1500L
        const val GRADING_TIMEOUT_MS = 8_000L
        const val CLOCK_TOLERANCE_MS = 5 * 60 * 1000L
        const val WRONG_FEEDBACK_MILLIS = 5000L
        const val WRONG_DISMISS_MS = 3000L
        const val THINK_COOLDOWN_MILLIS = 5000L
        const val PERSIST_INTERVAL_MILLIS = 10_000L
        /** 冷启动时允许「续看」的最大间断：超过就当作孩子已经离开，重新答题。 */
        const val RESUME_GAP_MILLIS = 3 * 60 * 1000L
        const val MIN_DURATION_SECONDS = 120
        const val EASY_MODE_WRONG_COUNT = 8
        const val MAX_PIN_ATTEMPTS = 5
        const val PIN_LOCKOUT_MILLIS = 10 * 60 * 1000L
    }
}
