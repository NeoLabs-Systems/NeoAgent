import 'dart:convert';

/// A preference namespace for an authenticated account on one backend. A
/// display name or an old, unbound preference is not proof of ownership.
String? phoneSharingKey(String backend, Object? userId) {
  final id = (userId is int || userId is String)
      ? userId.toString().trim()
      : '';
  final uri = Uri.tryParse(backend.trim());
  if (id.isEmpty ||
      uri == null ||
      (uri.scheme != 'http' && uri.scheme != 'https') ||
      uri.host.isEmpty ||
      uri.userInfo.isNotEmpty ||
      uri.hasQuery ||
      uri.hasFragment) {
    return null;
  }
  final server = uri.origin + uri.path.replaceFirst(RegExp(r'/+$'), '');
  final account = base64Url.encode(utf8.encode(jsonEncode([server, id])));
  return 'phone_sync.v2.$account';
}

class PhoneSharingPreferences {
  const PhoneSharingPreferences(this.agentId, this.kinds);
  final String agentId;
  final List<String> kinds;
  static const supportedKinds = {'calendar', 'contacts', 'alarms'};

  String encode() => jsonEncode({'agent': agentId, 'kinds': kinds});

  static PhoneSharingPreferences? decode(String? value) {
    if (value == null) return null;
    try {
      final data = jsonDecode(value);
      if (data is! Map || data['agent'] is! String || data['kinds'] is! List) {
        return null;
      }
      final kinds = (data['kinds'] as List)
          .whereType<String>()
          .where(supportedKinds.contains)
          .toSet()
          .toList(growable: false);
      return PhoneSharingPreferences(data['agent'] as String, kinds);
    } on FormatException {
      return null;
    }
  }
}
