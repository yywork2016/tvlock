import SwiftUI

struct MineView: View {
    @EnvironmentObject private var app: AppState

    @State private var editingFamily = false
    @State private var editingChild: Child?
    @State private var addingChild = false
    @State private var pinStatus: PINStatus?
    @State private var editingPIN = false
    @State private var confirmLogout = false

    var body: some View {
        NavigationStack {
            ZStack {
                Palette.background.ignoresSafeArea()

                ScrollView {
                    VStack(spacing: 16) {
                        familyCard
                        childrenCard
                        pinCard
                        serverCard
                        aboutCard
                    }
                    .padding(16)
                }
                .refreshable { await reload() }
            }
            .navigationTitle("我的")
            .navigationBarTitleDisplayMode(.inline)
            .task { await reload() }
            .sheet(isPresented: $editingFamily) {
                TextEditorSheet(title: "家庭名称",
                                initial: app.family?.name ?? "",
                                placeholder: "例如：我家") { value in
                    await app.updateFamilyName(value)
                }
            }
            .sheet(isPresented: $addingChild) {
                ChildEditor(child: nil) { name, grade in
                    await app.load {
                        try await app.api.sendIgnoringData("/v1/children",
                                                           method: "POST",
                                                           body: AnyEncodable(ChildBody(name: name, grade: grade)))
                    }
                    await app.reloadChildren()
                }
            }
            .sheet(item: $editingChild) { child in
                ChildEditor(child: child) { name, grade in
                    await app.load {
                        try await app.api.sendIgnoringData("/v1/children/\(child.id)",
                                                           method: "PUT",
                                                           body: AnyEncodable(ChildBody(name: name, grade: grade)))
                    }
                    await app.reloadChildren()
                }
            }
            .sheet(isPresented: $editingPIN) {
                PINSheet(hasPIN: pinStatus?.enabled == true) { pin, oldPIN in
                    await app.load {
                        try await app.api.sendIgnoringData("/v1/family/pin",
                                                           method: "PUT",
                                                           body: AnyEncodable(PINBody(pin: pin, oldPIN: oldPIN)))
                    }
                    await reload()
                }
            }
            .confirmationDialog("退出登录？", isPresented: $confirmLogout, titleVisibility: .visible) {
                Button("退出", role: .destructive) { app.logout() }
                Button("取消", role: .cancel) {}
            } message: {
                Text("只是清掉本机保存的令牌，不会解绑电视。")
            }
        }
    }

    // MARK: - 卡片

    private var familyCard: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack {
                Text("家庭")
                    .font(.system(size: 15, weight: .semibold))
                Spacer()
                Button("改名") { editingFamily = true }
                .font(.system(size: 12, weight: .medium))
            }
            InfoRow(key: "家庭名称", value: app.family?.name ?? "—")
            InfoRow(key: "家长标识", value: app.openid)
            InfoRow(key: "登录方式", value: "自用 dev-login（无订阅、无支付）")
        }
        .card()
    }

    private var childrenCard: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack {
                Text("孩子")
                    .font(.system(size: 15, weight: .semibold))
                Spacer()
                Button {
                    addingChild = true
                } label: {
                    Label("添加", systemImage: "plus")
                        .font(.system(size: 12, weight: .medium))
                }
            }

            if app.children.isEmpty {
                Text("还没有孩子档案，先添加一个才能给电视分配学习内容。")
                    .font(.system(size: 12))
                    .foregroundStyle(Palette.secondaryInk)
            } else {
                ForEach(app.children) { child in
                    HStack(spacing: 10) {
                        ZStack {
                            Circle().fill(Palette.accent.opacity(0.12)).frame(width: 34, height: 34)
                            Text(String(child.name.prefix(1)))
                                .font(.system(size: 14, weight: .semibold))
                                .foregroundStyle(Palette.accent)
                        }
                        VStack(alignment: .leading, spacing: 2) {
                            Text(child.name)
                                .font(.system(size: 14, weight: .medium))
                            Text(Format.gradeLabel(child.grade))
                                .font(.system(size: 11))
                                .foregroundStyle(Palette.secondaryInk)
                        }
                        Spacer()
                        Button("编辑") { editingChild = child }
                            .font(.system(size: 12, weight: .medium))
                        Button(role: .destructive) {
                            Task {
                                await app.load {
                                    try await app.api.sendIgnoringData("/v1/children/\(child.id)", method: "DELETE")
                                }
                                await app.reloadChildren()
                            }
                        } label: {
                            Image(systemName: "trash")
                                .font(.system(size: 12, weight: .medium))
                        }
                    }
                    .padding(.vertical, 2)
                }
            }
        }
        .card()
    }

    private var pinCard: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack {
                Text("家长 PIN")
                    .font(.system(size: 15, weight: .semibold))
                Spacer()
                if let pinStatus {
                    Tag(text: pinStatus.enabled ? "已设置" : "未设置",
                        tone: pinStatus.enabled ? .success : .warning)
                }
            }
            Text("电视上打开家长面板时需要这个 6 位 PIN。孩子拿到遥控器也进不去。")
                .font(.system(size: 12))
                .foregroundStyle(Palette.secondaryInk)
            ActionButton(title: pinStatus?.enabled == true ? "修改 PIN" : "设置 PIN",
                         systemImage: "lock.rotation",
                         tint: Palette.accent) {
                editingPIN = true
            }
        }
        .card()
    }

    private var serverCard: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text("服务端")
                .font(.system(size: 15, weight: .semibold))
            HStack {
                TextField("http://127.0.0.1:8080", text: $app.serverAddress)
                    .font(.system(size: 13))
                    .keyboardType(.URL)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
                    .padding(.horizontal, 10)
                    .padding(.vertical, 9)
                    .background(RoundedRectangle(cornerRadius: 8, style: .continuous).fill(Palette.background))
                Button("保存") {
                    Task { await app.refresh() }
                }
                .font(.system(size: 13, weight: .semibold))
            }
            Text("改完地址需要重新拉一次数据；换家庭请到登录页改「家长标识」。")
                .font(.system(size: 11))
                .foregroundStyle(Palette.secondaryInk)
        }
        .card()
    }

    private var aboutCard: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text("关于")
                .font(.system(size: 15, weight: .semibold))
            InfoRow(key: "客户端版本", value: appVersion)
            InfoRow(key: "适用系统", value: "iOS 16 及以上")
            InfoRow(key: "签名方式", value: "自用签名，无 App Store 审核")
            Button(role: .destructive) {
                confirmLogout = true
            } label: {
                Label("退出登录", systemImage: "rectangle.portrait.and.arrow.right")
                    .font(.system(size: 13, weight: .medium))
            }
        }
        .card()
    }

    private var appVersion: String {
        let version = Bundle.main.infoDictionary?["CFBundleShortVersionString"] as? String ?? "0.1.0"
        let build = Bundle.main.infoDictionary?["CFBundleVersion"] as? String ?? "1"
        return "\(version) (\(build))"
    }

    private func reload() async {
        await app.load {
            let payload: FamilyPayload = try await app.api.send("/v1/family")
            // family 是 private(set)，这里通过统一入口更新
            app.applyFamily(payload)
            let pin: PINStatus = try await app.api.send("/v1/family/pin")
            pinStatus = pin
        }
    }
}

