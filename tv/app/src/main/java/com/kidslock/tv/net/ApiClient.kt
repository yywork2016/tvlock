package com.kidslock.tv.net

import android.os.Build
import com.kidslock.tv.BuildConfig
import com.kidslock.tv.core.ConfigStore
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONArray
import org.json.JSONObject
import java.io.IOException
import java.net.URLEncoder
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale
import java.util.TimeZone
import java.util.concurrent.TimeUnit

/** 服务端返回 code != 0，或网络层异常。 */
class ApiException(val apiCode: Int, val httpCode: Int, override val message: String) :
    IOException(message)

data class PairingTicket(
    val deviceId: String,
    val pairingToken: String,
    val pairingCode: String,
    val qrPayload: String,
    val expiresAt: String,
    val expiresInSeconds: Int
)

data class PairingPoll(
    val status: String,
    val deviceId: String?,
    val deviceToken: String?,
    val configVersion: Int
)

data class DeviceConfig(
    val unlockMinutes: Int,
    val dailyLimitMinutes: Int,
    val showTimer: String,
    val showExplanation: Boolean,
    val cooldown: Boolean,
    val requiredCorrect: Int,
    val wrongReduction: Boolean,
    val penaltyMinutesPerWrong: Int,
    val masteryThreshold: Int,
    val wrongReview: Boolean,
    val difficulty: String,
    val subjects: List<String>,
    val offlineDurationScale: Double,
    val offlineMaxRoundsPerDay: Int,
    val plan: String,
    val version: Int,
    val updatedAt: String,
    /** 答题解锁时段：只有落在这个区间内电视才要求答题解锁，其余时间静默关闭。 */
    val scheduleEnabled: Boolean,
    val scheduleStart: String,
    val scheduleEnd: String,
    /** 家长端维护的真实孩子档案；绑定后以它为准，取题与上报都要带 child_id。 */
    val children: List<RemoteChild>,
    val defaultChildId: String,
    /** 家长 PIN 的加盐 verifier（与手机端同一套 PIN）；为空表示未设置。 */
    val pinVerifier: String
)

/** 服务端下发的孩子档案（只保留电视端需要的字段）。 */
data class RemoteChild(
    val id: String,
    val name: String,
    val grade: Int
)

/** 服务端下发的题目；答案下标随每次 shuffle 变化，不能缓存复用。 */
data class RemoteQuestion(
    val id: String,
    val subject: String,
    val grade: Int,
    val type: String,
    val stem: String,
    val options: List<String>,
    val correctIndex: Int?,
    val source: String,
    val serveId: String,
    val explanation: String
)

data class GradingResult(
    val isCorrect: Boolean,
    val correctIndex: Int,
    val explanation: String
)

data class HeartbeatResult(
    val serverTime: String,
    val configVersion: Int,
    val wsOnline: Boolean,
    /** 版本发布提示：当前 TV 版本先只解析，UI 展示由后续版本接入。 */
    val latestVersion: String = "",
    val updateAvailable: Boolean = false,
    val forceUpdate: Boolean = false
)

/** 一条待上报的答题记录，clientAttemptId 是服务端幂等键。 */
data class AttemptRecord(
    val clientAttemptId: String,
    val questionId: String,
    val questionSource: String,
    val serveId: String,
    val answerIndex: Int,
    val durationMs: Long,
    val answeredAt: String,
    val childId: String = "",
    val offline: Boolean = false
) {
    fun toJson(): JSONObject = JSONObject()
        .put("client_attempt_id", clientAttemptId)
        .put("child_id", childId)
        .put("question_id", questionId)
        .put("question_source", questionSource)
        .put("serve_id", serveId)
        .put("answer_index", answerIndex)
        .put("duration_ms", durationMs)
        .put("answered_at", answeredAt)
        .put("offline", offline)

    companion object {
        fun fromJson(o: JSONObject): AttemptRecord = AttemptRecord(
            clientAttemptId = o.optString("client_attempt_id"),
            questionId = o.optString("question_id"),
            questionSource = o.optString("question_source"),
            serveId = o.optString("serve_id"),
            answerIndex = o.optInt("answer_index"),
            durationMs = o.optLong("duration_ms"),
            answeredAt = o.optString("answered_at"),
            childId = o.optString("child_id"),
            offline = o.optBoolean("offline")
        )
    }
}

