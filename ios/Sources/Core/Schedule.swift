import Foundation

/// 答题解锁时段。
///
/// 只有落在时段内，电视才要求答题解锁（锁屏 / 拦应用 / 倒计时挂件）；时段外整机静默，
/// 孩子直接看电视。手机端只负责读写这三个字段，真正的执行在电视上。
///
/// 口径与服务端 `store/schedule.go`、TV 端 `core/LockSchedule.kt` 完全一致：
/// - 起止相同 = 全天生效；
/// - 起 < 止 = 普通区间 `[start, end)`；
/// - 起 > 止 = 跨零点，如 22:00–06:00；
/// - 结束时刻本身不算在内（20:00 整点即退出时段）。
/// 时间统一按 Asia/Shanghai 计算，避免手机时区不同导致「现在是否生效」的判断和电视不一致。
enum LockSchedule {
    static let defaultStart = "17:00"
    static let defaultEnd = "20:00"

    static let zone: TimeZone = TimeZone(identifier: "Asia/Shanghai") ?? TimeZone.current

    /// 解析 "HH:MM"（24 小时制）为「一天中的第几分钟」；非法返回 nil。
    static func parse(_ clock: String) -> Int? {
        let text = clock.trimmingCharacters(in: .whitespaces)
        guard text.count == 5 else { return nil }
        let parts = text.split(separator: ":", omittingEmptySubsequences: false)
        guard parts.count == 2, parts[0].count == 2, parts[1].count == 2,
              let hour = Int(parts[0]), let minute = Int(parts[1]),
              (0...23).contains(hour), (0...59).contains(minute) else { return nil }
        return hour * 60 + minute
    }

    /// 把分钟数格式化成 "HH:MM"，越界值夹到 0…1439。
    static func clock(_ minute: Int) -> String {
        let clamped = min(max(minute, 0), 23 * 60 + 59)
        return String(format: "%02d:%02d", clamped / 60, clamped % 60)
    }

    /// 兜底非法值：解析不出来的起止时间回落到默认时段，和服务端 NormalizeSchedule 一致。
    static func normalized(start: String, end: String) -> (start: String, end: String) {
        (parse(start) == nil ? defaultStart : start,
         parse(end) == nil ? defaultEnd : end)
    }

    /// 某个时刻是当天第几分钟（按 Asia/Shanghai）。
    static func minuteOfDay(_ date: Date = Date()) -> Int {
        var calendar = Calendar(identifier: .gregorian)
        calendar.timeZone = zone
        let parts = calendar.dateComponents([.hour, .minute], from: date)
        return (parts.hour ?? 0) * 60 + (parts.minute ?? 0)
    }

    static func contains(start: String, end: String, at date: Date = Date()) -> Bool {
        contains(start: start, end: end, minuteOfDay: minuteOfDay(date))
    }

    static func contains(start: String, end: String, minuteOfDay now: Int) -> Bool {
        let from = parse(start) ?? 17 * 60
        let to = parse(end) ?? 20 * 60
        if from == to { return true }
        if from < to { return now >= from && now < to }
        return now >= from || now < to
    }

    /// 起止相同＝全天生效。
    static func isAllDay(start: String, end: String) -> Bool {
        guard let from = parse(start) else { return false }
        return from == parse(end)
    }

    /// 起 > 止＝跨零点。
    static func crossesMidnight(start: String, end: String) -> Bool {
        guard let from = parse(start), let to = parse(end) else { return false }
        return from > to
    }

    /// 「每天 17:00–20:00」这类给人看的描述。
    static func detailText(start: String, end: String) -> String {
        let window = normalized(start: start, end: end)
        if isAllDay(start: window.start, end: window.end) { return "每天 24 小时" }
        if crossesMidnight(start: window.start, end: window.end) {
            return "每天 \(window.start)–次日 \(window.end)"
        }
        return "每天 \(window.start)–\(window.end)"
    }

    // MARK: - 编辑面板用的 Date ⇄ HH:MM

    /// 把 "HH:MM" 变成一个 Date（同一天、同一时区），供 DatePicker 绑定。
    static func date(from clock: String, base: Date = Date()) -> Date {
        var calendar = Calendar(identifier: .gregorian)
        calendar.timeZone = zone
        let minute = parse(clock) ?? 0
        var components = calendar.dateComponents([.year, .month, .day], from: base)
        components.hour = minute / 60
        components.minute = minute % 60
        components.second = 0
        return calendar.date(from: components) ?? base
    }

    /// DatePicker 选完的 Date 折回 "HH:MM"。
    static func clock(from date: Date) -> String {
        clock(minuteOfDay(date))
    }
}
