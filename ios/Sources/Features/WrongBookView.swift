import SwiftUI

struct WrongBookView: View {
    @EnvironmentObject private var app: AppState

    @State private var selectedChildID: String = ""
    @State private var items: [WrongQuestion] = []
    @State private var showArchived = false

    var body: some View {
        NavigationStack {
            ZStack {
                Palette.background.ignoresSafeArea()

                ScrollView {
                    VStack(spacing: 12) {
                        filterBar

                        if items.isEmpty {
                            emptyCard
                        } else {
                            ForEach(items) { item in
                                WrongRow(item: item) { action in
                                    await act(item, action: action)
                                }
                            }
                        }
                    }
                    .padding(16)
                }
                .refreshable { await reload() }
            }
            .navigationTitle("错题本")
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

    private var filterBar: some View {
        HStack(spacing: 10) {
            if app.children.count > 1 {
                Menu {
                    Button("全部孩子") { selectedChildID = "" }
                    ForEach(app.children) { child in
                        Button(child.name) { selectedChildID = child.id }
                    }
                } label: {
                    chip(title: childLabel, systemImage: "person")
                }
            }

            Button {
                showArchived.toggle()
                Task { await reload() }
            } label: {
                chip(title: showArchived ? "含已归档" : "仅未归档", systemImage: showArchived ? "eye" : "eye.slash")
            }

            Spacer()

            Text("\(items.count) 题")
                .font(.system(size: 12))
                .foregroundStyle(Palette.secondaryInk)
        }
    }

    private var childLabel: String {
        app.children.first { $0.id == selectedChildID }?.name ?? "全部孩子"
    }

    private func chip(title: String, systemImage: String) -> some View {
        HStack(spacing: 5) {
            Image(systemName: systemImage).font(.system(size: 11, weight: .semibold))
            Text(title).font(.system(size: 12, weight: .medium))
        }
        .padding(.horizontal, 10)
        .padding(.vertical, 6)
        .foregroundStyle(Palette.accent)
        .background(Capsule().fill(Palette.accent.opacity(0.10)))
    }

    private var emptyCard: some View {
        VStack(spacing: 10) {
            Image(systemName: "checkmark.seal")
                .font(.system(size: 30))
                .foregroundStyle(Palette.success)
            Text("没有错题")
                .font(.system(size: 15, weight: .semibold))
            Text("电视上答错的题会自动进入这里，可以置顶、标记已掌握或归档。")
                .font(.system(size: 12))
                .foregroundStyle(Palette.secondaryInk)
                .multilineTextAlignment(.center)
        }
        .frame(maxWidth: .infinity)
        .padding(.vertical, 28)
        .card()
    }

    private func reload() async {
        await app.load {
            var query: [String: String] = [:]
            if !selectedChildID.isEmpty { query["child_id"] = selectedChildID }
            if showArchived { query["include_archived"] = "true" }
            let payload: WrongPayload = try await app.api.send("/v1/wrong-questions", query: query)
            items = payload.items
        }
    }

    private func act(_ item: WrongQuestion, action: String) async {
        await app.load {
            try await app.api.sendIgnoringData("/v1/wrong-questions/\(item.id)/actions",
                                               method: "POST",
                                               body: AnyEncodable(WrongActionBody(action: action)))
        }
        await reload()
    }
}

private struct WrongRow: View {
    let item: WrongQuestion
    let onAction: (String) async -> Void

    @State private var expanded = false

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: 6) {
                Tag(text: Format.subjectName(item.subject), tone: .info)
                Tag(text: Format.gradeLabel(item.grade), tone: .muted)
                if item.pinned {
                    Tag(text: "置顶", tone: .warning, filled: true)
                }
                Spacer()
                Text("错 \(item.wrongCount) 次")
                    .font(.system(size: 11, weight: .semibold))
                    .foregroundStyle(Palette.danger)
            }

            Text(item.stem)
                .font(.system(size: 14, weight: .medium))
                .foregroundStyle(Palette.ink)
                .lineLimit(expanded ? nil : 3)
                .onTapGesture { withAnimation(.easeInOut(duration: 0.18)) { expanded.toggle() } }

            if expanded {
                if !item.options.isEmpty {
                    VStack(alignment: .leading, spacing: 6) {
                        ForEach(Array(item.options.enumerated()), id: \.offset) { index, option in
                            HStack(alignment: .top, spacing: 6) {
                                Text("\(letter(index)).")
                                    .font(.system(size: 12, weight: .semibold))
                                    .foregroundStyle(index == item.correctIndex ? Palette.success : Palette.secondaryInk)
                                Text(option)
                                    .font(.system(size: 12))
                                    .foregroundStyle(index == item.correctIndex ? Palette.success : Palette.ink)
                            }
                        }
                    }
                }
                if let explanation = item.explanation, !explanation.isEmpty {
                    Text("解析：\(explanation)")
                        .font(.system(size: 12))
                        .foregroundStyle(Palette.secondaryInk)
                }
            }

            HStack(spacing: 14) {
                Text("上次错：\(Format.relative(item.lastWrongAt))")
                Text("下次复习：\(Format.relative(item.nextReviewAt))")
                Spacer()
            }
            .font(.system(size: 11))
            .foregroundStyle(Palette.secondaryInk)

            HStack(spacing: 8) {
                smallButton(item.pinned ? "取消置顶" : "置顶") {
                    await onAction(item.pinned ? "restore" : "pin")
                }
                smallButton("已掌握") { await onAction("mastered") }
                smallButton("归档") { await onAction("archive") }
            }
        }
        .card()
    }

    private func smallButton(_ title: String, action: @escaping () async -> Void) -> some View {
        Button {
            Task { await action() }
        } label: {
            Text(title)
                .font(.system(size: 12, weight: .medium))
                .padding(.horizontal, 10)
                .padding(.vertical, 6)
                .foregroundStyle(Palette.accent)
                .background(Capsule().fill(Palette.accent.opacity(0.10)))
        }
        .buttonStyle(.plain)
    }

    private func letter(_ index: Int) -> String {
        let letters = ["A", "B", "C", "D", "E", "F"]
        return index < letters.count ? letters[index] : "\(index + 1)"
    }
}
