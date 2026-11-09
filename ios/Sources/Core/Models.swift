import Foundation

// MARK: - 身份

struct User: Decodable, Identifiable {
    let id: String
    var nickname: String?
}

struct Family: Decodable, Identifiable, Equatable {
    let id: String
    var name: String
}

struct Child: Decodable, Identifiable, Equatable {
    let id: String
    var name: String
    var grade: Int
}

struct LoginResult: Decodable {
    let accessToken: String
    let user: User
    let family: Family
    let children: [Child]
    let isNew: Bool?
}

struct FamilyPayload: Decodable {
    let family: Family
    let children: [Child]
}

struct ChildrenPayload: Decodable {
    let items: [Child]
}

// MARK: - 设备

struct Device: Decodable, Identifiable {
    let id: String
    var name: String?
    var clientId: String
    var defaultChildId: String?
    var model: String?
    var brand: String?
    var androidVersion: String?
    var sdkInt: Int?
    var appVersion: String?
    var status: String
    var lastSeenAt: String?
    var createdAt: String
}

struct DeviceState: Decodable {
    var phase: String
    var childId: String?
    var remainingSeconds: Int
    var dailyUsedSeconds: Int
    var updatedAt: String?
}

struct DeviceConfig: Decodable {
    var unlockMinutes: Int
    var dailyLimitMinutes: Int
    var subjects: [String]
    var requiredCorrect: Int
    var groupSize: Int
    var passRatio: Double
    var questionGroupId: String
    var version: Int
    // 答题解锁时段；老服务端没下发时为 nil，按「未启用」处理。
    var scheduleEnabled: Bool?
    var scheduleStart: String?
    var scheduleEnd: String?
}

extension DeviceConfig {
    /// 时段开关。nil（老服务端）＝未启用＝全天要求答题，保持原来的行为。
    var scheduleOn: Bool { scheduleEnabled ?? false }

    /// 起止时间，非法值回落到 17:00–20:00，和服务端同一口径。
    var scheduleWindow: (start: String, end: String) {
        LockSchedule.normalized(start: scheduleStart ?? LockSchedule.defaultStart,
                                end: scheduleEnd ?? LockSchedule.defaultEnd)
    }

    /// 此刻是否落在时段内（未启用时恒为 true：全天受控）。
    var scheduleActiveNow: Bool {
        guard scheduleOn else { return true }
        let window = scheduleWindow
        return LockSchedule.contains(start: window.start, end: window.end)
    }
}

/// 电视端随心跳上报的管控能力快照，键名与 TV 端 DeviceHealth.kt 一致。
struct DeviceHealth: Decodable {
    var reportedAt: String?
    var appVersion: String?
    var androidVersion: String?
    var sdkInt: Int?
    var permissions: [String: Bool]
}

struct DeviceProfile: Decodable {
    var note: String?
    var healthAt: String?
    var health: DeviceHealth?
    var healthStale: Bool?
}

struct DeviceItem: Decodable, Identifiable {
    let device: Device
    var online: Bool
    var state: DeviceState?
    var config: DeviceConfig?
    var configVersion: Int?
    var profile: DeviceProfile?

    var id: String { device.id }
}

struct DeviceListPayload: Decodable {
    let items: [DeviceItem]
}

struct DeviceDetailPayload: Decodable {
    let device: Device
    var online: Bool
    var config: DeviceConfig?
    var configVersion: Int?
    var profile: DeviceProfile?
    var state: DeviceState?
    var children: [Child]?
}

struct DeviceProfilePayload: Decodable {
    var note: String?
    var healthAt: String?
    var health: DeviceHealth?
    var healthStale: Bool?
}

struct UsageDay: Decodable, Identifiable {
    var date: String
    var sessions: Int
    var watchedSeconds: Int
    var offlineSessions: Int

    var id: String { date }
    var minutes: Int { watchedSeconds / 60 }
}

struct UsagePayload: Decodable {
    let items: [UsageDay]
}

struct Command: Decodable, Identifiable {
    let id: String
    var type: String
    var status: String
    var createdAt: String
    var deliveredAt: String?
    var ackedAt: String?
    var resultJson: String?

    var resultText: String? {
        guard let resultJson, !resultJson.isEmpty, resultJson != "{}" else { return nil }
        return resultJson
    }
}

struct CommandPayload: Decodable {
    let items: [Command]
}

// MARK: - 学习计划

