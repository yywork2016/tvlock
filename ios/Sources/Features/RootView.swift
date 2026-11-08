import SwiftUI

struct RootView: View {
    @EnvironmentObject private var app: AppState
    @State private var tab: Tab = .home

    enum Tab: Hashable {
        case home, study, wrong, mine
    }

    var body: some View {
        Group {
            if app.isLoggedIn {
                TabView(selection: $tab) {
                    HomeView()
                        .tabItem { Label("首页", systemImage: "tv") }
                        .tag(Tab.home)

                    StudyView()
                        .tabItem { Label("学习", systemImage: "checklist") }
                        .tag(Tab.study)

                    WrongBookView()
                        .tabItem { Label("错题", systemImage: "text.book.closed") }
                        .tag(Tab.wrong)

                    MineView()
                        .tabItem { Label("我的", systemImage: "person.crop.circle") }
                        .tag(Tab.mine)
                }
                .tint(Palette.accent)
            } else {
                LoginView()
            }
        }
        .alert("提示", isPresented: errorBinding) {
            Button("知道了", role: .cancel) {}
        } message: {
            Text(app.errorMessage ?? "")
        }
        .overlay(alignment: .bottom) {
            if let toast = app.toast {
                Text(toast)
                    .font(.system(size: 14, weight: .medium))
                    .foregroundStyle(.white)
                    .padding(.horizontal, 18)
                    .padding(.vertical, 10)
                    .background(Capsule().fill(Color.black.opacity(0.78)))
                    .padding(.bottom, 88)
                    .transition(.opacity.combined(with: .move(edge: .bottom)))
                    .onAppear {
                        Task { @MainActor in
                            try? await Task.sleep(nanoseconds: 2_200_000_000)
                            app.toast = nil
                        }
                    }
            }
        }
        .animation(.easeInOut(duration: 0.2), value: app.toast)
    }

    private var errorBinding: Binding<Bool> {
        Binding(
            get: { app.errorMessage != nil },
            set: { newValue in if !newValue { app.errorMessage = nil } }
        )
    }
}
