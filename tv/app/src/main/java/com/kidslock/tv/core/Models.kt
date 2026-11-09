package com.kidslock.tv.core

import org.json.JSONArray
import org.json.JSONObject

/** 科目分类，与自定义题库的段名一一对应。 */
enum class Subject(val label: String) {
    MATH("数学"),
    PINYIN("拼音"),
    ENGLISH("英语"),
    POETRY("古诗"),
    CHINESE("语文"),
    PHYSICS("物理"),
    ETHICS("道德与法治"),
    HISTORY("历史"),
    GEOGRAPHY("地理"),
    BIOLOGY("生物"),
    CUSTOM("自定义");

    companion object {
        /** 服务端 questions.subject 取值 → 本地科目标签。未知科目归到自定义。 */
        fun fromServer(value: String?): Subject = when (value?.lowercase()) {
            "math" -> MATH
            "pinyin", "hanzi" -> PINYIN
            "chinese" -> CHINESE
            "english" -> ENGLISH
            "poetry" -> POETRY
            "physics" -> PHYSICS
            "ethics", "daofa", "politics" -> ETHICS
            "history" -> HISTORY
            "geography" -> GEOGRAPHY
            "biology" -> BIOLOGY
            else -> CUSTOM
        }
    }
}

/** 孩子档案。绑定后由家长端下发真实档案，未绑定时才用内置示例。 */
data class ChildProfile(
    val id: String,
    val name: String,
    val grade: Int
)

/**
 * 年级展示，与家长端 GRADES 保持一致：0 幼儿 / 1-6 小学 / 7 初一 / 8 初二 / 9 初三。
 * 初中三个年级不能再显示成「7 年级」这类小学口径。
 */
fun gradeLabel(grade: Int): String = when (grade) {
    0 -> "幼儿"
    in 1..6 -> "${grade}年级"
    7 -> "初一"
    8 -> "初二"
    9 -> "初三"
    else -> "${grade}年级"
}

object Children {
    /** 未绑定 / 拉取失败时的兜底档案，保证本地也能完整跑通答题解锁。 */
    private val fallback: List<ChildProfile> = listOf(
        ChildProfile("child_ming", "小明", 3),
        ChildProfile("child_lan", "小兰", 1)
    )

    @Volatile
    private var remote: List<ChildProfile>? = null

    /** 服务端下发过就用真实档案；否则退回本地示例。 */
    val all: List<ChildProfile>
        get() = remote ?: fallback

    /** 是否已使用服务端下发的真实档案。 */
    val isRemote: Boolean
        get() = remote != null

    fun replace(list: List<ChildProfile>) {
        remote = if (list.isEmpty()) null else list
    }

    fun clear() {
        remote = null
    }

    fun find(id: String?): ChildProfile? = all.firstOrNull { it.id == id }

    /**
     * 进程重启后先用本地缓存恢复真实档案。
     *
     * 小米清理器会把整个进程 force-stop，守护包拉活后是全新进程：
     * 此时 Children 只剩内置示例（小明/小兰），而 config.lastChildId 是服务端 UUID，
     * 匹配不上就会误判成「多人家庭且没人选过」→ 又弹一次「谁在看电视？」，
     * 孩子必须重新点一次才能继续。缓存命中即可直接续上原档案。
     */
    fun restore(raw: String?) {
        if (remote != null) return
        val cached = decode(raw)
        if (cached.isNotEmpty()) remote = cached
    }

    /** 档案列表序列化为 JSON，供 ConfigStore 落盘。 */
    fun encode(list: List<ChildProfile>): String {
        val array = JSONArray()
        list.forEach { profile ->
            array.put(
                JSONObject()
                    .put("id", profile.id)
                    .put("name", profile.name)
                    .put("grade", profile.grade)
            )
        }
        return array.toString()
    }

    /** 反序列化；格式损坏时返回空表，退回内置示例即可，不影响锁屏。 */
    fun decode(raw: String?): List<ChildProfile> {
        if (raw.isNullOrEmpty()) return emptyList()
        return runCatching {
            val array = JSONArray(raw)
            (0 until array.length()).mapNotNull { index ->
                val obj = array.optJSONObject(index) ?: return@mapNotNull null
                val id = obj.optString("id")
                if (id.isEmpty()) null else ChildProfile(
                    id = id,
                    name = obj.optString("name").ifEmpty { "孩子" },
                    grade = obj.optInt("grade")
                )
            }
        }.getOrDefault(emptyList())
    }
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
    PARENT_PAUSED,

    /**
     * 静默期：当前不在家长设定的答题时段内。
     *
     * 与 PAUSED 的区别是「不存在这件事」——不锁屏、不拦应用、不显示倒计时挂件，
     * 孩子按 HOME 也不会被抢回前台，整机跟没装这个应用一样。
     */
    QUIET;

    /** 需要拦着孩子（抢前台、吞返回键、钉住任务）。 */
    val enforcesLock: Boolean
        get() = this != UNLOCKED && this != QUIET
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
