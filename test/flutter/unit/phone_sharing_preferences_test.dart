import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/features/phone_sync/phone_sharing_preferences.dart';

void main() {
  test('trusted server and account use a stable preference key', () {
    final key = phoneSharingKey('https://example.invalid/one/', 7);
    expect(key, isNotNull);
    expect(phoneSharingKey('https://example.invalid/one', '7'), key);
    for (final other in [
      phoneSharingKey('https://example.invalid/two', 7),
      phoneSharingKey('https://other.invalid/one', 7),
      phoneSharingKey('https://example.invalid/one', 8),
    ]) {
      expect(other, isNot(key));
    }
    expect(phoneSharingKey('', 7), isNull);
    expect(phoneSharingKey('https://example.invalid', null), isNull);
  });

  test('unbound or malformed settings are not an opt-in', () {
    expect(PhoneSharingPreferences.decode(null), isNull);
    expect(PhoneSharingPreferences.decode('legacy'), isNull);
    expect(PhoneSharingPreferences.decode('{"kinds":["calendar"]}'), isNull);
    final record = const PhoneSharingPreferences('sample', ['contacts']);
    final saved = PhoneSharingPreferences.decode(record.encode())!;
    expect(saved.agentId, 'sample');
    expect(saved.kinds, ['contacts']);
  });
}