/**
 * 与 Go 服务端的 REST 通道。全部走 /v1，统一信封 {code,message,data,requestId}。
 * 设备令牌只以 Authorization: Bearer 发送；配对相关两个端点不需要任何鉴权。
 */
class ApiClient(private val config: ConfigStore) {

    private val client: OkHttpClient = OkHttpClient.Builder()
        .connectTimeout(5, TimeUnit.SECONDS)
        .readTimeout(8, TimeUnit.SECONDS)
        .writeTimeout(8, TimeUnit.SECONDS)
        .retryOnConnectionFailure(true)
        .build()

    private fun baseUrl(): String = config.serverBaseUrl.trim().trimEnd('/')

    fun isConfigured(): Boolean = baseUrl().isNotEmpty()

    private suspend fun call(
        method: String,
        path: String,
        body: JSONObject? = null,
        auth: Boolean = false
    ): JSONObject = withContext(Dispatchers.IO) {
        val base = baseUrl()
        if (base.isEmpty()) throw ApiException(0, 0, "尚未配置服务器地址")

        val builder = Request.Builder()
            .url("$base$path")
            .header("Accept", "application/json")
        if (auth) {
            val token = config.deviceToken
                ?: throw ApiException(0, 401, "设备尚未绑定，无法调用该接口")
            builder.header("Authorization", "Bearer $token")
        }

        val requestBody = (body?.toString() ?: "{}").toRequestBody(JSON_TYPE)
        when (method) {
            "GET" -> builder.get()
            "POST" -> builder.post(requestBody)
            "PUT" -> builder.put(requestBody)
            "DELETE" -> builder.delete()
            else -> error("unsupported method: $method")
        }

        client.newCall(builder.build()).execute().use { response ->
            val text = response.body?.string().orEmpty()
            val envelope = runCatching { JSONObject(text) }
                .getOrElse { throw ApiException(0, response.code, "服务端响应不是 JSON") }
            val apiCode = envelope.optInt("code", -1)
            if (apiCode != 0) {
                throw ApiException(
                    apiCode,
                    response.code,
                    envelope.optString("message", "请求失败（HTTP ${response.code}）")
                )
            }
            envelope.optJSONObject("data") ?: JSONObject()
        }
    }

    /** 1) TV 匿名申请一次性配对凭证。client_id 用安装时生成的 UUID，不用 Android ID。 */
    suspend fun requestPairingToken(): PairingTicket {
        val meta = JSONObject()
            .put("client_id", config.clientId)
            .put("model", Build.MODEL.orEmpty())
            .put("brand", Build.BRAND.orEmpty())
            .put("android_version", Build.VERSION.RELEASE.orEmpty())
            .put("sdk_int", Build.VERSION.SDK_INT)
            .put("app_version", BuildConfig.VERSION_NAME)
            .put("capabilities", JSONObject().put("overlay", true).put("sdk", Build.VERSION.SDK_INT))
        val data = call("POST", "/v1/devices/pairing-tokens", meta)
        return PairingTicket(
            deviceId = data.optString("device_id"),
            pairingToken = data.optString("pairing_token"),
            pairingCode = data.optString("pairing_code"),
            qrPayload = data.optString("qr_payload"),
            expiresAt = data.optString("expires_at"),
            expiresInSeconds = data.optInt("expires_in", 300)
        )
    }

