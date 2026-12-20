/// Owns one enabled phone trigger for a single session. A pending permission
/// or platform callback can ask whether its original binding is still current.
class PhoneTriggerBinding {
  Object? _owner;
  Object? _generation;
  void Function()? _stop;

  void sync(
    Object? owner, {
    required void Function(bool Function() isCurrent) start,
    required void Function() stop,
  }) {
    if (_owner == owner) return;
    clear();
    if (owner == null) return;
    _owner = owner;
    final generation = _generation = Object();
    _stop = stop;
    start(() => identical(_generation, generation));
  }

  void clear() {
    _owner = null;
    _generation = null;
    final stop = _stop;
    _stop = null;
    stop?.call();
  }
}
