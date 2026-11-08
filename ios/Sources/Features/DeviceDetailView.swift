import SwiftUI
import UIKit

struct DeviceDetailView: View {
    @EnvironmentObject private var app: AppState
    @Environment(\.dismiss) private var dismiss

    let deviceID: String

    @State private var detail: DeviceDetailPayload?
    @State private var health: DeviceProfilePayload?
    @State private var usage: [UsageDay] = []
    @State private var release: ReleaseView?
    @State private var editing = false
    @State private var confirmUnbind = false

    private var device: Device? { detail?.device }
    private var online: Bool { detail?.online ?? false }

    var body: some View {
        ZStack {
            Palette.background.ignoresSafeArea()

            ScrollView {
                VStack(spacing: 16) {
                    headerCard
                    capabilityCard
                    usageCard
                    releaseCard
                    actionCard
                    dangerCard
                }
                .padding(16)
            }
            .refreshable { await reload() }
        }
        .navigationTitle(device?.name ?? "设备")
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .topBarTrailing) {
                Button("编辑") { editing = true }
            }
        }
        .sheet(isPresented: $editing) {
            DeviceEditor(device: device, note: health?.note ?? "") { name, note in
                await app.patchDevice(deviceID: deviceID, name: name, note: note)
                await reload()
            }
        }
        .confirmationDialog("解绑这台电视？", isPresented: $confirmUnbind, titleVisibility: .visible) {
            Button("解绑", role: .destructive) {
                Task {
                    await app.load {
                        try await app.api.sendIgnoringData("/v1/devices/\(deviceID)", method: "DELETE")
                    }
                    dismiss()
                }
            }
            Button("取消", role: .cancel) {}
        } message: {
            Text("解绑后电视会回到配对页，需要重新输入配对码。孩子的档案与错题不会删除。")
        }
        .task { await reload() }
    }

    // MARK: - 数据

    private func reload() async {
        await app.load {
            detail = try await app.api.send("/v1/devices/\(deviceID)")
            let healthPayload: DeviceProfilePayload? = try? await app.api.send("/v1/devices/\(deviceID)/health")
            health = healthPayload
            let usagePayload: UsagePayload = try await app.api.send("/v1/devices/\(deviceID)/usage", query: ["days": "7"])
            usage = usagePayload.items
            if let version = detail?.device.appVersion {
                let releasePayload: ReleaseView? = try? await app.api.send("/v1/app-releases/latest",
                                                                         query: ["platform": "tv", "current": version])
                release = releasePayload
            }
        }
    }

    // MARK: - 卡片

    private var headerCard: some View {
        let phase = Format.phase(detail?.state?.phase ?? "", online: online)
        return VStack(alignment: .leading, spacing: 14) {
            HStack {
                VStack(alignment: .leading, spacing: 4) {
                    Text(device?.name ?? "客厅电视")
                        .font(.system(size: 18, weight: .bold))
                        .foregroundStyle(Palette.ink)
                    Text([device?.brand, device?.model].compactMap { $0 }.joined(separator: " "))
                        .font(.system(size: 12))
                        .foregroundStyle(Palette.secondaryInk)
                }
                Spacer()
                Tag(text: phase.text, tone: phase.tone, filled: true)
            }

            HStack(spacing: 0) {
                metric("剩余", Format.duration(detail?.state?.remainingSeconds ?? 0))
                metric("今日已看", Format.duration(detail?.state?.dailyUsedSeconds ?? 0))
                metric("最后心跳", Format.relative(device?.lastSeenAt))
            }

            Divider().overlay(Palette.line)

            VStack(spacing: 8) {
                InfoRow(key: "Android", value: [device?.androidVersion, device?.sdkInt.map { "SDK \($0)" }]
                    .compactMap { $0 }.joined(separator: " · "))
                InfoRow(key: "TV 版本", value: device?.appVersion ?? "未上报")
                InfoRow(key: "客户端标识", value: shortID(device?.clientId))
                InfoRow(key: "绑定时间", value: Format.dateLabel(device?.createdAt))
                if let note = health?.note, !note.isEmpty {
                    InfoRow(key: "备注", value: note)
                }
            }
        }
        .card()
    }

    private var capabilityCard: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack {
                Text("管控能力")
                    .font(.system(size: 15, weight: .semibold))
                Spacer()
                if let at = health?.healthAt, !at.isEmpty {
                    Tag(text: health?.healthStale == true ? "状态过期" : Format.relative(at),
                        tone: health?.healthStale == true ? .warning : .muted)
                } else {
                    Tag(text: "未上报", tone: .warning)
                }
            }

            if let snapshot = health?.health {
                VStack(spacing: 10) {
                    ForEach(CapabilityCatalog.all) { capability in
                        capabilityRow(capability, granted: snapshot.permissions[capability.key] ?? false)
                    }
                }
            } else {
                Text("电视端从 0.2.0 起才会上报能力快照。升级后这里会显示每一项的真实状态。")
                    .font(.system(size: 12))
                    .foregroundStyle(Palette.secondaryInk)
            }
        }
        .card()
    }

    private func capabilityRow(_ capability: CapabilityInfo, granted: Bool) -> some View {
        HStack(alignment: .top, spacing: 10) {
            Image(systemName: granted ? "checkmark.circle.fill" : "exclamationmark.circle.fill")
                .font(.system(size: 15))
                .foregroundStyle(granted ? Palette.success : Palette.warning)
                .padding(.top, 1)

            VStack(alignment: .leading, spacing: 3) {
                Text(capability.title)
                    .font(.system(size: 13, weight: .medium))
                    .foregroundStyle(Palette.ink)
                if !granted {
                    Text(capability.hint)
                        .font(.system(size: 11))
                        .foregroundStyle(Palette.secondaryInk)
                }
            }

            Spacer(minLength: 8)

            Text(granted ? "已开启" : "未开启")
                .font(.system(size: 12, weight: .semibold))
                .foregroundStyle(granted ? Palette.success : Palette.warning)
        }
    }

    private var usageCard: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack {
                Text("近 7 天使用")
                    .font(.system(size: 15, weight: .semibold))
                Spacer()
                Text("共 \(usage.reduce(0) { $0 + $1.minutes }) 分钟")
                    .font(.system(size: 12))
                    .foregroundStyle(Palette.secondaryInk)
            }

            let maxMinutes = max(usage.map(\.minutes).max() ?? 0, 1)
            HStack(alignment: .bottom, spacing: 8) {
                ForEach(usage) { day in
                    VStack(spacing: 6) {
                        Text(day.minutes > 0 ? "\(day.minutes)" : "")
                            .font(.system(size: 10))
                            .foregroundStyle(Palette.secondaryInk)
                        RoundedRectangle(cornerRadius: 4, style: .continuous)
                            .fill(day.minutes > 0 ? Palette.accent.opacity(0.85) : Palette.line)
                            .frame(height: max(6, CGFloat(day.minutes) / CGFloat(maxMinutes) * 88))
                        Text(Format.shortDay(day.date))
                            .font(.system(size: 10))
                            .foregroundStyle(Palette.secondaryInk)
                    }
                    .frame(maxWidth: .infinity)
                }
            }
            .frame(height: 130, alignment: .bottom)
        }
        .card()
    }

    private var releaseCard: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack {
                Text("TV 客户端版本")
                    .font(.system(size: 15, weight: .semibold))
                Spacer()
                if let release {
                    if release.updateAvailable == true {
                        Tag(text: "有新版本", tone: .warning, filled: true)
                    } else {
                        Tag(text: "已是最新", tone: .success)
                    }
                } else {
                    Tag(text: "运营未发布", tone: .muted)
                }
            }

            if let release {
                InfoRow(key: "当前版本", value: release.currentVersion ?? device?.appVersion ?? "—")
                InfoRow(key: "最新版本", value: release.version ?? "—")
                if let notes = release.notes, !notes.isEmpty {
                    Text(notes)
                        .font(.system(size: 12))
                        .foregroundStyle(Palette.secondaryInk)
                }
                if let url = release.downloadUrl, !url.isEmpty {
                    Button {
                        UIPasteboard.general.string = url
                        app.toast = "下载地址已复制"
                    } label: {
                        Label("复制安装包地址", systemImage: "doc.on.doc")
                            .font(.system(size: 12, weight: .medium))
                    }
                }
            } else {
                Text("运营还没有发布 TV 客户端版本，这里只显示电视自报的版本号。")
                    .font(.system(size: 12))
                    .foregroundStyle(Palette.secondaryInk)
            }
        }
        .card()
    }

    private var actionCard: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text("远程操作")
                .font(.system(size: 15, weight: .semibold))

            LazyVGrid(columns: [GridItem(.flexible()), GridItem(.flexible())], spacing: 10) {
                ActionButton(title: "立即锁定", systemImage: "lock.fill", prominent: true, tint: Palette.danger) {
                    Task { await app.sendCommand(deviceID: deviceID, type: "lock") }
                }
                ActionButton(title: "恢复管控", systemImage: "lock.open", tint: Palette.accent) {
                    Task { await app.sendCommand(deviceID: deviceID, type: "release_parent_lock") }
                }
                ActionButton(title: "临时解锁 10 分", systemImage: "clock", tint: Palette.accent) {
                    Task {
                        await app.sendCommand(deviceID: deviceID,
                                              type: "temp_unlock",
                                              payload: ["minutes": "10"])
                    }
                }
                ActionButton(title: "提前结束", systemImage: "stop.circle", tint: Palette.warning) {
                    Task { await app.sendCommand(deviceID: deviceID, type: "end_temp_unlock") }
                }
            }

            if let children = detail?.children, !children.isEmpty {
                VStack(alignment: .leading, spacing: 8) {
                    Text("切换孩子")
                        .font(.system(size: 12, weight: .medium))
                        .foregroundStyle(Palette.secondaryInk)
                    HStack(spacing: 8) {
                        ForEach(children) { child in
                            Button {
                                Task {
                                    await app.sendCommand(deviceID: deviceID,
                                                          type: "switch_child",
                                                          payload: ["child_id": child.id])
                                }
                            } label: {
                                VStack(spacing: 3) {
                                    Text(child.name)
                                        .font(.system(size: 13, weight: .semibold))
                                    Text(Format.gradeLabel(child.grade))
                                        .font(.system(size: 10))
                                }
                                .frame(maxWidth: .infinity)
                                .padding(.vertical, 9)
                                .foregroundStyle(selectedChildID == child.id ? Color.white : Palette.accent)
                                .background(
                                    RoundedRectangle(cornerRadius: 10, style: .continuous)
                                        .fill(selectedChildID == child.id ? Palette.accent : Palette.accent.opacity(0.10))
                                )
                            }
                            .buttonStyle(.plain)
                        }
                    }
                }
            }
        }
        .card()
    }

    private var selectedChildID: String? {
        detail?.state?.childId ?? device?.defaultChildId
    }

    private var dangerCard: some View {
        VStack(alignment: .leading, spacing: 10) {
            Text("设备操作")
                .font(.system(size: 15, weight: .semibold))
            Button(role: .destructive) {
                confirmUnbind = true
            } label: {
                Label("解绑这台电视", systemImage: "minus.circle")
                    .font(.system(size: 13, weight: .medium))
            }
        }
        .card()
    }

    private func metric(_ title: String, _ value: String) -> some View {
        VStack(spacing: 4) {
            Text(value)
                .font(.system(size: 15, weight: .semibold))
                .foregroundStyle(Palette.ink)
            Text(title)
                .font(.system(size: 11))
                .foregroundStyle(Palette.secondaryInk)
        }
        .frame(maxWidth: .infinity)
    }

    private func shortID(_ value: String?) -> String {
        guard let value, !value.isEmpty else { return "—" }
        return value.count <= 14 ? value : String(value.prefix(6)) + "…" + String(value.suffix(6))
    }
}