    /** 2) TV 轮询绑定结果。device_token 只在首次 bound 时下发，必须立刻持久化。 */
    suspend fun pollPairing(token: String): PairingPoll {
        val body = JSONObject()
            .put("client_id", config.clientId)
            .put("pairing_token", token)
        val data = call("POST", "/v1/device/pairing-status", body)
        return PairingPoll(
            status = data.optString("status"),
            deviceId = data.optString("device_id").takeIf { it.isNotEmpty() },
            deviceToken = data.optString("device_token").takeIf { it.isNotEmpty() },
            configVersion = data.optInt("config_version")
        )
    }

    /** 3) 拉取家长下发的配置并落本地。 */
    suspend fun getConfig(): DeviceConfig {
        val data = call("GET", "/v1/device/config", auth = true)
        val penalty = data.optJSONObject("penalty") ?: JSONObject()
        val offline = data.optJSONObject("offline_rules") ?: JSONObject()
        val entitlements = data.optJSONObject("entitlements") ?: JSONObject()
        val subjectsArray = data.optJSONArray("subjects") ?: JSONArray()
        val subjects = (0 until subjectsArray.length()).map { subjectsArray.optString(it) }
        val childrenArray = data.optJSONArray("children") ?: JSONArray()
        val children = (0 until childrenArray.length()).mapNotNull { index ->
            val item = childrenArray.optJSONObject(index) ?: return@mapNotNull null
            val id = item.optString("id")
            if (id.isEmpty()) null
            else RemoteChild(id = id, name = item.optString("name"), grade = item.optInt("grade"))
        }
        return DeviceConfig(
            unlockMinutes = data.optInt("unlock_minutes", 10),
            dailyLimitMinutes = data.optInt("daily_limit_minutes", 60),
            showTimer = data.optString("show_timer", "always"),
            showExplanation = data.optBoolean("show_explanation", true),
            cooldown = data.optBoolean("cooldown", true),
            requiredCorrect = data.optInt("required_correct", 0),
            wrongReduction = data.optBoolean("wrong_reduction", true),
            penaltyMinutesPerWrong = penalty.optInt("minutes_per_wrong", 2).coerceIn(0, 10),
            masteryThreshold = data.optInt("mastery_threshold", 2).coerceIn(1, 5),
            wrongReview = data.optBoolean("wrong_review", true),
            difficulty = data.optString("difficulty", "normal"),
            subjects = subjects,
            offlineDurationScale = offline.optDouble("duration_scale", 0.5),
            offlineMaxRoundsPerDay = offline.optInt("max_rounds_per_day", 3).coerceIn(1, 20),
            plan = entitlements.optString("plan", "free"),
            version = data.optInt("version"),
            updatedAt = data.optString("updated_at"),
            scheduleEnabled = data.optBoolean("schedule_enabled", false),
            scheduleStart = data.optString("schedule_start", com.kidslock.tv.core.LockSchedule.DEFAULT_START),
            scheduleEnd = data.optString("schedule_end", com.kidslock.tv.core.LockSchedule.DEFAULT_END),
            children = children,
            defaultChildId = data.optString("default_child_id"),
            pinVerifier = data.optString("pin_verifier")
        )
    }

    /** 4) 预取一道题。42201（题库耗尽）返回 null，让本地题库兜底。 */
    suspend fun nextQuestion(childId: String = ""): RemoteQuestion? {
        val data = try {
            call("POST", "/v1/device/quiz/next", JSONObject().put("child_id", childId), auth = true)
        } catch (e: ApiException) {
            if (e.apiCode == 42201 || e.httpCode == 422) return null
            throw e
        }
        val q = data.optJSONObject("question") ?: return null
        val optionsArray = q.optJSONArray("options") ?: JSONArray()
        val options = (0 until optionsArray.length()).map { optionsArray.optString(it) }
        if (options.isEmpty()) return null
        return RemoteQuestion(
            id = q.optString("id"),
            subject = q.optString("subject"),
            grade = q.optInt("grade"),
            type = q.optString("type"),
            stem = q.optString("stem"),
            options = options,
            correctIndex = if (q.has("correct_index")) {
                q.optInt("correct_index").coerceIn(0, options.size - 1)
            } else null,
            source = q.optString("source", "builtin"),
            serveId = q.optString("serve_id"),
            explanation = q.optString("explanation")
        )
    }

