import SwiftUI
import WidgetKit

/// One tap into a voice call: the mascot with a call badge.
struct CallWidget: Widget {
  var body: some WidgetConfiguration {
    StaticConfiguration(kind: "NeoAgentCall", provider: MascotTimeline()) { entry in
      CallView(face: entry.face)
    }
    .configurationDisplayName("Call NeoAgent")
    .description("Start a voice call with one tap.")
    .supportedFamilies([.systemSmall])
  }
}

private struct CallView: View {
  let face: MascotFace

  var body: some View {
    Image(face.imageName).resizable().scaledToFit()
      .overlay(alignment: .bottomTrailing) { CallBadge() }
      .accessibilityLabel("Talk to NeoAgent")
      // `AppLaunchBridge.startCallAction` in the app.
      .widgetURL(URL(string: "neoagent://call"))
      .clearWidgetBackground()
  }
}

/// The app's gold accent, `darkPalette` and `lightPalette` in lib/src/theme/palette.dart.
private struct CallBadge: View {
  @Environment(\.colorScheme) private var colorScheme

  var body: some View {
    let dark = colorScheme == .dark
    Image(systemName: "phone.fill")
      .font(.system(size: 14, weight: .semibold))
      .foregroundStyle(dark ? Color(hex: 0x0E1511) : Color(hex: 0xFDFCF8))
      .padding(8)
      .background(Circle().fill(dark ? Color(hex: 0xE1B052) : Color(hex: 0xB07D2B)))
  }
}

private extension View {
  /// Newer systems require a container background to be named.
  @ViewBuilder
  func clearWidgetBackground() -> some View {
    if #available(iOS 17.0, macOS 14.0, *) {
      containerBackground(.clear, for: .widget)
    } else {
      self
    }
  }
}

private extension Color {
  init(hex: UInt32) {
    self.init(
      red: Double((hex >> 16) & 0xFF) / 255,
      green: Double((hex >> 8) & 0xFF) / 255,
      blue: Double(hex & 0xFF) / 255
    )
  }
}