/// 能力清单与排查提示，键名和 TV 端 DeviceHealth.kt 一一对应。
struct CapabilityInfo: Identifiable {
    let key: String
    let title: String
    let hint: String

    var id: String { key }
}

enum CapabilityCatalog {
    static let all: [CapabilityInfo] = [
        .init(key: "overlay", title: "悬浮窗权限", hint: "锁屏遮罩需要它才能盖在视频应用上层。"),
        .init(key: "accessibility", title: "无障碍服务", hint: "用于检测前台应用；被系统回收后需重新开启。"),
        .init(key: "usage_access", title: "使用情况访问", hint: "统计各应用使用时长，缺它无法统计观看时间。"),
        .init(key: "notifications", title: "通知权限", hint: "家长消息与提示通过通知展示。"),
        .init(key: "battery_optimization_exempt", title: "电池优化白名单", hint: "不加入白名单，待机后心跳会被系统掐断。"),
        .init(key: "device_admin", title: "设备管理员", hint: "部分电视（如小米）会屏蔽该能力，属系统限制。"),
        .init(key: "foreground_service", title: "前台服务", hint: "保证锁屏与心跳在后台持续运行。"),
    ]
}

/// 改名 / 备注编辑面板。
struct DeviceEditor: View {
    @Environment(\.dismiss) private var dismiss

    let device: Device?
    let note: String
    let onSave: (String?, String?) async -> Void

    @State private var name: String
    @State private var noteText: String

    init(device: Device?, note: String, onSave: @escaping (String?, String?) async -> Void) {
        self.device = device
        self.note = note
        self.onSave = onSave
        _name = State(initialValue: device?.name ?? "")
        _noteText = State(initialValue: note)
    }

    var body: some View {
        NavigationStack {
            Form {
                Section("设备名称") {
                    TextField("例如：客厅电视", text: $name)
                }
                Section("备注") {
                    TextField("例如：孩子房间，晚上 9 点后禁用", text: $noteText, axis: .vertical)
                        .lineLimit(2...4)
                }
            }
            .navigationTitle("编辑设备")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("取消") { dismiss() }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button("保存") {
                        let trimmedName = name.trimmingCharacters(in: .whitespacesAndNewlines)
                        let trimmedNote = noteText.trimmingCharacters(in: .whitespacesAndNewlines)
                        Task {
                            await onSave(trimmedName.isEmpty ? nil : trimmedName,
                                         trimmedNote == note ? nil : trimmedNote)
                            dismiss()
                        }
                    }
                }
            }
        }
    }
}
