import Foundation

/// The sign-in the widgets ask the server with while the app is closed; a
/// blank cookie means signed out.
struct HomeWidgetSession {
  let backendUrl: String
  let cookie: String
  let agentId: String
}

/// What the app told its widgets last.
struct HomeWidgetStatus {
  /// The mascot's mood, by `MascotMood.name` in the app.
  let mood: String

  /// The app follows the agent itself, so its word stands.
  let live: Bool
  let session: HomeWidgetSession
}

/// Where the app writes and the widget extension reads, through the app group
/// they share.
enum HomeWidgetStore {
  private static let defaults = UserDefaults(suiteName: "group.com.neoagent.neoagentFlutter")!
  private static let moodKey = "widget.mood"
  private static let liveKey = "widget.live"
  private static let updatedAtKey = "widget.updated_at"
  private static let backendUrlKey = "widget.backend_url"
  private static let cookieKey = "widget.session_cookie"
  private static let agentIdKey = "widget.agent_id"

  /// An app that ended without a word stops counting as live after this.
  private static let liveFor: TimeInterval = 15 * 60

  static func write(_ status: HomeWidgetStatus) {
    defaults.set(status.mood, forKey: moodKey)
    defaults.set(status.live, forKey: liveKey)
    defaults.set(Date().timeIntervalSince1970, forKey: updatedAtKey)
    defaults.set(status.session.backendUrl.trimmingCharacters(in: .whitespaces), forKey: backendUrlKey)
    defaults.set(status.session.cookie.trimmingCharacters(in: .whitespaces), forKey: cookieKey)
    defaults.set(status.session.agentId.trimmingCharacters(in: .whitespaces), forKey: agentIdKey)
  }

  /// Nil until the app has published once.
  static func read() -> HomeWidgetStatus? {
    guard let mood = defaults.string(forKey: moodKey) else { return nil }
    let age = Date().timeIntervalSince1970 - defaults.double(forKey: updatedAtKey)
    return HomeWidgetStatus(
      mood: mood,
      live: defaults.bool(forKey: liveKey) && age < liveFor,
      session: HomeWidgetSession(
        backendUrl: defaults.string(forKey: backendUrlKey) ?? "",
        cookie: defaults.string(forKey: cookieKey) ?? "",
        agentId: defaults.string(forKey: agentIdKey) ?? ""
      )
    )
  }
}
