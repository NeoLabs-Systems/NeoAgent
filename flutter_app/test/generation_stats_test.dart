import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/src/generation_stats.dart';

void main() {
  test('reads supported figures', () {
    final stats = GenerationStats.fromRunEvent(<String, dynamic>{
      'runId': 'r1',
      'generation': <String, dynamic>{
        'tokensPerSecond': 48.6,
        'cacheHitRate': 0.734,
      },
    })!;
    expect(stats.runId, 'r1');
    expect(stats.tokensPerSecondText, '49');
    expect(stats.cacheHitPercentText, '73');
  });

  test('keeps a slow rate precise and a cache miss at zero', () {
    final stats = GenerationStats.fromRunEvent(<String, dynamic>{
      'runId': 'r2',
      'generation': <String, dynamic>{
        'tokensPerSecond': 3.25,
        'cacheHitRate': 0,
      },
    })!;
    expect(stats.tokensPerSecondText, '3.3');
    expect(stats.cacheHitPercentText, '0');
  });

  test('shows unavailable figures as unavailable, not zero', () {
    final stats = GenerationStats.fromRunEvent(<String, dynamic>{
      'runId': 'r3',
      'generation': <String, dynamic>{
        'tokensPerSecond': null,
        'cacheHitRate': null,
      },
    })!;
    expect(stats.tokensPerSecond, isNull);
    expect(stats.cacheHitRate, isNull);
    expect(stats.tokensPerSecondText, GenerationStats.unavailable);
    expect(stats.cacheHitPercentText, GenerationStats.unavailable);
  });

  test('an event without stats has none', () {
    expect(
      GenerationStats.fromRunEvent(<String, dynamic>{'runId': 'r4'}),
      isNull,
    );
  });
}
