package com.kidslock.tv.core

import android.content.Context
import android.os.SystemClock
import com.kidslock.tv.net.ApiClient
import com.kidslock.tv.net.DeviceLink
import com.kidslock.tv.net.RemoteQuiz
import com.kidslock.tv.service.LockOverlayService
import com.kidslock.tv.session.SessionController

/** 极简依赖容器，进程内单例，服务与界面共享同一份会话状态。 */
object AppGraph {

    lateinit var config: ConfigStore
        private set
    lateinit var quizEngine: QuizEngine
        private set
    lateinit var session: SessionController
        private set
    lateinit var api: ApiClient
        private set
    lateinit var remoteQuiz: RemoteQuiz
        private set
    lateinit var link: DeviceLink
        private set

    var service: LockOverlayService? = null
    var lockActivityVisible: Boolean = false
    var suppressReassertUntil: Long = 0L

    /**
     * 家长面板 / PIN 键盘是否正开着。
     * 无障碍服务靠它放行返回键，否则家长自己也没法退出面板。
     */
    @Volatile
    var parentUiOpen: Boolean = false

    private lateinit var appContext: Context

    fun init(context: Context) {
        if (this::config.isInitialized) return
        appContext = context.applicationContext
        config = ConfigStore(appContext)
        // 进程被系统 kill 后重启时（守护包拉活 / 冷启动），先用本地缓存的档案恢复，
        // 否则 Children 只剩内置示例，session.start 匹配不到上次的孩子，
        // 会误判成「多人家庭且没人选过」而重新弹出「谁在看电视？」。
        Children.restore(config.childrenCache)
        api = ApiClient(config)
        quizEngine = QuizEngine(appContext, config)
        remoteQuiz = RemoteQuiz(api, config)
        session = SessionController(config, quizEngine, remoteQuiz)
        link = DeviceLink(api, config, remoteQuiz)
    }

    /** 供 Application 之外的组件（无障碍服务、广播）安全取用上下文。 */
    fun isReady(): Boolean = this::config.isInitialized && this::session.isInitialized

    fun contextOrNull(): Context? = if (this::config.isInitialized) appContext else null

    /** 由 Application 启动，保证锁屏页重建时配对/心跳不中断。 */
    fun startNetwork() {
        if (this::link.isInitialized) link.start()
    }

    /** 锁屏页被切走或息屏后，请求服务尽快重新盖回来。 */
    fun requestReassert(reason: String, delayMillis: Long = 0L) {
        if (isReassertSuppressed()) return
        val running = service
        if (running != null) {
            running.requestReassert(reason, delayMillis)
        } else if (this::config.isInitialized) {
            LockOverlayService.start(appContext)
        }
    }

    /** 家长主动打开系统设置页时，短暂暂停「重新覆盖」，避免把设置页盖掉。 */
    fun suppressReassert(durationMillis: Long = 120_000L) {
        suppressReassertUntil = SystemClock.elapsedRealtime() + durationMillis
    }

    fun clearReassertSuppression() {
        suppressReassertUntil = 0L
    }

    fun isReassertSuppressed(): Boolean =
        SystemClock.elapsedRealtime() < suppressReassertUntil
}
