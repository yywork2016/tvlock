package com.kidslock.tv.net

import android.os.Handler
import android.os.Looper
import com.kidslock.tv.core.AppGraph
import com.kidslock.tv.core.ChildProfile
import com.kidslock.tv.core.Children
import com.kidslock.tv.core.ConfigStore
import com.kidslock.tv.core.DeviceHealth
import com.kidslock.tv.core.LockPhase
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import okhttp3.OkHttpClient
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import org.json.JSONObject
import java.util.concurrent.TimeUnit

enum class LinkStatus { UNCONFIGURED, CONNECTING, WAITING, BOUND, ERROR }

data class LinkState(
    val status: LinkStatus = LinkStatus.UNCONFIGURED,
    val code: String = "",
    val qrPayload: String = "",
    val message: String = "",
    val serverUrl: String = "",
    val bound: Boolean = false
)

/**
 * 设备侧联网编排：配对 → 领令牌 → 同步配置 → 心跳/状态上报 → WebSocket 指令。
 *
 * 生命周期跟 Application 走（不跟 Activity），锁屏页被重建也不会中断轮询。
 * 任何一步失败都只降级不崩溃：断网时本地题库、本地 PIN、本地计时全部照常工作，
 * 恢复联网后由心跳补传积压并记录。
 */