// MARK: - 编辑面板

private struct TextEditorSheet: View {
    @Environment(\.dismiss) private var dismiss

    let title: String
    let initial: String
    let placeholder: String
    let onSave: (String) async -> Void

    @State private var text: String
    @State private var saving = false

    init(title: String, initial: String, placeholder: String, onSave: @escaping (String) async -> Void) {
        self.title = title
        self.initial = initial
        self.placeholder = placeholder
        self.onSave = onSave
        _text = State(initialValue: initial)
    }

    var body: some View {
        NavigationStack {
            Form {
                Section {
                    TextField(placeholder, text: $text)
                }
            }
            .navigationTitle(title)
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("取消") { dismiss() }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button(saving ? "保存中…" : "保存") {
                        let value = text.trimmingCharacters(in: .whitespacesAndNewlines)
                        guard !value.isEmpty else { return }
                        saving = true
                        Task {
                            await onSave(value)
                            saving = false
                            dismiss()
                        }
                    }
                    .disabled(saving || text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                }
            }
        }
    }
}

private struct ChildEditor: View {
    @Environment(\.dismiss) private var dismiss

    let child: Child?
    let onSave: (String, Int) async -> Void

    @State private var name: String
    @State private var grade: Int

    init(child: Child?, onSave: @escaping (String, Int) async -> Void) {
        self.child = child
        self.onSave = onSave
        _name = State(initialValue: child?.name ?? "")
        _grade = State(initialValue: child?.grade ?? 1)
    }

    var body: some View {
        NavigationStack {
            Form {
                Section("姓名") {
                    TextField("孩子昵称", text: $name)
                }
                Section("年级") {
                    Picker("年级", selection: $grade) {
                        ForEach(Format.gradeOptions, id: \.value) { option in
                            Text(option.label).tag(option.value)
                        }
                    }
                    .pickerStyle(.wheel)
                }
            }
            .navigationTitle(child == nil ? "添加孩子" : "编辑孩子")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("取消") { dismiss() }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button("保存") {
                        let trimmed = name.trimmingCharacters(in: .whitespacesAndNewlines)
                        guard !trimmed.isEmpty else { return }
                        Task {
                            await onSave(trimmed, grade)
                            dismiss()
                        }
                    }
                    .disabled(name.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                }
            }
        }
    }
}

private struct PINSheet: View {
    @Environment(\.dismiss) private var dismiss

    let hasPIN: Bool
    let onSave: (String, String?) async -> Void

    @State private var pin = ""
    @State private var oldPIN = ""
    @State private var error: String?

    var body: some View {
        NavigationStack {
            Form {
                if hasPIN {
                    Section("原 PIN") {
                        SecureField("6 位数字", text: $oldPIN)
                            .keyboardType(.numberPad)
                    }
                }
                Section("新 PIN") {
                    SecureField("6 位数字", text: $pin)
                        .keyboardType(.numberPad)
                    if let error {
                        Text(error).font(.system(size: 12)).foregroundStyle(Palette.danger)
                    }
                }
                Section {
                    Text("留空并保存可以清除 PIN（需要原 PIN）。")
                        .font(.system(size: 12))
                        .foregroundStyle(Palette.secondaryInk)
                }
            }
            .navigationTitle(hasPIN ? "修改 PIN" : "设置 PIN")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) {
                    Button("取消") { dismiss() }
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button("保存") {
                        if !pin.isEmpty && (pin.count != 6 || Int(pin) == nil) {
                            error = "PIN 必须是 6 位数字"
                            return
                        }
                        Task {
                            await onSave(pin, hasPIN ? oldPIN : nil)
                            dismiss()
                        }
                    }
                }
            }
        }
    }
}
