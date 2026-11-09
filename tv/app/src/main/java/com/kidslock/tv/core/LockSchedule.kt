package com.kidslock.tv.core

import java.util.Calendar
import java.util.TimeZone

/**
 * 答题解锁时段。
 *
 * 只有落在时段内的时刻，电视才要求答题解锁（锁屏 / 拦应用 / 倒计时挂件）；
 * 时段外整机静默：不锁屏、不拦应用、不显示挂件，孩子直接看电视。
 *
 * 时间用 "HH:MM"（24 小时制）存，按 [ZONE] 计算，跟服务端 store/schedule.go 同一口径：
 * - 起止相同 = 全天生效；
 * - 起 < 止 = 普通区间 [start, end)；
 * - 起 > 止 = 跨零点，如 22:00–06:00。
 * 结束时刻本身不算在内（20:00 整点即退出时段），避免家长把结束时间设成整点时多锁一分钟。
 */
data class LockSchedule(
    val enabled: Boolean,
    val start: String,
    val end: String
) {

    val startMinute: Int? get() = parseClock(start)

    val endMinute: Int? get() = parseClock(end)

    /** 是否落在时段内；关闭时段功能时永远返回 true（保持原来的全天锁屏行为）。 */
    fun contains(epochMillis: Long): Boolean {
        if (!enabled) return true
        val from = startMinute ?: return true
        val to = endMinute ?: return true
        val now = minuteOfDay(epochMillis)
        return when {
            from == to -> true
            from < to -> now >= from && now < to
            else -> now >= from || now < to
        }
    }

    /** 供界面显示，如「17:00–20:00」。 */
    fun text(): String = "$start–$end"

    /**
     * 下一个「时段开始」的墙钟时刻（毫秒），用于排边界闹钟。
     *
     * 时段功能关闭（全天生效）时没有边界，返回 null。
     * 当前已过今天的开始时刻就顺延到明天——静默期每天都会用到这条。
     */
    fun nextStartAt(nowMillis: Long): Long? {
        if (!enabled) return null
        val from = startMinute ?: return null
        val calendar = Calendar.getInstance(ZONE).apply {
            timeInMillis = nowMillis
            set(Calendar.HOUR_OF_DAY, from / 60)
            set(Calendar.MINUTE, from % 60)
            set(Calendar.SECOND, 0)
            set(Calendar.MILLISECOND, 0)
        }
        if (calendar.timeInMillis <= nowMillis) {
            calendar.add(Calendar.DAY_OF_MONTH, 1)
        }
        return calendar.timeInMillis
    }

    companion object {
        const val DEFAULT_START = "17:00"
        const val DEFAULT_END = "20:00"

        private val ZONE: TimeZone = TimeZone.getTimeZone("Asia/Shanghai")

        /** 解析 "HH:MM"；非法返回 null。 */
        fun parseClock(value: String): Int? {
            val text = value.trim()
            if (text.length != 5 || text[2] != ':') return null
            val hour = text.substring(0, 2).toIntOrNull() ?: return null
            val minute = text.substring(3, 5).toIntOrNull() ?: return null
            if (hour !in 0..23 || minute !in 0..59) return null
            return hour * 60 + minute
        }

        /** 把墙钟时间换算成「当天第几分钟」（按 Asia/Shanghai）。 */
        fun minuteOfDay(epochMillis: Long): Int {
            val calendar = Calendar.getInstance(ZONE).apply { timeInMillis = epochMillis }
            return calendar.get(Calendar.HOUR_OF_DAY) * 60 + calendar.get(Calendar.MINUTE)
        }
    }
}
