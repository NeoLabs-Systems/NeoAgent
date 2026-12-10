/// How fast a run's model generated and how much of its prompts came from the
/// provider's cache, as the server measures them (see GenerationStats in
/// internal/agent/genstats.go). A figure the provider gave no data for is null:
/// unavailable, which is not the same as zero.
class GenerationStats {
  const GenerationStats({
    required this.runId,
    this.tokensPerSecond,
    this.cacheHitRate,
  });

  /// Reads the `generation` object of a run event; null when there is none.
  static GenerationStats? fromRunEvent(Map<String, dynamic> payload) {
    final generation = payload['generation'];
    if (generation is! Map) {
      return null;
    }
    double? figure(Object? value) {
      if (value is! num || !value.isFinite || value < 0) {
        return null;
      }
      return value.toDouble();
    }

    return GenerationStats(
      runId: payload['runId']?.toString() ?? '',
      tokensPerSecond: figure(generation['tokensPerSecond']),
      cacheHitRate: figure(generation['cacheHitRate'])?.clamp(0, 1),
    );
  }

  /// Shown where a figure is unavailable.
  static const String unavailable = '–';

  final String runId;
  final double? tokensPerSecond;
  final double? cacheHitRate;

  /// The throughput for display: whole numbers once it is large enough that
  /// the decimal is noise.
  String get tokensPerSecondText {
    final rate = tokensPerSecond;
    if (rate == null) {
      return unavailable;
    }
    return rate >= 10 ? rate.round().toString() : rate.toStringAsFixed(1);
  }

  /// The hit rate as a whole percentage.
  String get cacheHitPercentText {
    final rate = cacheHitRate;
    return rate == null ? unavailable : (rate * 100).round().toString();
  }
}
