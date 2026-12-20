import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/src/web_update_location.dart';

void main() {
  final base = Uri.parse('https://example.invalid/app/');
  final legacy = base.resolve('flutter_service_worker.js?v=3').toString();
  bool owns(Uri scope, List<String> workers) =>
      ownsLegacyWebWorker(appBase: base, scope: scope, scriptUrls: workers);

  test('only the exact client scope and legacy script qualify', () {
    expect(owns(base, [legacy]), isTrue);
    expect(owns(base.resolve('/'), [legacy]), isFalse);
    expect(owns(base.resolve('/other/'), [legacy]), isFalse);
    expect(owns(base, []), isFalse);
    expect(
      owns(base, [legacy, base.resolve('new-worker.js').toString()]),
      isFalse,
    );
    expect(
      owns(base, ['https://other.invalid/app/flutter_service_worker.js']),
      isFalse,
    );
  });

  test('reload preserves a deep link, repeated query values and fragment', () {
    final current = base.resolve(
      'open/settings?tag=one&tag=two&reload=old#section',
    );
    final next = webUpdateReloadLocation(current, 'new');
    expect(next.path, current.path);
    expect(next.origin, current.origin);
    expect(next.fragment, current.fragment);
    expect(next.queryParametersAll, {
      'tag': ['one', 'two'],
      'reload': ['new'],
    });
  });
}
