import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

/// Which key sends a message from a hardware keyboard. Phones and tablets
/// keep the on-screen keyboard's own return key and are never affected.
enum ComposerSendKey {
  /// Enter sends; Shift+Enter starts a new line.
  enter,

  /// Ctrl+Enter (⌘+Enter on Apple platforms) sends; Enter starts a new line.
  modifierEnter;

  static const String preferenceKey = 'chat.sendKey';

  static ComposerSendKey fromName(String? name) =>
      values.firstWhere((key) => key.name == name, orElse: () => enter);

  /// Whether this platform has a hardware keyboard composer to configure.
  static bool appliesTo(TargetPlatform platform) => switch (platform) {
    TargetPlatform.android ||
    TargetPlatform.iOS ||
    TargetPlatform.fuchsia => false,
    TargetPlatform.macOS ||
    TargetPlatform.linux ||
    TargetPlatform.windows => true,
  };

  static bool _apple(TargetPlatform platform) =>
      platform == TargetPlatform.macOS || platform == TargetPlatform.iOS;

  /// The key combinations that send, as shortcut activators.
  List<ShortcutActivator> activators(TargetPlatform platform) {
    const keys = <LogicalKeyboardKey>[
      LogicalKeyboardKey.enter,
      LogicalKeyboardKey.numpadEnter,
    ];
    return <ShortcutActivator>[
      for (final key in keys)
        switch (this) {
          enter => SingleActivator(key),
          modifierEnter => SingleActivator(
            key,
            meta: _apple(platform),
            control: !_apple(platform),
          ),
        },
    ];
  }

  /// The combination as key symbols, for hints and settings.
  String label(TargetPlatform platform) => switch (this) {
    enter => '↵',
    modifierEnter => _apple(platform) ? '⌘↵' : 'Ctrl+↵',
  };
}

/// Sends from [child]'s text field on the configured key. While an input
/// method is composing, the key is left to the field so it can confirm the
/// text instead of sending half of it.
class ComposerSendShortcuts extends StatelessWidget {
  const ComposerSendShortcuts({
    super.key,
    required this.sendKey,
    required this.controller,
    required this.onSend,
    required this.child,
  });

  final ComposerSendKey sendKey;
  final TextEditingController controller;

  /// Null while a send is in flight: the key is swallowed, nothing is sent.
  final VoidCallback? onSend;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final platform = defaultTargetPlatform;
    if (!ComposerSendKey.appliesTo(platform)) return child;
    return Shortcuts(
      shortcuts: <ShortcutActivator, Intent>{
        for (final activator in sendKey.activators(platform))
          activator: const _SendIntent(),
      },
      child: Actions(
        actions: <Type, Action<Intent>>{
          _SendIntent: _SendAction(controller: controller, onSend: onSend),
        },
        child: child,
      ),
    );
  }
}

class _SendIntent extends Intent {
  const _SendIntent();
}

class _SendAction extends Action<_SendIntent> {
  _SendAction({required this.controller, required this.onSend});

  final TextEditingController controller;
  final VoidCallback? onSend;

  // A disabled action lets the key through to the text field.
  @override
  bool isEnabled(_SendIntent intent) {
    final composing = controller.value.composing;
    return !composing.isValid || composing.isCollapsed;
  }

  @override
  Object? invoke(_SendIntent intent) {
    onSend?.call();
    return null;
  }
}
