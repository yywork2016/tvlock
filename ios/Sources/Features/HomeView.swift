import SwiftUI

struct HomeView: View {
    @EnvironmentObject private var app: AppState
    @State private var report: TodayReport?

    var body: some View {
        NavigationStack {
            ZStack {
                Palette.background.ignoresSafeArea()

                ScrollView {
                    VStack(spacing: 16) {
                        summaryCard

                        if app.devices.isEmpty {
                            emptyCard
                        } else {
                            ForEach(app.devices) { item in
                                NavigationLink {
                                    DeviceDetailView(deviceID: item.device.id)
                                } label: {
                                    DeviceCard(item: item)
                                }
                                .buttonStyle(.plain)
                            }
                        }
                    }
                    .padding(16)
                }
                .refreshable { await reload() }
            }
            .navigationTitle("首页")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) {
                    Button {
                        Task { await reload() }
                    } label: {
                        Image(systemName: "arrow.clockwise")
                    }
                }
            }
            .task { await reload() }
        }
    }

    private func reload() async {
        await app.reloadDevices()
        await app.load {
            let value: TodayReport = try await app.api.send("/v1/reports/today")
            report = value
        }
    }

    private var summaryCard: some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack {
                VStack(alignment: .leading, spacing: 4) {
                    Text(app.family?.name ?? "我的家")
                        .font(.system(size: 18, weight: .bold))
                        .foregroundStyle(Palette.ink)
                    Text("\(app.children.count) 个孩子 · \(app.devices.count) 台电视")
                        .font(.system(size: 12))
                        .foregroundStyle(Palette.secondaryInk)
                }
                Spacer()
                Tag(text: "自用版", tone: .info)
            }

            HStack(spacing: 0) {
                metric(title: "今日答题", value: "\(report?.answerCount ?? 0)", unit: "题")
                divider
                metric(title: "正确率", value: String(format: "%.0f", report?.correctRate ?? 0), unit: "%")
                divider
                metric(title: "观看时长", value: "\((report?.watchedSeconds ?? 0) / 60)", unit: "分钟")
            }
        }
        .card()
    }

    private func metric(title: String, value: String, unit: String) -> some View {
        VStack(spacing: 6) {
            HStack(alignment: .firstTextBaseline, spacing: 2) {
                Text(value)
                    .font(.system(size: 22, weight: .bold, design: .rounded))
                    .foregroundStyle(Palette.ink)
                Text(unit)
                    .font(.system(size: 11))
                    .foregroundStyle(Palette.secondaryInk)
            }
            Text(title)
                .font(.system(size: 12))
                .foregroundStyle(Palette.secondaryInk)
        }
        .frame(maxWidth: .infinity)
    }

    private var divider: some View {
        Rectangle()
            .fill(Palette.line)
            .frame(width: 1, height: 32)
    }

    private var emptyCard: some View {
        VStack(spacing: 12) {
            Image(systemName: "tv.slash")
                .font(.system(size: 32))
                .foregroundStyle(Palette.secondaryInk)
            Text("还没有绑定电视")
                .font(.system(size: 15, weight: .semibold))
                .foregroundStyle(Palette.ink)
            Text("在「我的」里用电视上显示的配对码完成绑定，或确认当前「家长标识」与电视绑定时的家庭一致。")
                .font(.system(size: 12))
                .foregroundStyle(Palette.secondaryInk)
                .multilineTextAlignment(.center)
        }
        .frame(maxWidth: .infinity)
        .padding(.vertical, 28)
        .card()
    }
}

/// 首页设备卡片：状态、剩余时间 + 四个最常用的远程操作。
struct DeviceCard: View {
    @EnvironmentObject private var app: AppState
    let item: DeviceItem

    private var phase: (text: String, tone: Tone) {
        Format.phase(item.state?.phase ?? "", online: item.online)
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack(alignment: .top) {
                VStack(alignment: .leading, spacing: 5) {
                    HStack(spacing: 6) {
                        Circle()
                            .fill(item.online ? Palette.success : Palette.secondaryInk.opacity(0.5))
                            .frame(width: 7, height: 7)
                        Text(item.device.name ?? "客厅电视")
                            .font(.system(size: 16, weight: .semibold))
                            .foregroundStyle(Palette.ink)
                    }
                    Text([item.device.brand, item.device.model].compactMap { $0 }.joined(separator: " "))
                        .font(.system(size: 11))
                        .foregroundStyle(Palette.secondaryInk)
                }
                Spacer()
                Tag(text: phase.text, tone: phase.tone, filled: true)
            }

            HStack(spacing: 18) {
                stat(title: "剩余时间", value: Format.duration(item.state?.remainingSeconds ?? 0))
                stat(title: "今日已看", value: Format.duration(item.state?.dailyUsedSeconds ?? 0))
                stat(title: "最后心跳", value: Format.relative(item.device.lastSeenAt))
            }

            // 答题时段：家长一眼能看出这台电视现在是「要求答题」还是「静默」。
            if let config = item.config, config.scheduleOn {
                let window = config.scheduleWindow
                let text = LockSchedule.detailText(start: window.start, end: window.end)
                HStack(spacing: 5) {
                    Image(systemName: config.scheduleActiveNow ? "lock.shield" : "moon.zzz")
                        .font(.system(size: 11))
                    Text(config.scheduleActiveNow ? "\(text) 答题解锁生效中" : "现在静默 · 答题时段 \(text)")
                        .font(.system(size: 11))
                }
                .foregroundStyle(config.scheduleActiveNow ? Palette.warning : Palette.secondaryInk)
            }

            HStack(spacing: 8) {
                Menu {
                    ForEach([10, 20, 30], id: \.self) { minutes in
                        Button("\(minutes) 分钟") {
                            Task {
                                await app.sendCommand(deviceID: item.device.id,
                                                      type: "temp_unlock",
                                                      payload: ["minutes": "\(minutes)"])
                            }
                        }
                    }
                } label: {
                    quickLabel("临时解锁", systemImage: "clock.badge.checkmark", prominent: true)
                }

                Button {
                    Task { await app.sendCommand(deviceID: item.device.id, type: "lock") }
                } label: {
                    quickLabel("立即锁定", systemImage: "lock.fill")
                }

                Button {
                    Task { await app.sendCommand(deviceID: item.device.id, type: "verify") }
                } label: {
                    quickLabel("出题验证", systemImage: "questionmark.circle")
                }
            }
        }
        .card()
    }

    private func stat(title: String, value: String) -> some View {
        VStack(alignment: .leading, spacing: 3) {
            Text(title)
                .font(.system(size: 11))
                .foregroundStyle(Palette.secondaryInk)
            Text(value)
                .font(.system(size: 13, weight: .semibold))
                .foregroundStyle(Palette.ink)
        }
    }

    private func quickLabel(_ title: String, systemImage: String, prominent: Bool = false) -> some View {
        HStack(spacing: 5) {
            Image(systemName: systemImage).font(.system(size: 12, weight: .semibold))
            Text(title).font(.system(size: 13, weight: .semibold))
        }
        .frame(maxWidth: .infinity)
        .padding(.vertical, 9)
        .foregroundStyle(prominent ? Color.white : Palette.accent)
        .background(
            RoundedRectangle(cornerRadius: 10, style: .continuous)
                .fill(prominent ? Palette.accent : Palette.accent.opacity(0.10))
        )
    }
}
