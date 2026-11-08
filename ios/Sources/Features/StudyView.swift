import SwiftUI

struct StudyView: View {
    @EnvironmentObject private var app: AppState

    @State private var selectedChildID: String = ""
    @State private var payload: StudyViewPayload?

    var body: some View {
        NavigationStack {
            ZStack {
                Palette.background.ignoresSafeArea()

                ScrollView {
                    VStack(spacing: 16) {
                        if app.children.count > 1 {
                            childPicker
                        }

                        if let today = payload?.today {
                            if today.enabled {
                                progressCard(today)
                                if let task = today.currentTask {
                                    taskCard(task)
                                }
                                statusCard(today)
                            } else {
                                disabledCard
                            }
                        } else {
                            ProgressView().padding(.top, 60)
                        }
                    }
                    .padding(16)
                }
                .refreshable { await reload() }
            }
            .navigationTitle("学习计划")
            .navigationBarTitleDisplayMode(.inline)
            .task {
                if selectedChildID.isEmpty { selectedChildID = app.children.first?.id ?? "" }
                await reload()
            }
            .onChange(of: selectedChildID) { _ in
                Task { await reload() }
            }
        }
    }

    private var childPicker: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: 8) {
                ForEach(app.children) { child in
                    Button {
                        selectedChildID = child.id
                    } label: {
                        HStack(spacing: 6) {
                            Text(child.name).font(.system(size: 14, weight: .semibold))
                            Text(Format.gradeLabel(child.grade))
                                .font(.system(size: 11))
                        }
                        .padding(.horizontal, 14)
                        .padding(.vertical, 8)
                        .foregroundStyle(selectedChildID == child.id ? Color.white : Palette.ink)
                        .background(
                            Capsule().fill(selectedChildID == child.id ? Palette.accent : Palette.card)
                        )
                        .overlay(Capsule().stroke(Palette.line, lineWidth: selectedChildID == child.id ? 0 : 0.8))
                    }
                    .buttonStyle(.plain)
                }
            }
            .padding(.horizontal, 2)
        }
    }

    private func progressCard(_ today: StudyToday) -> some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack {
                Text("今日进度")
                    .font(.system(size: 15, weight: .semibold))
                Spacer()
                Tag(text: today.date, tone: .muted)
            }

            HStack(spacing: 0) {
                metric("\(today.day.groupsDone)/\(max(today.day.groupsTarget, 1))", "过关组数")
                metric("\(today.day.questionsCorrect)/\(max(today.day.questionsAnswered, 1))", "答对/作答")
                metric("\(today.day.rewardMinutes)", "已得分钟")
            }

            ProgressView(value: ratio(today))
                .tint(Palette.accent)
        }
        .card()
    }

    private func ratio(_ today: StudyToday) -> Double {
        let target = max(today.day.groupsTarget, 1)
        return min(Double(today.day.groupsDone) / Double(target), 1)
    }

    private func taskCard(_ task: StudyTask) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack {
                Text("第 \(task.seq) 组")
                    .font(.system(size: 15, weight: .semibold))
                Spacer()
                Tag(text: task.status == "passed" ? "已过关" : "进行中",
                    tone: task.status == "passed" ? .success : .warning,
                    filled: true)
            }

            InfoRow(key: "本组题量", value: "\(task.size) 题")
            InfoRow(key: "过关要求", value: "答对 \(task.requiredCorrect) 题")
            InfoRow(key: "已作答", value: "\(task.answered) 题（对 \(task.correct)）")
            InfoRow(key: "过关奖励", value: "\(task.rewardMinutes) 分钟")
        }
        .card()
    }

    private func statusCard(_ today: StudyToday) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            Text("今日状态")
                .font(.system(size: 15, weight: .semibold))

            InfoRow(key: "剩余组数", value: "\(today.groupsRemaining) 组")
            InfoRow(key: "待复习", value: "\(today.reviewDue) 题")
            InfoRow(key: "加练池", value: today.practicePending > 0 ? "\(today.practicePending) 题待清" : "已清空")
            if today.practiceGate {
                Text("加练池未清空，电视不会开新组、也不发奖励。这是学习计划的「欠账先还」规则。")
                    .font(.system(size: 12))
                    .foregroundStyle(Palette.warning)
            }
            if today.rewardReady {
                HStack(spacing: 6) {
                    Image(systemName: "gift.fill").foregroundStyle(Palette.success)
                    Text("可领奖励 \(today.rewardMinutes) 分钟，电视端会提示孩子领取")
                        .font(.system(size: 12))
                        .foregroundStyle(Palette.ink)
                }
            }
            if today.dailyLimitHit {
                Text("今日总时长已用完，需要明天继续。")
                    .font(.system(size: 12))
                    .foregroundStyle(Palette.secondaryInk)
            }
        }
        .card()
    }

    private var disabledCard: some View {
        VStack(spacing: 10) {
            Image(systemName: "checklist.unchecked")
                .font(.system(size: 30))
                .foregroundStyle(Palette.secondaryInk)
            Text("学习计划未启用")
                .font(.system(size: 15, weight: .semibold))
            Text("这套计划默认关闭。在运营后台或小程序的「内容 → 学习计划」里打开后，这里会显示每日组数、加练池与复习排期。")
                .font(.system(size: 12))
                .foregroundStyle(Palette.secondaryInk)
                .multilineTextAlignment(.center)
        }
        .frame(maxWidth: .infinity)
        .padding(.vertical, 26)
        .card()
    }

    private func metric(_ value: String, _ title: String) -> some View {
        VStack(spacing: 5) {
            Text(value)
                .font(.system(size: 18, weight: .bold, design: .rounded))
                .foregroundStyle(Palette.ink)
            Text(title)
                .font(.system(size: 11))
                .foregroundStyle(Palette.secondaryInk)
        }
        .frame(maxWidth: .infinity)
    }

    private func reload() async {
        guard !selectedChildID.isEmpty else { return }
        await app.load {
            let value: StudyViewPayload = try await app.api.send("/v1/study/today",
                                                                query: ["child_id": selectedChildID])
            payload = value
        }
    }
}
