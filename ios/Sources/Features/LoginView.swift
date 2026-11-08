import SwiftUI

/// 登录页：自用场景直接走 dev-login（服务端 KIDSLOCK_DEV_LOGIN=true）。
/// 换成手机号/Apple 登录只需要替换这一个请求，其他页面不用动。
struct LoginView: View {
    @EnvironmentObject private var app: AppState

    var body: some View {
        ZStack {
            Palette.background.ignoresSafeArea()

            ScrollView {
                VStack(spacing: 20) {
                    header

                    VStack(spacing: 14) {
                        field(title: "服务地址", text: $app.serverAddress, keyboard: .URL, placeholder: "http://127.0.0.1:8080")
                        field(title: "家长标识", text: $app.openid, keyboard: .default, placeholder: "wxdev_e2e_tvlock_01")
                        field(title: "昵称", text: $app.nickname, keyboard: .default, placeholder: "家长")
                    }
                    .card()

                    Button {
                        Task { await app.login() }
                    } label: {
                        HStack(spacing: 8) {
                            if app.isBusy {
                                ProgressView().tint(.white)
                            }
                            Text(app.isBusy ? "正在进入…" : "进入家长端")
                                .font(.system(size: 16, weight: .semibold))
                        }
                        .frame(maxWidth: .infinity)
                        .padding(.vertical, 14)
                        .foregroundStyle(.white)
                        .background(RoundedRectangle(cornerRadius: 12, style: .continuous).fill(Palette.accent))
                    }
                    .buttonStyle(.plain)
                    .disabled(app.isBusy)

                    VStack(alignment: .leading, spacing: 8) {
                        Label("「家长标识」要和电视绑定时的家庭成员一致，否则登录后看不到那台电视。", systemImage: "info.circle")
                        Label("换服务器地址前先确认手机能打开该地址的 /v1/health。", systemImage: "wifi")
                        Label("自用版本不含订阅与支付，功能全部开放。", systemImage: "checkmark.seal")
                    }
                    .font(.system(size: 12))
                    .foregroundStyle(Palette.secondaryInk)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(.horizontal, 4)
                }
                .padding(20)
            }
        }
    }

    private var header: some View {
        VStack(spacing: 10) {
            ZStack {
                RoundedRectangle(cornerRadius: 20, style: .continuous)
                    .fill(Palette.accent.opacity(0.12))
                    .frame(width: 76, height: 76)
                Image(systemName: "tv.badge.wifi")
                    .font(.system(size: 32, weight: .semibold))
                    .foregroundStyle(Palette.accent)
            }
            Text("家庭电视管控助手")
                .font(.system(size: 22, weight: .bold))
                .foregroundStyle(Palette.ink)
            Text("家长端 · 自用版")
                .font(.system(size: 13))
                .foregroundStyle(Palette.secondaryInk)
        }
        .padding(.top, 40)
        .padding(.bottom, 6)
    }

    private func field(title: String, text: Binding<String>, keyboard: UIKeyboardType, placeholder: String) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(title)
                .font(.system(size: 12, weight: .medium))
                .foregroundStyle(Palette.secondaryInk)
            TextField(placeholder, text: text)
                .keyboardType(keyboard)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
                .font(.system(size: 15))
                .padding(.horizontal, 12)
                .padding(.vertical, 10)
                .background(RoundedRectangle(cornerRadius: 10, style: .continuous).fill(Palette.background))
        }
    }
}
