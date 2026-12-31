import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/main.dart';

import '../support/chat_backend.dart';

/// A picture of one pixel.
final Uint8List _picture = base64Decode(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==',
);

void main() {
  setUpAll(mockChatPlugins);

  late ChatBackend backend;
  late NeoAgentController controller;

  /// What is on the clipboard.
  String? text;
  Uint8List? picture;
  List<String> files = const <String>[];

  Future<void> show(WidgetTester tester) async {
    tester.view.physicalSize = const Size(1000, 1200);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    text = null;
    picture = null;
    files = const <String>[];
    final messenger =
        TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          ..setMockMethodCallHandler(
            const MethodChannel('pasteboard'),
            (call) async => switch (call.method) {
              'files' => files,
              'image' => picture,
              _ => null,
            },
          )
          ..setMockMethodCallHandler(
            SystemChannels.platform,
            (call) async => switch (call.method) {
              'Clipboard.hasStrings' => <String, dynamic>{
                'value': text != null,
              },
              'Clipboard.getData' => <String, dynamic>{'text': text},
              _ => null,
            },
          );
    addTearDown(() {
      messenger.setMockMethodCallHandler(SystemChannels.platform, null);
    });
    backend = ChatBackend()..chats.add(chatJson('home'));
    controller = await chatController(backend);
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: ListenableBuilder(
            listenable: controller,
            builder: (context, _) => ChatPanel(
              key: ValueKey<String>(controller.chatPageKey),
              controller: controller,
            ),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
  }

  Future<void> paste(WidgetTester tester) async {
    await tester.tap(find.byType(TextField));
    await tester.pump();
    final mac = debugDefaultTargetPlatformOverride == TargetPlatform.macOS;
    final modifier = mac
        ? LogicalKeyboardKey.metaLeft
        : LogicalKeyboardKey.controlLeft;
    await tester.sendKeyDownEvent(modifier);
    await tester.sendKeyEvent(LogicalKeyboardKey.keyV);
    await tester.sendKeyUpEvent(modifier);
    await tester.pumpAndSettle();
  }

  String typed(WidgetTester tester) =>
      tester.widget<TextField>(find.byType(TextField)).controller!.text;

  final desktops = TargetPlatformVariant(<TargetPlatform>{
    TargetPlatform.macOS,
    TargetPlatform.windows,
    TargetPlatform.linux,
  });

  testWidgets('a pasted picture is sent with the message', (tester) async {
    await show(tester);
    picture = _picture;
    await paste(tester);
    expect(find.text('image.png'), findsOneWidget);
    expect(find.byType(Image), findsWidgets);
    expect(typed(tester), isEmpty);

    await tester.enterText(find.byType(TextField), 'What is this?');
    await tester.pumpAndSettle();
    await tester.tap(find.byTooltip('Send'));
    await tester.pump();
    await tester.pump();
    expect(backend.uploads['image.png'], _picture);
    expect(backend.sent.single.task, 'What is this?');
    expect(backend.sent.single.attachmentIds, <String>['file-1']);
    expect(
      controller.openChat.messages.single.sharedAttachments.single.id,
      'file-1',
    );
    backend.sent.single.answer('A pixel');
    await tester.pumpAndSettle();
    expect(find.text('image.png'), findsOneWidget, reason: 'in the message');
  }, variant: desktops);

  testWidgets('a picture goes without a word', (tester) async {
    await show(tester);
    picture = _picture;
    await paste(tester);
    await tester.tap(find.byTooltip('Send'));
    await tester.pump();
    await tester.pump();
    expect(backend.sent.single.task, isEmpty);
    expect(backend.sent.single.attachmentIds, <String>['file-1']);
    backend.sent.single.answer('A pixel');
    await tester.pumpAndSettle();
  }, variant: desktops);

  testWidgets('text is pasted as text', (tester) async {
    await show(tester);
    text = 'Berlin';
    // Cells of a spreadsheet are a picture too.
    picture = _picture;
    await paste(tester);
    expect(typed(tester), 'Berlin');
    expect(find.text('image.png'), findsNothing);
  }, variant: desktops);

  testWidgets('a copied file is attached, not its name', (tester) async {
    await show(tester);
    text = 'plan.pdf';
    files = const <String>['/Users/me/plan.pdf'];
    await paste(tester);
    expect(find.text('plan.pdf'), findsOneWidget);
    expect(typed(tester), isEmpty);
  }, variant: desktops);

  testWidgets('a message whose file does not get through stays', (
    tester,
  ) async {
    await show(tester);
    picture = _picture;
    await paste(tester);
    await tester.enterText(find.byType(TextField), 'Look');
    backend.uploadError = Exception('no way');
    await tester.pumpAndSettle();
    await tester.tap(find.byTooltip('Send'));
    await tester.pumpAndSettle();
    expect(backend.sent, isEmpty);
    expect(typed(tester), 'Look');
    expect(find.text('image.png'), findsOneWidget);
    expect(find.byType(SnackBar), findsOneWidget);
  });
}