class DeviceLink(
    private val api: ApiClient,
    private val config: ConfigStore,
    private val remoteQuiz: RemoteQuiz
) {

    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    // SessionController 的状态字段没有加锁，所有写入统一切回主线程。
    private val mainHandler = Handler(Looper.getMainLooper())
    private val _state = MutableStateFlow(LinkState(serverUrl = config.serverBaseUrl, bound = config.isBound))
    val state: StateFlow<LinkState> = _state.asStateFlow()

    private var started = false
    private var pairingJob: Job? = null
    private var maintenanceJob: Job? = null
    private var reconnectScheduled = false
    private var ws: WebSocket? = null

    /** 申请配对 token 失败后的退避窗口：避免撞上服务端频控后仍每秒重试。 */
    private var pairingBackoffUntil = 0L
    private var pairingFailures = 0

    private val wsClient: OkHttpClient = OkHttpClient.Builder()
        .pingInterval(25, TimeUnit.SECONDS)
        .readTimeout(0, TimeUnit.MILLISECONDS)
        .build()

    @Synchronized
    fun start() {
        if (started) return
        started = true
        if (!api.isConfigured()) {
            update(LinkStatus.UNCONFIGURED, message = "未配置服务器，当前为本地模式")
            return
        }
        if (config.isBound) {
            scope.launch { onBound() }
        } else {
            startPairing()
        }
    }

    /** 家长改了服务器地址，或设备被吊销后重新配对。 */
    @Synchronized
    fun restart() {
        pairingJob?.cancel()
        maintenanceJob?.cancel()
        pairingJob = null
        maintenanceJob = null
        ws?.close(1000, "restart")
        ws = null
        started = false
        _state.value = LinkState(serverUrl = config.serverBaseUrl, bound = config.isBound)
        start()
    }

    fun applyServerUrl(raw: String) {
        val value = raw.trim()
        val normalized = if (value.isEmpty() ||
            value.startsWith("http://", true) ||
            value.startsWith("https://", true)
        ) value else "http://$value"
        config.serverBaseUrl = normalized
        if (!config.isBound) config.pairingToken = null
        restart()
    }

    /** 家长点「刷新配对码」：强制作废当前 ticket 重新申请。注意服务端有 1 次/分钟频控。 */
    fun refreshTicket() {
        if (config.isBound) return
        config.pairingToken = null
        restart()
    }

    private fun startPairing() {
        pairingJob?.cancel()
        pairingJob = scope.launch {
            while (isActive) {
                if (System.currentTimeMillis() < pairingBackoffUntil) {
                    delay(1000)
                    continue
                }
                try {
                    val wallNow = System.currentTimeMillis()
                    var token = config.pairingToken
                    if (token.isNullOrEmpty() || config.pairingExpiresAt <= wallNow + TICKET_RENEW_MARGIN) {
                        update(LinkStatus.CONNECTING, message = "正在连接服务器…")
                        val ticket = api.requestPairingToken()
                        config.pairingToken = ticket.pairingToken
                        config.serverPairingCode = ticket.pairingCode
                        config.pairingQrPayload = ticket.qrPayload
                        config.pairingExpiresAt = System.currentTimeMillis() +
                            ticket.expiresInSeconds.coerceAtLeast(30) * 1000L
                        config.deviceId = ticket.deviceId
                        token = ticket.pairingToken
                    }
                    update(
                        LinkStatus.WAITING,
                        code = config.serverPairingCode,
                        qrPayload = config.pairingQrPayload,
                        message = "请用家长端小程序扫码，或输入 6 位配对码",
                        serverUrl = config.serverBaseUrl
                    )
                    pairingFailures = 0
                    pairingBackoffUntil = 0L

                    val activeToken = token ?: continue
                    while (isActive) {
                        delay(POLL_INTERVAL)
                        val poll = api.pollPairing(activeToken)
                        when (poll.status) {
                            "bound" -> {
                                val issued = poll.deviceToken
                                if (issued.isNullOrEmpty()) {
                                    // 令牌已被别的轮询领走但本机没存上，只能重新配对。
                                    config.pairingToken = null
                                    break
                                }
                                config.deviceToken = issued
                                poll.deviceId?.let { config.deviceId = it }
                                onBound()
                                return@launch
                            }
                            "expired" -> {
                                config.pairingToken = null
                                break
                            }
                            else -> Unit // pending
                        }
                        if (System.currentTimeMillis() >= config.pairingExpiresAt) {
                            config.pairingToken = null
                            break
                        }
                    }
                } catch (e: CancellationException) {
                    throw e
                } catch (e: Exception) {
                    pairingFailures = (pairingFailures + 1).coerceAtMost(3)
                    val wait = (30_000L shl (pairingFailures - 1)).coerceAtMost(120_000L)
                    pairingBackoffUntil = System.currentTimeMillis() + wait
                    update(
                        LinkStatus.ERROR,
                        message = "连接失败：${shortError(e)}，${wait / 1000} 秒后重试"
                    )
                    delay(wait)
                }
            }
        }
    }

    private suspend fun onBound() {
        update(LinkStatus.BOUND, bound = true, message = "已绑定，正在同步家长设置…")
        syncConfig()
        remoteQuiz.prefetch()
        remoteQuiz.flush()
        startMaintenance()
        connectWebSocket()
        // 绑定完成即进入锁屏，不再停留在配对页；本地档案与 PIN 仍保留。
        if (!AppGraph.session.ui.value.phase.isActiveSession()) {
            mainHandler.post { AppGraph.session.completeLocalSetup() }
        }
        update(LinkStatus.BOUND, bound = true, message = "已绑定家长端，配置已同步")
    }

    private suspend fun syncConfig() {
        try {
            val remote = api.getConfig()
            config.baseMinutes = remote.unlockMinutes.coerceIn(1, 120)
            config.dailyLimitMinutes = remote.dailyLimitMinutes.coerceAtLeast(0)
            config.remainingMode = when (remote.showTimer) {
                "last_minute", "last", "final60" -> 1
                "hidden", "never", "off" -> 2
                else -> 0
            }
            config.explanationEnabled = remote.showExplanation
            config.cooldownEnabled = remote.cooldown
            config.requiredCorrectOverride = remote.requiredCorrect.coerceIn(0, 3)
            config.wrongReductionEnabled = remote.wrongReduction
            config.wrongPenaltyMinutes = remote.penaltyMinutesPerWrong
            config.offlineDurationScale = remote.offlineDurationScale.toFloat()
            config.offlineMaxRoundsPerDay = remote.offlineMaxRoundsPerDay
            config.configVersion = remote.version

            // 答题解锁时段：家长在手机上设定，服务端为准。
            // 只改内存+落盘，具体生效由 SessionController.tick() 重新判定。
            config.scheduleEnabled = remote.scheduleEnabled
            config.scheduleStart = remote.scheduleStart
            config.scheduleEnd = remote.scheduleEnd

            // 真实孩子档案：绑定后必须用家长端维护的 ID 取题与上报，
            // 否则所有数据都会串到本地演示档案上。
            if (remote.children.isNotEmpty()) {
                Children.replace(remote.children.map { ChildProfile(it.id, it.name, it.grade) })
                // 落盘一份镜像：进程被小米清理器 kill 后重启时可直接恢复档案，
                // 不必等网络回来再确定「谁在看电视」。
                config.childrenCache = Children.encode(Children.all)
            }
            if (remote.defaultChildId.isNotEmpty()) {
                config.defaultChildId = remote.defaultChildId
            }
            // 家长在手机上设的 PIN 直接覆盖本地：手机与电视必须是一套口令，
            // 否则断网时家长在电视上根本解不开。空值表示家长关闭了 PIN。
            if (remote.pinVerifier.isNotEmpty() && remote.pinVerifier != config.pinVerifier) {
                config.pinVerifier = remote.pinVerifier
                config.pinFailCount = 0
                config.pinLockUntil = 0L
            }
            mainHandler.post { AppGraph.session.onChildrenUpdated() }
        } catch (e: Exception) {
            // 配置拉不到时用本地设置继续工作，不阻塞锁屏。
            update(LinkStatus.BOUND, bound = true, message = "配置暂未同步：${shortError(e)}")
        }
    }

    private fun startMaintenance() {
        maintenanceJob?.cancel()
        maintenanceJob = scope.launch {
            while (isActive) {
                delay(HEARTBEAT_INTERVAL)
                try {
                    // 每次心跳附带能力快照：家长端能按项看到悬浮窗/无障碍/后台保活状态。
                    val beat = api.heartbeat(DeviceHealth.snapshot())
                    // 心跳成功即在线：状态机据此恢复正常时长与轮次规则。
                    AppGraph.session.offlineMode = false
                    // 用服务端时间校准本地时钟，防止改系统日期刷每日额度 / 解 PIN 锁定。
                    config.syncServerClock(beat.serverTime)
                    if (beat.configVersion != config.configVersion) syncConfig()
                    reportCurrentState()
                    remoteQuiz.flush()
                    if (!beat.wsOnline) connectWebSocket()
                } catch (e: CancellationException) {
                    throw e
                } catch (e: ApiException) {
                    if (e.httpCode == 401 || e.apiCode == 40101) {
                        // 令牌被吊销 / 丢失：清掉本机身份重新进入配对，避免僵死。
                        mainHandler.post {
                            config.clearServerIdentity()
                            remoteQuiz.clearQueue()
                            AppGraph.session.onServerRevoked()
                            restart()
                        }
                        return@launch
                    }
                    // 服务端可达但返回错误：网络本身是通的，按在线处理。
                    AppGraph.session.offlineMode = false
                } catch (e: Exception) {
                    // 断网：切到离线规则（折减时长 + 每日轮次上限）。
                    AppGraph.session.offlineMode = true
                }
            }
        }
    }

    private suspend fun reportCurrentState() {
        val ui = AppGraph.session.ui.value
        val phase = when (ui.phase) {
            LockPhase.UNLOCKED -> "unlocked"
            LockPhase.LOCKED -> "locked"
            LockPhase.TODAY_END -> "locked"
            LockPhase.PARENT_PAUSED -> "paused"
            // 时段外静默：对家长端来说就是「没在管」，不是锁定也不是暂停。
            LockPhase.QUIET -> "idle"
            LockPhase.PAIRING, LockPhase.CHILD_SELECT -> "idle"
        }
        // 断网期间的解锁按离线计：服务端据此累加 offline_unlock_count，
        // 并走离线规则（折减时长、限制每日轮次）。
        val offline = isOffline()
        api.reportState(
            phase = phase,
            remainingSeconds = ui.remainingSeconds,
            dailyUsedSeconds = ui.dailyUsedSeconds,
            sessionStartedAt = ApiClient.nowServerTs(),
            childId = AppGraph.session.currentChildId(),
            offline = offline
        )
    }

    /** 还在连、连接失败或压根未配置，都算离线。 */
    private fun isOffline(): Boolean = when (state.value.status) {
        LinkStatus.BOUND -> false
        LinkStatus.CONNECTING, LinkStatus.WAITING -> true
        LinkStatus.UNCONFIGURED, LinkStatus.ERROR -> true
    }

    private fun connectWebSocket() {
        if (ws != null || !config.isBound) return
        val request = api.webSocketRequest() ?: return
        ws = wsClient.newWebSocket(request, object : WebSocketListener() {
            override fun onMessage(webSocket: WebSocket, text: String) {
                handleFrame(text)
            }

            override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
                ws = null
                scheduleReconnect()
            }

            override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
                ws = null
                scheduleReconnect()
            }
        })
    }

    private fun handleFrame(text: String) {
        val frame = runCatching { JSONObject(text) }.getOrElse { return }
        val type = frame.optString("type")
        when {
            type == "device.revoked" -> {
                config.clearServerIdentity()
                remoteQuiz.clearQueue()
                mainHandler.post { AppGraph.session.onServerRevoked() }
                restart()
            }
            type == "config.updated" -> scope.launch { syncConfig() }
            type.startsWith("command.") -> handleCommand(type.removePrefix("command."), frame)
        }
    }

    /** 指令按真实执行结果回执；未实现的指令如实标 unsupported，不伪造成功。 */
    private fun handleCommand(name: String, frame: JSONObject) {
        val commandId = frame.optString("command_id")
        val payload = frame.optJSONObject("data") ?: JSONObject()
        val minutes = payload.optInt("minutes", 10)
        val childId = payload.optString("child_id")
        mainHandler.post {
            val session = AppGraph.session
            val result = when (name) {
                "lock" -> { session.pauseProtection(); "ok" }
                "release_parent_lock" -> { session.resumeProtection(); "ok" }
                "end_temp_unlock" -> { session.interruptWatching(); "ok" }
                // 抽查 = 插一题 + 暂停计时，答对恢复原剩余；不能走 interruptWatching 清零。
                "verify" -> { session.beginParentVerify(); "ok" }
                "temp_unlock" -> { session.parentUnlock(minutes); "ok" }
                "switch_child" -> {
                    if (Children.find(childId) != null) { session.chooseChild(childId); "ok" }
                    else "unsupported"
                }
                // 远程抓拍需要截图上传通道，M0 未实现。
                else -> "unsupported"
            }
            if (commandId.isNotEmpty()) {
                // reason 会随 result_json 落库，家长端可显示具体失败原因而不是泛化的「失败」。
                val ackData = JSONObject().put("result", result)
                if (result == "unsupported") {
                    ackData.put("reason", "当前电视版本不支持该指令")
                }
                val ack = JSONObject()
                    .put("type", "command.ack")
                    .put("command_id", commandId)
                    .put("data", ackData)
                ws?.send(ack.toString())
            }
        }
    }

    private fun scheduleReconnect() {
        if (reconnectScheduled || !config.isBound) return
        reconnectScheduled = true
        scope.launch {
            delay(RECONNECT_DELAY)
            reconnectScheduled = false
            connectWebSocket()
        }
    }

    private fun update(
        status: LinkStatus,
        code: String? = null,
        qrPayload: String? = null,
        message: String? = null,
        bound: Boolean? = null,
        serverUrl: String? = null
    ) {
        val current = _state.value
        _state.value = current.copy(
            status = status,
            code = code ?: current.code,
            qrPayload = qrPayload ?: current.qrPayload,
            message = message ?: current.message,
            bound = bound ?: current.bound,
            serverUrl = serverUrl ?: current.serverUrl
        )
    }

    private fun shortError(e: Exception): String =
        (e.message ?: e.javaClass.simpleName).take(48)

    private fun LockPhase.isActiveSession(): Boolean =
        this == LockPhase.LOCKED || this == LockPhase.UNLOCKED || this == LockPhase.QUIET ||
            this == LockPhase.TODAY_END || this == LockPhase.PARENT_PAUSED ||
            this == LockPhase.CHILD_SELECT

    private companion object {
        const val POLL_INTERVAL = 3_000L
        const val TICKET_RENEW_MARGIN = 10_000L
        const val HEARTBEAT_INTERVAL = 30_000L
        const val RECONNECT_DELAY = 5_000L
    }
}
