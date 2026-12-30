import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/main.dart';

import '../support/chat_backend.dart';

// Its own file, because a web view that was set once stays for all tests of one.
void main() {
  testWidgets('without a web view a canvas opens in the browser', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1440, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);
    mockChatPlugins();
    final opened = <Uri>[];
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
      const MethodChannel('plugins.flutter.io/url_launcher'),
      (call) async {
        if (call.method == 'launch') {
          opened.add(Uri.parse('${(call.arguments as Map)['url']}'));
        }
        return true;
      },
    );
    final backend = ChatBackend()..chats.add(chatJson('home', title: 'Home'));
    final controller = await chatController(backend)
      ..backendUrl = 'https://neo.example';
    await tester.pumpWidget(
      MaterialApp(
        home: ListenableBuilder(
          listenable: controller,
          builder: (context, _) => HomeView(controller: controller),
        ),
      ),
    );
    Future<void> settle() async {
      for (var i = 0; i < 6; i++) {
        await tester.pump(const Duration(milliseconds: 100));
      }
    }

    await settle();
    final width = tester.getSize(find.byType(ChatPanel)).width;
    ServerEvents(controller)
        .send('canvas:changed', canvasJson('tray', title: 'Desk tray'));
    await settle();
    // Nothing opens by itself, and the chat keeps its room.
    expect(opened, isEmpty);
    expect(tester.getSize(find.byType(ChatPanel)).width, width);

    await tester.tap(find.byTooltip('Canvases'));
    await settle();
    await tester.tap(find.text('Desk tray'));
    await settle();
    expect(opened.single.path, '/canvas/tray/');
    expect(opened.single.queryParameters['ticket'], isNotEmpty);
    expect(opened.single.queryParameters, isNot(contains('embedded')));
  });
}
