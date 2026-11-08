import Foundation

enum Format {
    /// 年级全链路统一：0 幼儿，1-6 小学，7 初一，8 初二，9 初三。
    static func gradeLabel(_ grade: Int) -> String {
        switch grade {
        case 0: return "幼儿"
        case 1: return "一年级"
        case 2: return "二年级"
        case 3: return "三年级"
        case 4: return "四年级"
        case 5: return "五年级"
        case 6: return "六年级"
        case 7: return "初一"
        case 8: return "初二"
        case 9: return "初三"
        default: return "年级 \(grade)"
        }
    }

    static let gradeOptions: [(value: Int, label: String)] = (0...9).map { (value: $0, label: gradeLabel($0)) }

    static func subjectName(_ key: String) -> String {
        switch key {
        case "math": return "数学"
        case "pinyin": return "拼音"
        case "english": return "英语"
        case "poetry": return "古诗"
        case "chinese": return "语文"
        case "physics": return "物理"
        case "ethics": return "道德与法治"
        case "history": return "历史"
        case "geography": return "地理"
        case "biology": return "生物"
        default: return key
        }
    }

    /// 设备阶段文案：与服务端 phase 取值一致。
    static func phase(_ phase: String, online: Bool) -> (text: String, tone: Tone) {
        guard online else { return ("离线", .muted) }
        switch phase {
        case "locked": return ("已锁定", .danger)
        case "quiz": return ("答题解锁中", .warning)
        case "unlocked": return ("已解锁", .success)
        case "paused": return ("家长暂停", .warning)
        case "today_end": return ("今日额度用完", .muted)
        default: return ("待机", .muted)
        }
    }

    static func duration(_ seconds: Int) -> String {
        guard seconds > 0 else { return "0 分钟" }
        if seconds < 60 { return "\(seconds) 秒" }
        let minutes = seconds / 60
        if minutes < 60 { return "\(minutes) 分钟" }
        let hours = minutes / 60
        let rest = minutes % 60
        return rest == 0 ? "\(hours) 小时" : "\(hours) 小时 \(rest) 分"
    }

    private static let isoFormatter: ISO8601DateFormatter = {
        let formatter = ISO8601DateFormatter()
        formatter.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
        return formatter
    }()

    private static let isoFormatterLoose: ISO8601DateFormatter = {
        let formatter = ISO8601DateFormatter()
        formatter.formatOptions = [.withInternetDateTime]
        return formatter
    }()

    static func date(_ raw: String?) -> Date? {
        guard let raw, !raw.isEmpty else { return nil }
        if let date = isoFormatter.date(from: raw) { return date }
        return isoFormatterLoose.date(from: raw)
    }

    static func relative(_ raw: String?) -> String {
        guard let date = date(raw) else { return "—" }
        let seconds = Int(Date().timeIntervalSince(date))
        if seconds < 60 { return "刚刚" }
        if seconds < 3600 { return "\(seconds / 60) 分钟前" }
        if seconds < 86_400 { return "\(seconds / 3600) 小时前" }
        return "\(seconds / 86_400) 天前"
    }

    static func dateLabel(_ raw: String?) -> String {
        guard let date = date(raw) else { return "—" }
        let formatter = DateFormatter()
        formatter.locale = Locale(identifier: "zh_CN")
        formatter.dateFormat = "M月d日 HH:mm"
        return formatter.string(from: date)
    }

    static func shortDay(_ raw: String) -> String {
        // usage 的 date 形如 2026-11-08
        let parts = raw.split(separator: "-")
        guard parts.count == 3 else { return raw }
        return "\(parts[1])/\(parts[2])"
    }
}

enum Tone {
    case success, warning, danger, muted, info
}
