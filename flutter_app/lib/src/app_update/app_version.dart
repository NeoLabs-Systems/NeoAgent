import 'package:package_info_plus/package_info_plus.dart';

/// The release this build was cut from, stamped by CI. Platform metadata
/// cannot carry it: Flutter writes pubspec's placeholder version into every
/// bundle, so without this each build would report itself as 1.0.0.
const String _stampedAppVersion = String.fromEnvironment(
  'NEOAGENT_APP_VERSION',
);

/// The installed app version, as releases name it (`3.11.1-beta.22`).
Future<String> installedAppVersion() async {
  final stamped = normalizeVersionLabel(_stampedAppVersion);
  if (stamped.isNotEmpty) return stamped;
  final info = await PackageInfo.fromPlatform();
  final build = info.buildNumber.trim();
  return build.isEmpty ? info.version.trim() : '${info.version.trim()}+$build';
}

String normalizeVersionLabel(String raw) =>
    raw.trim().replaceFirst(RegExp(r'^[vV]'), '');

/// Whether [candidate] is a later release than [installed]. Labels that are
/// not versions only count as newer when they differ.
bool isNewerVersion(String candidate, String installed) {
  final next = AppVersion.tryParse(candidate);
  final current = AppVersion.tryParse(installed);
  if (next == null || current == null) {
    return normalizeVersionLabel(candidate) != normalizeVersionLabel(installed);
  }
  return next.compareTo(current) > 0;
}

/// `major.minor.patch[-label[.n]][+build]`, ordered the way releases ship:
/// a prerelease sorts before the release it leads up to.
class AppVersion implements Comparable<AppVersion> {
  const AppVersion(
    this.major,
    this.minor,
    this.patch, {
    this.prereleaseLabel,
    this.prereleaseNumber,
    this.build = 0,
  });

  final int major;
  final int minor;
  final int patch;
  final String? prereleaseLabel;
  final int? prereleaseNumber;
  final int build;

  static final RegExp _pattern = RegExp(
    r'^(\d+)\.(\d+)\.(\d+)(?:-([A-Za-z]+)(?:\.(\d+))?)?(?:\+(\d+))?$',
  );

  static AppVersion? tryParse(String raw) {
    final match = _pattern.firstMatch(normalizeVersionLabel(raw));
    if (match == null) return null;
    int? number(int group) =>
        match.group(group) == null ? null : int.parse(match.group(group)!);
    return AppVersion(
      number(1)!,
      number(2)!,
      number(3)!,
      prereleaseLabel: match.group(4)?.toLowerCase(),
      prereleaseNumber: number(5),
      build: number(6) ?? 0,
    );
  }

  @override
  int compareTo(AppVersion other) {
    for (final (left, right) in <(int, int)>[
      (major, other.major),
      (minor, other.minor),
      (patch, other.patch),
    ]) {
      if (left != right) return left.compareTo(right);
    }
    final label = prereleaseLabel;
    final otherLabel = other.prereleaseLabel;
    if (label != otherLabel) {
      if (label == null) return 1;
      if (otherLabel == null) return -1;
      return label.compareTo(otherLabel);
    }
    final prerelease = (prereleaseNumber ?? 0).compareTo(
      other.prereleaseNumber ?? 0,
    );
    if (prerelease != 0) return prerelease;
    return build.compareTo(other.build);
  }
}
