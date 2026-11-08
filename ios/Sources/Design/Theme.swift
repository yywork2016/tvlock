import SwiftUI

enum Palette {
    static let accent = Color(red: 0.23, green: 0.42, blue: 1.0)
    static let background = Color(red: 0.96, green: 0.97, blue: 0.99)
    static let card = Color.white
    static let ink = Color(red: 0.10, green: 0.12, blue: 0.18)
    static let secondaryInk = Color(red: 0.42, green: 0.46, blue: 0.55)
    static let line = Color(red: 0.90, green: 0.91, blue: 0.94)
    static let success = Color(red: 0.13, green: 0.62, blue: 0.42)
    static let warning = Color(red: 0.92, green: 0.60, blue: 0.10)
    static let danger = Color(red: 0.85, green: 0.27, blue: 0.27)
}

extension Tone {
    var color: Color {
        switch self {
        case .success: return Palette.success
        case .warning: return Palette.warning
        case .danger: return Palette.danger
        case .muted: return Palette.secondaryInk
        case .info: return Palette.accent
        }
    }
}

/// 统一卡片外观：白底、16 圆角、极轻阴影。
struct CardStyle: ViewModifier {
    var padding: CGFloat = 16

    func body(content: Content) -> some View {
        content
            .padding(padding)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(Palette.card)
            .clipShape(RoundedRectangle(cornerRadius: 16, style: .continuous))
            .overlay(
                RoundedRectangle(cornerRadius: 16, style: .continuous)
                    .stroke(Palette.line, lineWidth: 0.8)
            )
            .shadow(color: Color.black.opacity(0.04), radius: 8, x: 0, y: 3)
    }
}

extension View {
    func card(padding: CGFloat = 16) -> some View {
        modifier(CardStyle(padding: padding))
    }
}

/// 小圆角标签，用于状态、科目、年级。
struct Tag: View {
    let text: String
    var tone: Tone = .muted
    var filled = false

    var body: some View {
        Text(text)
            .font(.system(size: 12, weight: .semibold))
            .padding(.horizontal, 8)
            .padding(.vertical, 3)
            .foregroundStyle(filled ? Color.white : tone.color)
            .background(
                RoundedRectangle(cornerRadius: 6, style: .continuous)
                    .fill(filled ? tone.color : tone.color.opacity(0.12))
            )
    }
}

/// 主按钮 / 次按钮，保持一致的按压缩放反馈。
struct ActionButton: View {
    let title: String
    var systemImage: String?
    var prominent = false
    var tint: Color = Palette.accent
    var action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 6) {
                if let systemImage {
                    Image(systemName: systemImage).font(.system(size: 13, weight: .semibold))
                }
                Text(title).font(.system(size: 14, weight: .semibold))
            }
            .frame(maxWidth: .infinity)
            .padding(.vertical, 10)
            .foregroundStyle(prominent ? Color.white : tint)
            .background(
                RoundedRectangle(cornerRadius: 10, style: .continuous)
                    .fill(prominent ? tint : tint.opacity(0.10))
            )
        }
        .buttonStyle(.plain)
    }
}

/// 键值行：左侧标题、右侧内容。
struct InfoRow: View {
    let key: String
    let value: String

    var body: some View {
        HStack(alignment: .firstTextBaseline) {
            Text(key)
                .font(.system(size: 13))
                .foregroundStyle(Palette.secondaryInk)
            Spacer(minLength: 12)
            Text(value)
                .font(.system(size: 13, weight: .medium))
                .foregroundStyle(Palette.ink)
                .multilineTextAlignment(.trailing)
        }
    }
}

struct SectionTitle: View {
    let text: String

    var body: some View {
        Text(text)
            .font(.system(size: 13, weight: .semibold))
            .foregroundStyle(Palette.secondaryInk)
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 4)
    }
}