struct StudyDay: Decodable {
    var groupsTarget: Int
    var groupsDone: Int
    var groupsPassed: Int
    var questionsAnswered: Int
    var questionsCorrect: Int
    var rewardMinutes: Int
}

struct StudyTask: Decodable, Identifiable {
    let id: String
    var seq: Int
    var size: Int
    var requiredCorrect: Int
    var answered: Int
    var correct: Int
    var rewardMinutes: Int
    var status: String
}

/// 学习计划配置快照（服务端随今日计划一起下发，家长端只读）。
struct StudyPlanSummary: Decodable {
    var mode: String
    var dailyGroups: Int
    var groupSize: Int
    var passRatio: Double
    var practiceWrongThreshold: Int
    var practiceAddCount: Int
    var spacedRepeat: Bool
    var enforceDailyGroups: Bool
    var starRewardEnabled: Bool
    var groupRewardMinutes: Int
}

/// GET /v1/study/today 的真实结构是 { today, plan, config_version, server_time }。
struct StudyViewPayload: Decodable {
    var today: StudyToday
    var plan: StudyPlanSummary?
    var configVersion: Int?
}

struct StudyToday: Decodable {
    var date: String
    var mode: String
    var enabled: Bool
    var day: StudyDay
    var currentTask: StudyTask?
    var groupsRemaining: Int
    var practicePending: Int
    var practiceGate: Bool
    var wrongAccum: Int
    var reviewDue: Int
    var rewardReady: Bool
    var rewardMinutes: Int
    var dailyLimitHit: Bool
}

// MARK: - 错题

struct WrongQuestion: Decodable, Identifiable {
    let id: String
    var childId: String
    var questionId: String
    var wrongCount: Int
    var correctStreak: Int
    var lastWrongAt: String?
    var nextReviewAt: String?
    var status: String
    var pinned: Bool
    var stem: String
    var subject: String
    var grade: Int
    var options: [String]
    var correctIndex: Int
    var explanation: String?
    var difficulty: String?
    var childName: String?
}

struct WrongPayload: Decodable {
    let items: [WrongQuestion]
}

struct TodayReport: Decodable {
    var answerCount: Int
    var correctCount: Int
    var correctRate: Double
    var watchedSeconds: Int
    var unlockCount: Int
}

// MARK: - 版本

struct Release: Decodable {
    var version: String
    var versionCode: Int?
    var notes: String?
    var downloadUrl: String?
    var forceUpdate: Bool?
    var sha256: String?
    var publishedAt: String?
}

struct ReleaseView: Decodable {
    var version: String?
    var versionCode: Int?
    var notes: String?
    var downloadUrl: String?
    var forceUpdate: Bool?
    var updateAvailable: Bool?
    var currentVersion: String?
    var sha256: String?
    var publishedAt: String?
    var latest: Release?
}

// MARK: - PIN

struct PINStatus: Decodable {
    var enabled: Bool
    var length: Int?
    var locked: Bool?
    var remainingAttempts: Int?
}

// MARK: - 请求体

struct LoginBody: Encodable {
    let openid: String
    let nickname: String
}

struct DevicePatchBody: Encodable {
    var name: String?
    var note: String?
}

/// PUT /v1/devices/:id/config 的请求体：只带时段三个字段，其它配置保持服务端现值。
/// 服务端支持部分更新，而 `expected_version` 是乐观锁——落后就返回冲突，避免
/// 两位家长同时改配置时静默覆盖对方。
struct DeviceConfigScheduleBody: Encodable {
    let scheduleEnabled: Bool
    let scheduleStart: String
    let scheduleEnd: String
    let expectedVersion: Int?

    enum CodingKeys: String, CodingKey {
        case scheduleEnabled = "schedule_enabled"
        case scheduleStart = "schedule_start"
        case scheduleEnd = "schedule_end"
        case expectedVersion = "expected_version"
    }
}

struct CommandBody: Encodable {
    let type: String
    let payload: [String: String]
    let clientRequestID: String

    enum CodingKeys: String, CodingKey {
        case type
        case payload
        case clientRequestID = "client_request_id"
    }
}

struct WrongActionBody: Encodable {
    let action: String
}

struct FamilyBody: Encodable {
    let name: String
}

struct ChildBody: Encodable {
    let name: String
    let grade: Int
}

struct PINBody: Encodable {
    let pin: String
    let oldPIN: String?

    enum CodingKeys: String, CodingKey {
        case pin
        case oldPIN = "old_pin"
    }
}
