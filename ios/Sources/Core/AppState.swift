import Foundation
import SwiftUI

/// 全局状态：服务地址、登录态、家庭/孩子/设备缓存。
/// 自用场景不引第三方状态库，一个 @MainActor 的 ObservableObject 足够。
@MainActor
final class AppState: ObservableObject {
    // 线上测试服务器；换成自己服务器的地址或域名即可。
    static let defaultServer = "http://127.0.0.1:8080"
    // 这台小米电视当前绑定的家长身份（dev-login 的 openid）。
    // 换成别的 openid 会登录到另一个家庭，看不到这台电视。
    static let defaultOpenID = "wxdev_e2e_tvlock_01"

    @Published var serverAddress: String {
        didSet { defaults.set(serverAddress, forKey: Keys.server) }
    }
    @Published var openid: String {
        didSet { defaults.set(openid, forKey: Keys.openid) }
    }
    @Published var nickname: String {
        didSet { defaults.set(nickname, forKey: Keys.nickname) }
    }
    @Published private(set) var token: String? {
        didSet { defaults.set(token, forKey: Keys.token) }
    }
    @Published private(set) var family: Family?
    @Published private(set) var children: [Child] = []
    @Published private(set) var devices: [DeviceItem] = []

    @Published var isBusy = false
    @Published var errorMessage: String?
    @Published var toast: String?

    private let defaults = UserDefaults.standard

    private enum Keys {
        static let server = "kl.server"
        static let openid = "kl.openid"
        static let nickname = "kl.nickname"
        static let token = "kl.token"
    }

    init() {
        serverAddress = defaults.string(forKey: Keys.server) ?? Self.defaultServer
        openid = defaults.string(forKey: Keys.openid) ?? Self.defaultOpenID
        nickname = defaults.string(forKey: Keys.nickname) ?? "家长"
        token = defaults.string(forKey: Keys.token)
    }

    var isLoggedIn: Bool { token?.isEmpty == false }

    var baseURL: URL? { normalizeBaseURL(serverAddress) }

    var api: API {
        API(baseURL: baseURL ?? URL(string: "http://127.0.0.1")!, token: token)
    }

    // MARK: - 登录

    func login() async {
        guard let _ = baseURL else {
            errorMessage = "服务地址不合法，示例：http://127.0.0.1:8080"
            return
        }
        await load {
            let result: LoginResult = try await self.api.send(
                "/v1/auth/dev-login",
                method: "POST",
                body: AnyEncodable(LoginBody(openid: self.openid, nickname: self.nickname))
            )
            self.token = result.accessToken
            self.family = result.family
            self.children = result.children
            await self.reloadDevices()
        }
    }

    func logout() {
        token = nil
        family = nil
        children = []
        devices = []
        defaults.removeObject(forKey: Keys.token)
    }

    // MARK: - 拉取

    func refresh() async {
        guard isLoggedIn else { return }
        await load {
            if let payload: FamilyPayload = try? await self.api.send("/v1/family") {
                self.family = payload.family
                self.children = payload.children
            }
            await self.reloadDevices()
        }
    }

    /// 只刷设备列表，供下拉刷新与指令回执后调用。
    func reloadDevices() async {
        do {
            let payload: DeviceListPayload = try await api.send("/v1/devices")
            devices = payload.items
        } catch {
            handle(error)
        }
    }

    func device(_ id: String) -> DeviceItem? {
        devices.first { $0.device.id == id }
    }

    // MARK: - 写操作

    @discardableResult
    func sendCommand(deviceID: String, type: String, payload: [String: String] = [:]) async -> Bool {
        var success = false
        await load {
            try await self.api.sendIgnoringData(
                "/v1/devices/\(deviceID)/commands",
                method: "POST",
                body: AnyEncodable(CommandBody(type: type,
                                               payload: payload,
                                               clientRequestID: UUID().uuidString))
            )
            success = true
        }
        if success {
            toast = "指令已下发，等待电视回执"
            // 指令是异步的，稍等一下再刷新状态，避免立刻刷新拿到旧状态。
            try? await Task.sleep(nanoseconds: 900_000_000)
            await reloadDevices()
        }
        return success
    }

    /// 保存「答题解锁时段」。
    ///
    /// 只提交这三个字段，服务端按部分更新处理，其它规则保持不动。带上 `expectedVersion`
    /// 走乐观锁：另一位家长刚改过配置时会拿到冲突，这里明确提示刷新重试，不能假装保存成功。
    @discardableResult
    func updateSchedule(deviceID: String,
                        enabled: Bool,
                        start: String,
                        end: String,
                        expectedVersion: Int?) async -> Bool {
        var success = false
        await load {
            do {
                try await self.api.sendIgnoringData(
                    "/v1/devices/\(deviceID)/config",
                    method: "PUT",
                    body: AnyEncodable(DeviceConfigScheduleBody(scheduleEnabled: enabled,
                                                                scheduleStart: start,
                                                                scheduleEnd: end,
                                                                expectedVersion: expectedVersion))
                )
                success = true
            } catch let apiError as APIError {
                // 40901 = 配置版本冲突（另一位家长刚改过）。别吞掉，明确提示刷新。
                if case let .server(code, _) = apiError, code == 40901 {
                    self.errorMessage = "配置刚被其他家长改过，请下拉刷新后再保存"
                } else {
                    throw apiError
                }
            }
            if success { await self.reloadDevices() }
        }
        if success {
            toast = enabled ? "已保存：\(start)–\(end) 答题解锁" : "已关闭答题时段，恢复全天管控"
        }
        return success
    }

    func patchDevice(deviceID: String, name: String?, note: String?) async -> Bool {
        var success = false
        await load {
            try await self.api.sendIgnoringData(
                "/v1/devices/\(deviceID)",
                method: "PATCH",
                body: AnyEncodable(DevicePatchBody(name: name, note: note))
            )
            success = true
            await self.reloadDevices()
        }
        if success { toast = "已保存设备信息" }
        return success
    }

    func updateFamilyName(_ name: String) async {
        await load {
            try await self.api.sendIgnoringData(
                "/v1/family",
                method: "PUT",
                body: AnyEncodable(FamilyBody(name: name))
            )
            self.family = Family(id: self.family?.id ?? "", name: name)
        }
    }

    /// 供「我的」页在拿到 /v1/family 后统一回写。
    func applyFamily(_ payload: FamilyPayload) {
        family = payload.family
        children = payload.children
    }

    func reloadChildren() async {
        await load {
            let payload: ChildrenPayload = try await self.api.send("/v1/children")
            self.children = payload.items
        }
    }

    // MARK: - 统一错误处理

    /// 把「必须成功」的异步操作包起来：失败时统一弹错，401 直接退登录。
    func load(_ operation: () async throws -> Void) async {
        isBusy = true
        defer { isBusy = false }
        do {
            try await operation()
        } catch {
            handle(error)
        }
    }

    func handle(_ error: Error) {
        if let apiError = error as? APIError {
            if apiError == .unauthorized {
                logout()
                errorMessage = "登录已过期，请重新点「进入」"
                return
            }
            errorMessage = apiError.errorDescription
        } else {
            errorMessage = error.localizedDescription
        }
    }
}
