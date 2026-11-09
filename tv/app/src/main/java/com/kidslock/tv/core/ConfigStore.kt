package com.kidslock.tv.core

import android.content.Context
import android.content.SharedPreferences
import android.os.SystemClock
import com.kidslock.tv.BuildConfig
import org.json.JSONObject
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale
import java.util.TimeZone
import java.util.UUID
import kotlin.random.Random

/**
 * 本地配置与状态存储。
 *
 * 说明：M0 为离线模式，所有状态只落本机；后续接入家长端时，
 * 这里的数据结构对应服务端 family/children/settings/daily_usage 的本地镜像。
 */
class ConfigStore(context: Context) {

    private val prefs: SharedPreferences =
        context.applicationContext.getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)

    private val dayFormat = SimpleDateFormat("yyyy-MM-dd", Locale.CHINA).apply {
        timeZone = TimeZone.getTimeZone("Asia/Shanghai")
    }

    /** 安装时生成的匿名设备标识，不使用 Android ID 作为主标识。 */
    val clientId: String
        get() {
            val saved = prefs.getString(KEY_CLIENT_ID, null)
            if (!saved.isNullOrEmpty()) return saved
            val id = UUID.randomUUID().toString()
            prefs.edit().putString(KEY_CLIENT_ID, id).apply()
            return id
        }

    var setupDone: Boolean
        get() = prefs.getBoolean(KEY_SETUP_DONE, false)
        set(value) {
            prefs.edit().putBoolean(KEY_SETUP_DONE, value).apply()
        }

    var parentPaused: Boolean
        get() = prefs.getBoolean(KEY_PARENT_PAUSED, false)
        set(value) {
            prefs.edit().putBoolean(KEY_PARENT_PAUSED, value).apply()
        }

    var defaultChildId: String?
        get() = prefs.getString(KEY_DEFAULT_CHILD, null)
        set(value) {
            prefs.edit().putString(KEY_DEFAULT_CHILD, value).apply()
        }

    var lastChildId: String?
        get() = prefs.getString(KEY_LAST_CHILD, null)
        set(value) {
            prefs.edit().putString(KEY_LAST_CHILD, value).apply()
        }

    /**
     * 最近一次从服务端同步到的孩子档案（JSON 数组）。
     * 只读镜像，不参与业务判断；用于进程被系统 kill 后重启时立刻恢复档案，
     * 避免重新弹「谁在看电视？」。
     */
    var childrenCache: String?
        get() = prefs.getString(KEY_CHILDREN_CACHE, null)
        set(value) {
            prefs.edit().putString(KEY_CHILDREN_CACHE, value).apply()
        }

    /** 家长 PIN 的加盐哈希；空值表示尚未设置。 */
    var pinVerifier: String?
        get() = prefs.getString(KEY_PIN_VERIFIER, null)
        set(value) {
            prefs.edit().putString(KEY_PIN_VERIFIER, value).apply()
        }

    var pinFailCount: Int
        get() = prefs.getInt(KEY_PIN_FAILS, 0)
        set(value) {
            prefs.edit().putInt(KEY_PIN_FAILS, value).apply()
        }

    /** 连续错误后的锁定截止时间（墙钟 epoch 毫秒）。 */
    var pinLockUntil: Long
        get() = prefs.getLong(KEY_PIN_LOCK_UNTIL, 0L)
        set(value) {
            prefs.edit().putLong(KEY_PIN_LOCK_UNTIL, value).apply()
        }

    /** 基础授权时长（分钟），可选 5/10/15/20/30。 */
    var baseMinutes: Int
        get() = prefs.getInt(KEY_BASE_MINUTES, DEFAULT_BASE_MINUTES)
        set(value) {
            prefs.edit().putInt(KEY_BASE_MINUTES, value).apply()
        }

    /** 每日累计上限（分钟），0 表示不限制。 */
    var dailyLimitMinutes: Int
        get() = prefs.getInt(KEY_DAILY_LIMIT, DEFAULT_DAILY_LIMIT)
        set(value) {
            prefs.edit().putInt(KEY_DAILY_LIMIT, value).apply()
        }

    /** 0 始终显示、1 仅最后 1 分钟、2 不显示。 */
    var remainingMode: Int
        get() = prefs.getInt(KEY_REMAINING_MODE, 0)
        set(value) {
            prefs.edit().putInt(KEY_REMAINING_MODE, value).apply()
        }

    var wrongReductionEnabled: Boolean
        get() = prefs.getBoolean(KEY_WRONG_REDUCTION, true)
        set(value) {
            prefs.edit().putBoolean(KEY_WRONG_REDUCTION, value).apply()
        }

    var explanationEnabled: Boolean
        get() = prefs.getBoolean(KEY_EXPLANATION, true)
        set(value) {
            prefs.edit().putBoolean(KEY_EXPLANATION, value).apply()
        }

    var cooldownEnabled: Boolean
        get() = prefs.getBoolean(KEY_COOLDOWN, true)
        set(value) {
            prefs.edit().putBoolean(KEY_COOLDOWN, value).apply()
        }

    /** 0 表示按年级自动（三年级及以上 2 题，否则 1 题）。 */
    var requiredCorrectOverride: Int
        get() = prefs.getInt(KEY_REQUIRED_CORRECT, 0)
        set(value) {
            prefs.edit().putInt(KEY_REQUIRED_CORRECT, value).apply()
        }

    /** 家长配置的「每答错一题折减分钟数」，替代旧版硬编码的 2 分钟。 */
    var wrongPenaltyMinutes: Int
        get() = prefs.getInt(KEY_WRONG_PENALTY_MINUTES, 2)
        set(value) {
            prefs.edit().putInt(KEY_WRONG_PENALTY_MINUTES, value.coerceIn(0, 10)).apply()
        }

    /** 离线规则（方案 §10）：时长系数与每日离线轮数上限，TV 后续离线闭环使用。 */
    var offlineDurationScale: Float
        get() = prefs.getFloat(KEY_OFFLINE_DURATION_SCALE, 0.5f)
        set(value) {
            prefs.edit().putFloat(KEY_OFFLINE_DURATION_SCALE, value.coerceIn(0.1f, 1f)).apply()
        }

    var offlineMaxRoundsPerDay: Int
        get() = prefs.getInt(KEY_OFFLINE_MAX_ROUNDS, 3)
        set(value) {
            prefs.edit().putInt(KEY_OFFLINE_MAX_ROUNDS, value.coerceIn(1, 20)).apply()
        }

    /** 重启后仍然锁定的标记。 */
    var locked: Boolean
        get() = prefs.getBoolean(KEY_LOCKED, true)
        set(value) {
            prefs.edit().putBoolean(KEY_LOCKED, value).apply()
        }

    var remainingSeconds: Long
        get() = prefs.getLong(KEY_REMAINING_SECONDS, 0L)
        set(value) {
            prefs.edit().putLong(KEY_REMAINING_SECONDS, value).apply()
        }

    /** 最近一次心跳的墙钟时间，用于重启时估算关机时长。 */
    var lastSeenWallMillis: Long
        get() = prefs.getLong(KEY_LAST_SEEN, 0L)
        set(value) {
            prefs.edit().putLong(KEY_LAST_SEEN, value).apply()
        }

    // ---------------- 答题解锁时段 ----------------

    /** 是否只在设定时段内要求答题解锁；关闭时保持原来的全天生效。 */
    var scheduleEnabled: Boolean
        get() = prefs.getBoolean(KEY_SCHEDULE_ENABLED, false)
        set(value) {
            prefs.edit().putBoolean(KEY_SCHEDULE_ENABLED, value).apply()
        }

    /** 时段开始，格式 "HH:MM"。默认 17:00。 */
    var scheduleStart: String
        get() = prefs.getString(KEY_SCHEDULE_START, null)
            ?.takeIf { LockSchedule.parseClock(it) != null }
            ?: LockSchedule.DEFAULT_START
        set(value) {
            val safe = if (LockSchedule.parseClock(value) != null) value else LockSchedule.DEFAULT_START
            prefs.edit().putString(KEY_SCHEDULE_START, safe).apply()
        }

    /** 时段结束，格式 "HH:MM"。默认 20:00。 */
    var scheduleEnd: String
        get() = prefs.getString(KEY_SCHEDULE_END, null)
            ?.takeIf { LockSchedule.parseClock(it) != null }
            ?: LockSchedule.DEFAULT_END
        set(value) {
            val safe = if (LockSchedule.parseClock(value) != null) value else LockSchedule.DEFAULT_END
            prefs.edit().putString(KEY_SCHEDULE_END, safe).apply()
        }

    fun lockSchedule(): LockSchedule = LockSchedule(
        enabled = scheduleEnabled,
        start = scheduleStart,
        end = scheduleEnd
    )

    /**
     * 同步落盘「锁定 / 剩余时长」这三项关键状态。
     *
     * apply() 是异步写盘：小米电视清理器会在解锁后 100ms 左右 force-stop 整个进程，
     * 这一瞬间还没写进磁盘的话，守护包拉活后读到的仍是上一轮的值（剩余 0、已锁定），
     * 孩子会莫名其妙被弹回答题页而不是继续看。commit() 阻塞几毫秒换确定性。
     */
    fun commitLockState(lockedNow: Boolean, remaining: Long, seenWallMillis: Long) {
        prefs.edit()
            .putBoolean(KEY_LOCKED, lockedNow)
            .putLong(KEY_REMAINING_SECONDS, remaining)
            .putLong(KEY_LAST_SEEN, seenWallMillis)
            .commit()
    }

    // ---------------- 服务端时钟校准 ----------------

    @Volatile
    private var serverEpochMillis = 0L

    @Volatile
    private var serverEpochAt = 0L

    /** 用心跳返回的 server_time 校准本机时间，之后靠单调时钟推进。 */
    fun syncServerClock(serverTime: String) {
        val millis = parseServerTs(serverTime) ?: return
        serverEpochMillis = millis
        serverEpochAt = SystemClock.elapsedRealtime()
    }

    /**
     * 校准后的「现在」。有服务端基准时不受系统日期影响：
     * 孩子把电视日期往后调一天也拿不到新的每日额度，PIN 锁定也不会被前跳解除。
     */
    fun calibratedNow(): Long {
        if (serverEpochMillis <= 0L) return System.currentTimeMillis()
        return serverEpochMillis + (SystemClock.elapsedRealtime() - serverEpochAt)
    }

    private fun parseServerTs(value: String): Long? {
        if (value.isEmpty()) return null
        return runCatching {
            SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss'Z'", Locale.US).apply {
                timeZone = TimeZone.getTimeZone("UTC")
            }.parse(value)?.time
        }.getOrNull()
    }

    fun todayKey(): String = dayFormat.format(Date(calibratedNow()))

    fun usageToday(childId: String): Int =
        prefs.getInt("$KEY_USAGE_PREFIX${todayKey()}:$childId", 0)

    fun addUsageToday(childId: String, seconds: Int) {
        if (seconds <= 0) return
        val key = "$KEY_USAGE_PREFIX${todayKey()}:$childId"
        prefs.edit().putInt(key, prefs.getInt(key, 0) + seconds).apply()
    }

    /** 今日已用掉的离线解锁轮次（R-06：断网时按轮次限制，避免离线无限续期）。 */
    fun offlineRoundsToday(childId: String): Int =
        prefs.getInt("$KEY_OFFLINE_ROUND_PREFIX${todayKey()}:$childId", 0)

    fun addOfflineRound(childId: String) {
        val key = "$KEY_OFFLINE_ROUND_PREFIX${todayKey()}:$childId"
        prefs.edit().putInt(key, prefs.getInt(key, 0) + 1).apply()
    }

    /** 读取最近 24 小时出现过的题目，用于同题冷却。 */
    fun seenQuestions(): Map<String, Long> {
        val raw = prefs.getString(KEY_SEEN, null) ?: return emptyMap()
        val map = mutableMapOf<String, Long>()
        runCatching {
            val json = JSONObject(raw)
            val keys = json.keys()
            while (keys.hasNext()) {
                val key = keys.next()
                map[key] = json.optLong(key)
            }
        }
        return map
    }

    fun markSeen(questionId: String) {
        // 用校准时间：前跳系统日期不能让同题冷却失效。
        val now = calibratedNow()
        val recent = seenQuestions()
            .filterValues { now - it < SEEN_WINDOW_MILLIS }
            .toMutableMap()
        recent[questionId] = now
        val json = JSONObject()
        recent.forEach { (key, value) -> json.put(key, value) }
        prefs.edit().putString(KEY_SEEN, json.toString()).apply()
    }

    /**
     * 本地题库的作答结果：key 为题目 ID，true 表示最近一次答对。
     *
     * 只有「答错」的题值得再出一次；答对过的题在本地兜底时不再重复，
     * 与服务端出题口径保持一致（新题 → 错题 → 答对过的题）。
     */
    fun questionOutcomes(): Map<String, Boolean> {
        val raw = prefs.getString(KEY_ANSWER_OUTCOME, null) ?: return emptyMap()
        val map = mutableMapOf<String, Boolean>()
        runCatching {
            val json = JSONObject(raw)
            val keys = json.keys()
            while (keys.hasNext()) {
                val key = keys.next()
                map[key] = json.optBoolean(key, false)
            }
        }
        return map
    }

    fun markAnswer(questionId: String, correct: Boolean) {
        val now = calibratedNow()
        // 与 seen 同窗口过期，避免这份映射无限增长。
        val alive = seenQuestions()
            .filterValues { now - it < SEEN_WINDOW_MILLIS }
            .keys
        val outcomes = questionOutcomes().filterKeys { it in alive }.toMutableMap()
        outcomes[questionId] = correct
        val json = JSONObject()
        outcomes.forEach { (key, value) -> json.put(key, value) }
        prefs.edit().putString(KEY_ANSWER_OUTCOME, json.toString()).apply()
    }

    // ---------------- 服务端接入 ----------------

    /** Go 服务端根地址，例如 http://192.168.1.10:8080；空串表示未配置、纯离线运行。 */
    var serverBaseUrl: String
        get() = prefs.getString(KEY_SERVER_URL, BuildConfig.SERVER_BASE_URL).orEmpty().trim().trimEnd('/')
        set(value) {
            prefs.edit().putString(KEY_SERVER_URL, value.trim().trimEnd('/')).apply()
        }

    /** 绑定成功后由 pairing-status 一次性下发；只存本机，服务端只存 sha256。 */
    var deviceToken: String?
        get() = prefs.getString(KEY_DEVICE_TOKEN, null)?.takeIf { it.isNotEmpty() }
        set(value) {
            prefs.edit().putString(KEY_DEVICE_TOKEN, value.orEmpty()).apply()
        }

    var deviceId: String?
        get() = prefs.getString(KEY_DEVICE_ID, null)
        set(value) {
            prefs.edit().putString(KEY_DEVICE_ID, value.orEmpty()).apply()
        }

    val isBound: Boolean get() = !deviceToken.isNullOrEmpty()

    /** 当前有效的配对令牌（TV 用它轮询 pairing-status）。 */
    var pairingToken: String?
        get() = prefs.getString(KEY_PAIRING_TOKEN, null)?.takeIf { it.isNotEmpty() }
        set(value) {
            prefs.edit().putString(KEY_PAIRING_TOKEN, value.orEmpty()).apply()
        }

    /** 服务端下发的 6 位配对码，未联网时用本地码兜底。 */
    var serverPairingCode: String
        get() = prefs.getString(KEY_SERVER_PAIRING_CODE, "").orEmpty()
        set(value) {
            prefs.edit().putString(KEY_SERVER_PAIRING_CODE, value).apply()
        }

    /** 二维码内容（服务端 qr_payload，JSON 字符串）。 */
    var pairingQrPayload: String
        get() = prefs.getString(KEY_PAIRING_QR, "").orEmpty()
        set(value) {
            prefs.edit().putString(KEY_PAIRING_QR, value).apply()
        }

    var pairingExpiresAt: Long
        get() = prefs.getLong(KEY_PAIRING_TOKEN_EXPIRES, 0L)
        set(value) {
            prefs.edit().putLong(KEY_PAIRING_TOKEN_EXPIRES, value).apply()
        }

    var configVersion: Int
        get() = prefs.getInt(KEY_CONFIG_VERSION, 0)
        set(value) {
            prefs.edit().putInt(KEY_CONFIG_VERSION, value).apply()
        }

    /** 待补传的答题记录（JSON 数组），联网后批量上报。 */
    var pendingAttempts: String
        get() = prefs.getString(KEY_PENDING_ATTEMPTS, "[]").orEmpty()
        set(value) {
            prefs.edit().putString(KEY_PENDING_ATTEMPTS, value).apply()
        }

    /** 解绑 / 设备被吊销时清空服务端身份，但不删除本地 PIN 与设置。 */
    fun clearServerIdentity() {
        prefs.edit()
            .putString(KEY_DEVICE_TOKEN, "")
            .putString(KEY_DEVICE_ID, "")
            .putString(KEY_PAIRING_TOKEN, "")
            .putString(KEY_SERVER_PAIRING_CODE, "")
            .putString(KEY_PAIRING_QR, "")
            .putLong(KEY_PAIRING_TOKEN_EXPIRES, 0L)
            .putInt(KEY_CONFIG_VERSION, 0)
            .apply()
    }

    /** 配对码本地生成，5 分钟轮换；未配置服务器时作为离线兜底展示。 */
    fun currentPairingCode(): String {
        val now = System.currentTimeMillis()
        val code = prefs.getString(KEY_PAIRING_CODE, null)
        val expiresAt = prefs.getLong(KEY_PAIRING_EXPIRES, 0L)
        if (!code.isNullOrEmpty() && now < expiresAt) return code
        return rotatePairingCode()
    }

    /** 手动刷新冷却剩余毫秒；>0 表示冷却中，避免连续换码把服务端打成限流。 */
    fun pairingRotateRemainMillis(): Long {
        val last = prefs.getLong(KEY_PAIRING_ROTATE_TS, 0L)
        if (last <= 0L) return 0L
        val remain = last + PAIRING_ROTATE_COOLDOWN_MILLIS - System.currentTimeMillis()
        return if (remain > 0L) remain else 0L
    }

    fun rotatePairingCode(): String {
        val now = System.currentTimeMillis()
        val existing = prefs.getString(KEY_PAIRING_CODE, null)
        val expiresAt = prefs.getLong(KEY_PAIRING_EXPIRES, 0L)
        // 冷却期内且旧码仍然有效：直接复用，不生成新码。
        if (pairingRotateRemainMillis() > 0L && !existing.isNullOrEmpty() && now < expiresAt) {
            return existing
        }
        val code = String.format(Locale.CHINA, "%06d", Random.nextInt(100000, 1000000))
        prefs.edit()
            .putString(KEY_PAIRING_CODE, code)
            .putLong(KEY_PAIRING_EXPIRES, now + PAIRING_CODE_TTL_MILLIS)
            .putLong(KEY_PAIRING_ROTATE_TS, now)
            .apply()
        return code
    }

    /** 仅重置可调设置，不动孩子档案、配对状态与今日用量。 */
    fun resetDefaults() {
        prefs.edit()
            .remove(KEY_BASE_MINUTES)
            .remove(KEY_DAILY_LIMIT)
            .remove(KEY_REMAINING_MODE)
            .remove(KEY_WRONG_REDUCTION)
            .remove(KEY_EXPLANATION)
            .remove(KEY_COOLDOWN)
            .remove(KEY_REQUIRED_CORRECT)
            .remove(KEY_WRONG_PENALTY_MINUTES)
            .remove(KEY_OFFLINE_DURATION_SCALE)
            .remove(KEY_OFFLINE_MAX_ROUNDS)
            .apply()
    }

    private companion object {
        const val PREFS_NAME = "kidslock_prefs"

        const val KEY_CLIENT_ID = "client_id"
        const val KEY_SETUP_DONE = "setup_done"
        const val KEY_PARENT_PAUSED = "parent_paused"
        const val KEY_DEFAULT_CHILD = "default_child_id"
        const val KEY_LAST_CHILD = "last_child_id"
        const val KEY_CHILDREN_CACHE = "children_cache"
        const val KEY_PIN_VERIFIER = "pin_verifier"
        const val KEY_PIN_FAILS = "pin_fail_count"
        const val KEY_PIN_LOCK_UNTIL = "pin_lock_until"
        const val KEY_BASE_MINUTES = "base_minutes"
        const val KEY_DAILY_LIMIT = "daily_limit_minutes"
        const val KEY_REMAINING_MODE = "remaining_mode"
        const val KEY_WRONG_REDUCTION = "wrong_reduction"
        const val KEY_EXPLANATION = "explanation_enabled"
        const val KEY_COOLDOWN = "cooldown_enabled"
        const val KEY_REQUIRED_CORRECT = "required_correct"
        const val KEY_WRONG_PENALTY_MINUTES = "wrong_penalty_minutes"
        const val KEY_OFFLINE_DURATION_SCALE = "offline_duration_scale"
        const val KEY_OFFLINE_MAX_ROUNDS = "offline_max_rounds_per_day"
        const val KEY_LOCKED = "locked"
        const val KEY_REMAINING_SECONDS = "remaining_seconds"
        const val KEY_LAST_SEEN = "last_seen_wall"
        const val KEY_SCHEDULE_ENABLED = "schedule_enabled"
        const val KEY_SCHEDULE_START = "schedule_start"
        const val KEY_SCHEDULE_END = "schedule_end"
        const val KEY_USAGE_PREFIX = "usage:"
        const val KEY_OFFLINE_ROUND_PREFIX = "offline_rounds:"
        const val KEY_SEEN = "seen_questions"
        const val KEY_ANSWER_OUTCOME = "answer_outcomes"
        const val KEY_PAIRING_CODE = "pairing_code"
        const val KEY_PAIRING_EXPIRES = "pairing_code_expires"
        const val KEY_PAIRING_ROTATE_TS = "pairing_code_rotate_ts"

        const val KEY_SERVER_URL = "server_base_url"
        const val KEY_DEVICE_TOKEN = "device_token"
        const val KEY_DEVICE_ID = "device_id"
        const val KEY_PAIRING_TOKEN = "pairing_token"
        const val KEY_SERVER_PAIRING_CODE = "server_pairing_code"
        const val KEY_PAIRING_QR = "pairing_qr_payload"
        const val KEY_PAIRING_TOKEN_EXPIRES = "pairing_token_expires"
        const val KEY_CONFIG_VERSION = "config_version"
        const val KEY_PENDING_ATTEMPTS = "pending_attempts"

        const val DEFAULT_BASE_MINUTES = 10
        const val DEFAULT_DAILY_LIMIT = 60
        const val SEEN_WINDOW_MILLIS = 24 * 60 * 60 * 1000L
        const val PAIRING_CODE_TTL_MILLIS = 5 * 60 * 1000L
        const val PAIRING_ROTATE_COOLDOWN_MILLIS = 60 * 1000L
    }
}
