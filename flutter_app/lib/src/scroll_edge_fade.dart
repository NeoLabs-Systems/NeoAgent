import 'package:flutter/widgets.dart';

/// Fades the edge of a horizontal scroller where more content is hidden, so
/// a row of chips cut off at the screen edge reads as "scroll for more"
/// rather than as a clipped layout. An edge with nothing beyond it stays sharp.
class ScrollEdgeFade extends StatefulWidget {
  const ScrollEdgeFade({super.key, required this.child, this.extent = 28});

  /// A horizontally scrolling widget.
  final Widget child;

  /// How far in from the edge the fade reaches.
  final double extent;

  @override
  State<ScrollEdgeFade> createState() => _ScrollEdgeFadeState();
}

class _ScrollEdgeFadeState extends State<ScrollEdgeFade> {
  bool _moreBefore = false;
  bool _moreAfter = false;

  bool _update(ScrollMetrics metrics) {
    if (metrics.axis != Axis.horizontal) return false;
    final before = metrics.extentBefore > 0.5;
    final after = metrics.extentAfter > 0.5;
    if (before != _moreBefore || after != _moreAfter) {
      setState(() {
        _moreBefore = before;
        _moreAfter = after;
      });
    }
    return false;
  }

  @override
  Widget build(BuildContext context) {
    // Metrics notifications cover the first layout and size changes; scroll
    // notifications cover the person scrolling.
    final listened = NotificationListener<ScrollMetricsNotification>(
      onNotification: (notification) => _update(notification.metrics),
      child: NotificationListener<ScrollNotification>(
        onNotification: (notification) => _update(notification.metrics),
        child: widget.child,
      ),
    );
    // Always masked, even with nothing hidden: changing the tree above the
    // scroller would rebuild it and lose its scroll position.
    return ShaderMask(
      blendMode: BlendMode.dstIn,
      shaderCallback: (bounds) {
        final stop = (widget.extent / bounds.width).clamp(0.0, 0.5);
        const shown = Color(0xFFFFFFFF);
        const hidden = Color(0x00FFFFFF);
        return LinearGradient(
          colors: <Color>[
            _moreBefore ? hidden : shown,
            shown,
            shown,
            _moreAfter ? hidden : shown,
          ],
          stops: <double>[0, stop, 1 - stop, 1],
        ).createShader(bounds);
      },
      child: listened,
    );
  }
}
