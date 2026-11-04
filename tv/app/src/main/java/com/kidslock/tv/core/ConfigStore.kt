package com.kidslock.tv.core

import android.content.Context
import android.content.SharedPreferences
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

    fun todayKey(): String = dayFormat.format(Date())

    fun usageToday(childId: String): Int =
        prefs.getInt("$KEY_USAGE_PREFIX${todayKey()}:$childId", 0)

    fun addUsageToday(childId: String, seconds: Int) {
        if (seconds <= 0) return
        val key = "$KEY_USAGE_PREFIX${todayKey()}:$childId"
        prefs.edit().putInt(key, prefs.getInt(key, 0) + seconds).apply()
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
        val now = System.currentTimeMillis()
        val recent = seenQuestions()
            .filterValues { now - it < SEEN_WINDOW_MILLIS }
            .toMutableMap()
        recent[questionId] = now
        val json = JSONObject()
        recent.forEach { (key, value) -> json.put(key, value) }
        prefs.edit().putString(KEY_SEEN, json.toString()).apply()
    }

    /** 配对码本地生成，5 分钟轮换；M0 仅做展示，不联网校验。 */
    fun currentPairingCode(): String {
        val now = System.currentTimeMillis()
        val code = prefs.getString(KEY_PAIRING_CODE, null)
        val expiresAt = prefs.getLong(KEY_PAIRING_EXPIRES, 0L)
        if (!code.isNullOrEmpty() && now < expiresAt) return code
        return rotatePairingCode()
    }

    fun rotatePairingCode(): String {
        val code = String.format(Locale.CHINA, "%06d", Random.nextInt(100000, 1000000))
        prefs.edit()
            .putString(KEY_PAIRING_CODE, code)
            .putLong(KEY_PAIRING_EXPIRES, System.currentTimeMillis() + PAIRING_CODE_TTL_MILLIS)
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
            .apply()
    }

    private companion object {
        const val PREFS_NAME = "kidslock_prefs"

        const val KEY_CLIENT_ID = "client_id"
        const val KEY_SETUP_DONE = "setup_done"
        const val KEY_PARENT_PAUSED = "parent_paused"
        const val KEY_DEFAULT_CHILD = "default_child_id"
        const val KEY_LAST_CHILD = "last_child_id"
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
        const val KEY_LOCKED = "locked"
        const val KEY_REMAINING_SECONDS = "remaining_seconds"
        const val KEY_LAST_SEEN = "last_seen_wall"
        const val KEY_USAGE_PREFIX = "usage:"
        const val KEY_SEEN = "seen_questions"
        const val KEY_PAIRING_CODE = "pairing_code"
        const val KEY_PAIRING_EXPIRES = "pairing_code_expires"

        const val DEFAULT_BASE_MINUTES = 10
        const val DEFAULT_DAILY_LIMIT = 60
        const val SEEN_WINDOW_MILLIS = 24 * 60 * 60 * 1000L
        const val PAIRING_CODE_TTL_MILLIS = 5 * 60 * 1000L
    }
}
