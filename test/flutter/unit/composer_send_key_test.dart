import 'package:flutter/foundation.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/src/composer_send_key.dart';

void main() {
  Future<(TextEditingController, List<String>)> pumpComposer(
    WidgetTester tester,
    ComposerSendKey sendKey,
  ) async {
    final controller = TextEditingController();
    final sent = <String>[];
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: ComposerSendShortcuts(
            sendKey: sendKey,
            controller: controller,
            onSend: () => sent.add(controller.text),
            child: TextField(
              controller: controller,
              autofocus: true,
              maxLines: 6,
              keyboardType: TextInputType.multiline,
              textInputAction: TextInputAction.newline,
            ),
          ),
        ),
      ),
    );
    await tester.pump();
    return (controller, sent);
  }

  testWidgets('Enter sends and Shift+Enter keeps writing', (tester) async {
    debugDefaultTargetPlatformOverride = TargetPlatform.windows;
    final (controller, sent) = await pumpComposer(
      tester,
      ComposerSendKey.enter,
    );
    controller.text = 'hello';

    await tester.sendKeyDownEvent(LogicalKeyboardKey.shiftLeft);
    await tester.sendKeyEvent(LogicalKeyboardKey.enter);
    await tester.sendKeyUpEvent(LogicalKeyboardKey.shiftLeft);
    expect(sent, isEmpty);

    await tester.sendKeyEvent(LogicalKeyboardKey.enter);
    expect(sent, <String>['hello']);
    debugDefaultTargetPlatformOverride = null;
  });

  testWidgets('Enter confirms input-method text instead of sending', (
    tester,
  ) async {
    debugDefaultTargetPlatformOverride = TargetPlatform.macOS;
    final (controller, sent) = await pumpComposer(
      tester,
      ComposerSendKey.enter,
    );
    controller.value = const TextEditingValue(
      text: 'にほん',
      selection: TextSelection.collapsed(offset: 3),
      composing: TextRange(start: 0, end: 3),
    );

    await tester.sendKeyEvent(LogicalKeyboardKey.enter);
    expect(sent, isEmpty);
    debugDefaultTargetPlatformOverride = null;
  });

  testWidgets('Enter sends after an input method has committed its text', (
    tester,
  ) async {
    debugDefaultTargetPlatformOverride = TargetPlatform.macOS;
    addTearDown(() => debugDefaultTargetPlatformOverride = null);
    final (controller, sent) = await pumpComposer(
      tester,
      ComposerSendKey.enter,
    );
    controller.value = const TextEditingValue(
      text: '日本',
      selection: TextSelection.collapsed(offset: 2),
      composing: TextRange(start: 2, end: 2),
    );

    await tester.sendKeyEvent(LogicalKeyboardKey.enter);

    expect(sent, <String>['日本']);
  });

  testWidgets('the modifier setting sends only with Ctrl or Cmd', (
    tester,
  ) async {
    debugDefaultTargetPlatformOverride = TargetPlatform.linux;
    final (controller, sent) = await pumpComposer(
      tester,
      ComposerSendKey.modifierEnter,
    );
    controller.text = 'hi';

    await tester.sendKeyEvent(LogicalKeyboardKey.enter);
    expect(sent, isEmpty);

    await tester.sendKeyDownEvent(LogicalKeyboardKey.controlLeft);
    await tester.sendKeyEvent(LogicalKeyboardKey.enter);
    await tester.sendKeyUpEvent(LogicalKeyboardKey.controlLeft);
    expect(sent, <String>['hi']);
    debugDefaultTargetPlatformOverride = null;
  });

  test('phones keep their own return key', () {
    expect(ComposerSendKey.appliesTo(TargetPlatform.android), isFalse);
    expect(ComposerSendKey.appliesTo(TargetPlatform.iOS), isFalse);
    expect(ComposerSendKey.appliesTo(TargetPlatform.windows), isTrue);
    expect(ComposerSendKey.fromName('unknown'), ComposerSendKey.enter);
  });
}
