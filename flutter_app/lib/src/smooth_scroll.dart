import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';

/// Scrolls the way a page does: the notch of a mouse wheel glides instead of
/// jumping, and content that is added above does not stop a movement.
class SmoothScrollController extends ScrollController {
  SmoothScrollController({super.initialScrollOffset});

  @override
  ScrollPosition createScrollPosition(
    ScrollPhysics physics,
    ScrollContext context,
    ScrollPosition? oldPosition,
  ) => _SmoothScrollPosition(
    physics: physics,
    context: context,
    oldPosition: oldPosition,
    initialPixels: initialScrollOffset,
  );

  /// Goes to the end; done when it is there or something else moved the content.
  Future<void> glideToEnd() async {
    final position = this.position as _SmoothScrollPosition;
    if (position._still) {
      position.jumpTo(position.maxScrollExtent);
    } else {
      await position._glideTo(position.maxScrollExtent);
    }
  }

  /// Says that the next frame has more content above what is on screen, which
  /// stays in its place.
  void growsAbove() {
    final position = this.position as _SmoothScrollPosition;
    position._growsAbove = true;
    WidgetsBinding.instance.addPostFrameCallback(
      (_) => position._growsAbove = false,
    );
  }
}

class _SmoothScrollPosition extends ScrollPositionWithSingleContext {
  _SmoothScrollPosition({
    required super.physics,
    required super.context,
    super.oldPosition,
    super.initialPixels,
  });

  /// A movement that starts with this much is a wheel's. A trackpad starts small
  /// and sends so many steps that they are smooth as they are.
  static const double _notch = 40;
  static const Duration _pause = Duration(milliseconds: 80);
  static const Duration _glide = Duration(milliseconds: 160);

  final Stopwatch _sinceStep = Stopwatch();
  double? _target;
  bool _growsAbove = false;

  bool get _still =>
      MediaQuery.maybeDisableAnimationsOf(context.storageContext) ?? false;

  double? get _glidingTo => activity is DrivenScrollActivity ? _target : null;

  @override
  void pointerScroll(double delta) {
    final heading = _glidingTo;
    final trackpad =
        heading == null &&
        (delta.abs() < _notch ||
            (_sinceStep.isRunning && _sinceStep.elapsed < _pause));
    if (delta == 0 || trackpad || _still) {
      _sinceStep
        ..reset()
        ..start();
      super.pointerScroll(delta);
      return;
    }
    _sinceStep.stop();
    final onward = heading != null && (heading - pixels) * delta > 0;
    final target = ((onward ? heading : pixels) + delta).clamp(
      minScrollExtent,
      maxScrollExtent,
    );
    if (target == pixels) return;
    updateUserScrollDirection(
      delta < 0 ? ScrollDirection.forward : ScrollDirection.reverse,
    );
    _glideTo(target);
  }

  Future<void> _glideTo(double target) {
    _target = target;
    return animateTo(target, duration: _glide, curve: Curves.easeOutCubic);
  }

  @override
  bool applyContentDimensions(double minScrollExtent, double maxScrollExtent) {
    final grown = _growsAbove && hasContentDimensions
        ? maxScrollExtent - this.maxScrollExtent
        : 0.0;
    if (grown > 0) {
      _growsAbove = false;
      correctBy(grown);
      if (_glidingTo case final target?) {
        WidgetsBinding.instance.addPostFrameCallback((_) {
          if (_glidingTo == target) _glideTo(target + grown);
        });
      }
    }
    // What was corrected is laid out once more, so no frame shows it elsewhere.
    return super.applyContentDimensions(minScrollExtent, maxScrollExtent) &&
        grown <= 0;
  }
}
