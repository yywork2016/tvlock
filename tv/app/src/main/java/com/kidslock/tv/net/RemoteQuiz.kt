package com.kidslock.tv.net

import android.os.Handler
import android.os.Looper
import com.kidslock.tv.core.ConfigStore
import com.kidslock.tv.core.QuizQuestion
import com.kidslock.tv.core.Subject
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch
import org.json.JSONArray
import java.util.UUID

/**
 * 在线题库与答题上报的桥接层。
 *
 * 会话状态机跑在主线程、必须是同步的，所以这里用「预取 + 取用」而不是挂起函数：
 * 绑定成功、每次答题后提前拉一道题放进缓存；状态机取走后立刻再预取下一道。
 * 网络不可用 / 题库耗尽时返回 null，由本地 QuizEngine 无缝兜底，锁屏绝不空转。
 *
 * 答题记录先落 SharedPreferences 队列（client_attempt_id 幂等），联网后批量补传。
 */
class RemoteQuiz(
    private val api: ApiClient,
    private val config: ConfigStore
) {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private val lock = Any()
    private val mainHandler = Handler(Looper.getMainLooper())

    private var cached: QuizQuestion? = null
    private var prefetching = false
    private var flushing = false

    @Volatile
    var lastError: String? = null
        private set

    /**
     * 服务端判定今日时长已用完（40902）。
     * 置位后不允许再用本地题库兜底：本地题库只是网络不可用时的降级，
     * 不能成为绕过每日上限的通道。
     */
    @Volatile
    var dailyLimitReached: Boolean = false
        private set

    /**
     * 最近一次取题是否成功；null 表示还没有结论。
     * 状态机用它判断「现在是不是离线」，比等下一次心跳（30s）更快地
     * 触发离线折减，避免拔线后立刻解锁还能拿整段时长。
     */
    @Volatile
    var networkOk: Boolean? = null
        private set

    /** 当前孩子在服务端的主键；空串表示未绑定或还没拿到档案。 */
    fun currentChildId(): String = config.lastChildId ?: config.defaultChildId ?: ""

    /** 预取一道服务端题目；已有缓存或正在请求时直接跳过。 */
    fun prefetch() {
        if (!config.isBound || !api.isConfigured()) return
        val shouldStart = synchronized(lock) {
            if (prefetching || cached != null) false else {
                prefetching = true
                true
            }
        }
        if (!shouldStart) return
        scope.launch {
            try {
                val question = api.nextQuestion(currentChildId())?.toQuizQuestion()
                networkOk = true
                dailyLimitReached = false
                synchronized(lock) {
                    if (cached == null) cached = question
                    prefetching = false
                }
            } catch (e: ApiException) {
                // 服务端有响应就说明网络是通的；只有业务错误（如每日上限）才置位。
                networkOk = true
                if (e.apiCode == API_CODE_DAILY_LIMIT) dailyLimitReached = true
                lastError = e.message
                synchronized(lock) { prefetching = false }
            } catch (e: Exception) {
                networkOk = false
                lastError = e.message
                synchronized(lock) { prefetching = false }
            }
        }
    }

    /** 状态机同步取题；没有在线题就返回 null 走本地题库。 */
    fun take(): QuizQuestion? {
        val question = synchronized(lock) {
            val value = cached
            cached = null
            value
        }
        prefetch()
        return question
    }

    /** 只有服务端下发的题（serveId 非空）才上报，本地生成的题服务端并不认识。 */
    fun submit(record: AttemptRecord) {
        synchronized(lock) {
            val queue = loadQueue().toMutableList()
            queue += record
            while (queue.size > MAX_QUEUE) queue.removeAt(0)
            persist(queue)
        }
        flush()
    }

    /** 网络恢复 / 心跳时调用，把离线积压一次性补传。 */
    fun flush() {
        if (!config.isBound || !api.isConfigured()) return
        val batch: List<AttemptRecord> = synchronized(lock) {
            if (flushing) return
            val pending = loadQueue().take(BATCH_SIZE)
            if (pending.isEmpty()) return
            flushing = true
            pending
        }
        scope.launch {
            try {
                val handled = api.submitAttempts(batch)
                synchronized(lock) {
                    val rest = loadQueue().filterNot { it.clientAttemptId in handled }
                    persist(rest)
                }
            } catch (e: Exception) {
                lastError = e.message
            } finally {
                synchronized(lock) { flushing = false }
            }
        }
    }

    /** 在线题交给服务端判分；回调切回主线程，状态机始终保持单线程写入。 */
    fun check(record: AttemptRecord, onResult: (GradingResult) -> Unit, onError: () -> Unit) {
        scope.launch {
            try {
                val result = api.checkAttempt(record)
                mainHandler.post { onResult(result) }
            } catch (e: Exception) {
                lastError = e.message
                mainHandler.post { onError() }
            }
        }
    }

    /** 设备被解绑 / 吊销时清掉积压，避免跨家庭串数据。 */
    fun clearQueue() {
        synchronized(lock) { persist(emptyList()) }
    }

    fun newAttempt(
        question: QuizQuestion,
        answerIndex: Int,
        durationMs: Long,
        answeredAt: String,
        childId: String = currentChildId()
    ): AttemptRecord = AttemptRecord(
        clientAttemptId = "catt_" + UUID.randomUUID().toString().replace("-", ""),
        questionId = question.id,
        questionSource = question.source,
        serveId = question.serveId.orEmpty(),
        answerIndex = answerIndex,
        durationMs = durationMs,
        answeredAt = answeredAt,
        childId = childId,
        // 没有 serve_id 说明不是本次在线下发的题（断网或题库耗尽走了本地题库），
        // 服务端据此统计离线答题量，不能一律报 false。
        offline = question.serveId.isNullOrEmpty()
    )

    private fun RemoteQuestion.toQuizQuestion(): QuizQuestion = QuizQuestion(
        id = id,
        subject = Subject.fromServer(subject),
        stem = stem,
        options = options,
        correctIndex = correctIndex ?: -1,
        explanation = explanation.ifEmpty { "做完这题就能继续看啦" },
        serveId = serveId,
        source = source
    )

    private fun loadQueue(): List<AttemptRecord> {
        val array = runCatching { JSONArray(config.pendingAttempts) }
            .getOrElse { return emptyList() }
        val result = mutableListOf<AttemptRecord>()
        for (i in 0 until array.length()) {
            val item = array.optJSONObject(i) ?: continue
            val record = AttemptRecord.fromJson(item)
            if (record.clientAttemptId.isNotEmpty() && record.questionId.isNotEmpty()) result += record
        }
        return result
    }

    private fun persist(records: List<AttemptRecord>) {
        val array = JSONArray()
        records.forEach { array.put(it.toJson()) }
        config.pendingAttempts = array.toString()
    }

    private companion object {
        const val MAX_QUEUE = 200
        const val BATCH_SIZE = 200
        /** 服务端「今日时长已用完」业务码，与 response.go 的 codeDailyLimit 对应。 */
        const val API_CODE_DAILY_LIMIT = 40902
    }
}