    /** 5) 批量补传答题记录；返回「已受理 + 明确失败」的幂等键，调用方据此出队。 */
    suspend fun submitAttempts(records: List<AttemptRecord>): Set<String> {
        if (records.isEmpty()) return emptySet()
        val array = JSONArray()
        records.forEach { array.put(it.toJson()) }
        val data = call("POST", "/v1/device/attempts/batch", JSONObject().put("attempts", array), auth = true)
        val handled = mutableSetOf<String>()
        val results = data.optJSONArray("results") ?: JSONArray()
        for (i in 0 until results.length()) {
            results.optJSONObject(i)?.optString("client_attempt_id")?.let { handled += it }
        }
        val errors = data.optJSONArray("errors") ?: JSONArray()
        for (i in 0 until errors.length()) {
            val item = errors.optJSONObject(i) ?: continue
            // retryable=true 是服务端临时故障，保留在队列里下次重试，不丢弃。
            if (item.optBoolean("retryable", false)) continue
            item.optString("client_attempt_id")?.let { handled += it }
        }
        return handled
    }

    /** 5b) 在线题同步判分：正确答案只在作答之后返回。 */
    suspend fun checkAttempt(record: AttemptRecord): GradingResult {
        val data = call("POST", "/v1/device/attempts/check", record.toJson(), auth = true)
        return GradingResult(
            isCorrect = data.optBoolean("is_correct"),
            correctIndex = data.optInt("correct_index", -1),
            explanation = data.optString("explanation")
        )
    }

    /** 6) 上报当前锁屏状态与今日用量。phase 必须是服务端白名单值。 */
    suspend fun reportState(
        phase: String,
        remainingSeconds: Int,
        dailyUsedSeconds: Int,
        sessionStartedAt: String,
        childId: String = "",
        offline: Boolean = false
    ) {
        val body = JSONObject()
            .put("phase", phase)
            .put("child_id", childId)
            .put("remaining_seconds", remainingSeconds)
            .put("daily_used_seconds", dailyUsedSeconds)
            .put("session_started_at", sessionStartedAt)
            .put("source", "app")
            .put("offline", offline)
        call("POST", "/v1/device/state", body, auth = true)
    }

    /** 7) 心跳：发现 config_version 变化 + 上报管控能力 + 顺带取回版本提示。 */
    suspend fun heartbeat(health: JSONObject? = null): HeartbeatResult {
        val data = call("POST", "/v1/device/heartbeat", health ?: JSONObject(), auth = true)
        val release = data.optJSONObject("release")
        return HeartbeatResult(
            serverTime = data.optString("server_time"),
            configVersion = data.optInt("config_version"),
            wsOnline = data.optBoolean("ws_online"),
            latestVersion = release?.optString("version").orEmpty(),
            updateAvailable = release?.optBoolean("update_available") ?: false,
            forceUpdate = release?.optBoolean("force_update") ?: false
        )
    }

    /** WS 地址由 REST base 推导；token 放 query，服务端 ws.go 优先读它。 */
    fun webSocketRequest(): Request? {
        val base = baseUrl()
        val token = config.deviceToken ?: return null
        if (base.isEmpty()) return null
        val wsBase = when {
            base.startsWith("https://") -> "wss://" + base.removePrefix("https://")
            base.startsWith("http://") -> "ws://" + base.removePrefix("http://")
            else -> "ws://$base"
        }
        val url = "$wsBase/v1/ws/device?token=" + URLEncoder.encode(token, "UTF-8")
        return Request.Builder().url(url).build()
    }

    companion object {
        private val JSON_TYPE = "application/json; charset=utf-8".toMediaType()

        /** 服务端 TS 格式：UTC 秒级 2006-01-02T15:04:05Z。 */
        fun nowServerTs(): String {
            val format = SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss'Z'", Locale.US)
            format.timeZone = TimeZone.getTimeZone("UTC")
            return format.format(Date())
        }
    }
}
