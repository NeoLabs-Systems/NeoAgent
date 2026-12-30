import 'package:flutter/foundation.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/generation_stats.dart';
import 'package:neolabs_flutter/neolabs_flutter.dart' show NeoDownload;
import 'package:webview_flutter_platform_interface/webview_flutter_platform_interface.dart';

import '../support/canvas_web_view.dart';
import '../support/chat_backend.dart';

const Size _desktop = Size(1440, 900);
const Size _phone = Size(390, 844);

class _Backend extends ChatBackend {
  final List<String> fetched = <String>[];

  @override
  Future<NeoDownload> fetchFile(
    String baseUrl,
    String path, {
    required String fallbackName,
  }) async {
    fetched.add(path);
    throw StateError('No file in a test');
  }
}

/// The app on [size] with one more chat than the main one.
class _App {
  _App(this.tester, this.backend, this.controller, this.events);

  static Future<_App> start(
    WidgetTester tester,
    Size size, {
    List<Map<String, dynamic>> canvases = const <Map<String, dynamic>>[],
  }) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);
    mockChatPlugins();
    final backend = _Backend()
      ..canvases.addAll(canvases)
      ..chats.addAll(<Map<String, dynamic>>[
        chatJson('home', title: 'Home'),
        chatJson('trip', title: 'Trip to Rome'),
      ]);
    final controller = await chatController(backend)
      ..backendUrl = 'https://neo.example';
    await controller.refreshCanvases();
    final app = _App(tester, backend, controller, ServerEvents(controller));
    await tester.pumpWidget(
      MaterialApp(
        home: ListenableBuilder(
          listenable: controller,
          builder: (context, _) => HomeView(controller: controller),
        ),
      ),
    );
    await app.settle();
    return app;
  }

  final WidgetTester tester;
  final _Backend backend;
  final NeoAgentController controller;
  final ServerEvents events;

  Future<void> settle() async {
    // The spinner of a page that loads never settles.
    for (var i = 0; i < 8; i++) {
      await tester.pump(const Duration(milliseconds: 100));
    }
  }

  Future<void> changed(Map<String, dynamic> canvas) async {
    events.send('canvas:changed', canvas);
    await settle();
  }

  Future<void> tap(Finder finder) async {
    await tester.tap(finder);
    await settle();
  }

  Finder get button => find.byTooltip('Canvases');

  /// Whether the button says there is something new to look at.
  bool get marked => tester
      .widget<Badge>(find.descendant(of: button, matching: find.byType(Badge)))
      .isLabelVisible;

  TextEditingController get composer => tester
      .widget<TextField>(
        find.byWidgetPredicate(
          (widget) =>
              widget is TextField &&
              widget.decoration?.hintText == controller.chatComposerHint,
        ),
      )
      .controller!;
}

final Finder _page = find.byWidgetPredicate(
  (widget) => widget.runtimeType.toString() == 'CanvasPage',
);

void main() {
  late CanvasWebViews web;

  setUp(() => WebViewPlatform.instance = web = CanvasWebViews());

  testWidgets('what the agent builds opens beside the chat', (tester) async {
    final app = await _App.start(tester, _desktop);
    expect(app.button, findsNothing);
    expect(_page, findsNothing);

    await app.changed(canvasJson('tray', title: 'Desk tray', version: 0));
    expect(_page, findsOneWidget);
    expect(web.last.addresses.single.path, '/canvas/tray/');
    expect(web.last.addresses.single.queryParameters, <String, String>{
      'ticket': '1',
      'theme': 'light',
      'lang': 'en',
      'embedded': 'beside',
    });
    final chat = tester.getRect(find.byType(ChatPanel));
    final pane = tester.getRect(_page);
    expect(chat.right, lessThanOrEqualTo(pane.left));
    expect(pane.right, _desktop.width);

    // A new version is the page's own business.
    await app.changed(canvasJson('tray', title: 'Desk tray', version: 1));
    expect(web.made, hasLength(1));
    expect(web.last.addresses, hasLength(1));
    expect(app.marked, isFalse);
  });

  testWidgets('a closed canvas stays closed until the user opens it', (
    tester,
  ) async {
    final app = await _App.start(tester, _desktop);
    await app.changed(canvasJson('tray', title: 'Desk tray'));

    web.last.say('{"type":"close"}');
    await app.settle();
    expect(_page, findsNothing);

    await app.changed(canvasJson('tray', title: 'Desk tray', version: 2));
    expect(_page, findsNothing);
    expect(app.marked, isTrue);

    await app.tap(app.button);
    await app.tap(find.text('Desk tray'));
    expect(_page, findsOneWidget);
    expect(app.marked, isFalse);
  });

  testWidgets('a minimized canvas comes back as it was', (tester) async {
    final app = await _App.start(tester, _desktop);
    await app.changed(canvasJson('tray', title: 'Desk tray'));
    final chat = find.byType(ChatPanel);
    final narrow = tester.getSize(chat).width;

    web.last.say('{"type":"minimize"}');
    await app.settle();
    expect(tester.getSize(chat).width, greaterThan(narrow + 300));
    expect(tester.getTopLeft(_page).dx, greaterThanOrEqualTo(_desktop.width));

    // What comes in the meantime does not push itself in front.
    await app.changed(canvasJson('tray', title: 'Desk tray', version: 2));
    await app.changed(canvasJson('lid', title: 'Lid'));
    expect(tester.getSize(chat).width, greaterThan(narrow + 300));
    expect(app.marked, isTrue);

    await app.tap(find.byTooltip('Look at Desk tray'));
    expect(tester.getSize(chat).width, narrow);
    expect(app.controller.openCanvas?.id, 'tray');
  });

  testWidgets('minimizing does not load the page anew', (tester) async {
    final app = await _App.start(tester, _desktop);
    await app.changed(canvasJson('tray', title: 'Desk tray'));
    web.last.say('{"type":"minimize"}');
    await app.settle();
    await app.tap(find.byTooltip('Look at Desk tray'));
    expect(web.made, hasLength(1));
    expect(web.last.addresses, hasLength(1));
  });

  for (final size in const <Size>[_desktop, _phone]) {
    testWidgets('the message opens what it built, ${size.width} wide', (
      tester,
    ) async {
      final app = await _App.start(tester, size);
      const run = <String, dynamic>{
        'runId': 'r1',
        'conversationId': 'home',
        'agentId': 'neo',
        'triggerSource': 'web',
      };
      final card = find.descendant(
        of: find.byType(ChatPanel),
        matching: find.text('Desk tray'),
      );
      app.events.send('run:start', run);
      await app.settle();
      expect(card, findsNothing);

      // There from the moment the agent begins.
      final tray = canvasJson(
        'tray',
        title: 'Desk tray',
        version: 0,
        runs: <String>['r1'],
      );
      await app.changed(tray);
      expect(card, findsOneWidget);
      expect(find.text('In progress'), findsOneWidget);
      if (size == _desktop) {
        web.last.say('{"type":"close"}');
        await app.settle();
      }

      app.events
        ..send('run:assistant_interim', <String, dynamic>{
          ...run,
          'content': 'On it.',
        })
        ..send('run:complete', <String, dynamic>{...run, 'content': 'Done.'});
      await app.settle();
      expect(find.text('In progress'), findsNothing);
      expect(card, findsOneWidget, reason: 'once, under the last message');

      await app.tap(card);
      expect(_page, findsOneWidget);
      expect(web.last.addresses.single.path, '/canvas/tray/');
      if (size == _phone) expect(tester.getSize(_page), _phone);
    });
  }

  testWidgets('a canvas waits in the chat it belongs to', (tester) async {
    final app = await _App.start(
      tester,
      _desktop,
      canvases: <Map<String, dynamic>>[
        canvasJson('old', title: 'Old poster', kind: 'design'),
      ],
    );
    await app.changed(
      canvasJson('map', title: 'City map', conversationId: 'trip'),
    );
    expect(_page, findsNothing);

    await app.tap(app.button);
    expect(find.text('In this chat'), findsOneWidget);
    expect(find.text('From other chats'), findsOneWidget);
    await app.tap(app.button);

    await app.controller.openChatById('trip');
    await app.settle();
    expect(_page, findsOneWidget);
    expect(web.last.addresses.single.path, '/canvas/map/');

    // One from another chat can stand here, too, and gets a tab.
    await app.tap(app.button);
    await app.tap(find.text('Old poster'));
    expect(web.last.addresses.single.path, '/canvas/old/');
    await app.tap(find.text('City map'));
    expect(app.controller.openCanvas?.id, 'map');
  });

  testWidgets('a mention goes on in the message field', (tester) async {
    final app = await _App.start(tester, _desktop);
    await app.changed(canvasJson('tray', title: 'Desk tray'));

    web.last.say('{"type":"mention","text":"Desk tray, lid in line 4: "}');
    await app.settle();
    expect(app.composer.text, 'Desk tray, lid in line 4: ');
    expect(app.composer.selection.baseOffset, app.composer.text.length);
    expect(_page, findsOneWidget);
  });

  testWidgets('only files of the canvas itself are saved', (tester) async {
    final app = await _App.start(tester, _desktop);
    await app.changed(canvasJson('tray', title: 'Desk tray'));

    for (final path in const <String>[
      '/api/account/export',
      '../other/export/stl',
      'https://example.com/canvas/tray/export/stl',
      'state',
    ]) {
      web.last.say('{"type":"save","path":"$path"}');
      await app.settle();
    }
    expect(app.backend.fetched, isEmpty);

    web.last.say('{"type":"save","path":"export/stl?version=3&part=lid"}');
    await app.settle();
    expect(app.backend.fetched, <String>[
      '/canvas/tray/export/stl?version=3&part=lid',
    ]);
    expect(find.byType(SnackBar), findsOneWidget);
  });

  testWidgets('the page is opened anew when its access ran out', (
    tester,
  ) async {
    final app = await _App.start(tester, _desktop);
    await app.changed(canvasJson('tray', title: 'Desk tray'));

    // Right after opening, another address would not help.
    web.last.say('{"type":"expired"}');
    await app.settle();
    expect(_page, findsNothing);
    await app.tap(find.text('Try again'));
    expect(web.last.addresses.single.queryParameters['ticket'], '2');

    await tester.pump(const Duration(seconds: 6));
    web.last.say('{"type":"expired"}');
    await app.settle();
    expect(web.last.addresses.last.queryParameters['ticket'], '3');
  });

  testWidgets('a link out of the page does not replace it', (tester) async {
    final app = await _App.start(tester, _desktop);
    await app.changed(canvasJson('tray', title: 'Desk tray'));
    final page = web.last.addresses.single;

    expect(await web.last.follow('$page'), NavigationDecision.navigate);
    expect(
      await web.last.follow('about:srcdoc', isMainFrame: false),
      NavigationDecision.navigate,
    );
    expect(
      await web.last.follow('intent://example'),
      NavigationDecision.prevent,
    );
  });

  testWidgets('the line between chat and canvas can be dragged', (
    tester,
  ) async {
    final app = await _App.start(tester, _desktop);
    await app.changed(canvasJson('tray', title: 'Desk tray'));
    final before = tester.getSize(_page).width;

    final line = tester.getTopLeft(_page) + const Offset(-4, 300);
    await tester.dragFrom(line, const Offset(100, 0));
    await app.settle();
    expect(tester.getSize(_page).width, moreOrLessEquals(before - 100));

    // Neither side can be pushed away.
    final now = tester.getTopLeft(_page) + const Offset(-4, 300);
    await tester.dragFrom(now, const Offset(-1200, 0));
    await app.settle();
    expect(tester.getSize(find.byType(ChatPanel)).width, greaterThan(340));
  });

  testWidgets('the line under the message field fits beside a canvas', (
    tester,
  ) async {
    final app = await _App.start(tester, _desktop);
    final hint = find.textContaining('↵');
    expect(hint, findsOneWidget);
    app.controller.openChat.run = RunActivity(runId: 'run')
      ..generation = const GenerationStats(
        runId: 'run',
        tokensPerSecond: 42,
        cacheHitRate: 0.8,
      );
    await app.changed(canvasJson('tray', title: 'Desk tray'));
    // Too wide a row would throw here.
    expect(hint, findsNothing);
  }, variant: TargetPlatformVariant.only(TargetPlatform.macOS));

  testWidgets('a deleted canvas is gone from every list', (tester) async {
    final app = await _App.start(tester, _desktop);
    await app.changed(canvasJson('tray', title: 'Desk tray'));

    await app.tap(app.button);
    await app.tap(find.byTooltip('Delete'));
    expect(find.text('Delete Desk tray?'), findsOneWidget);
    await app.tap(find.text('Delete'));
    expect(app.backend.requests, contains('DELETE /api/canvases/tray'));
    expect(_page, findsNothing);
    expect(app.button, findsNothing);
  });

  testWidgets('a phone shows a canvas on a screen of its own', (tester) async {
    final app = await _App.start(tester, _phone);
    await app.changed(canvasJson('tray', title: 'Desk tray'));
    expect(_page, findsNothing);
    expect(app.marked, isTrue);

    await app.tap(app.button);
    await app.tap(find.text('Desk tray'));
    expect(tester.getSize(_page), _phone);
    // There is no chat beside it that could have the room.
    expect(web.last.addresses.single.queryParameters['embedded'], '1');

    web.last.say('{"type":"mention","text":"Desk tray, lid in line 4: "}');
    await app.settle();
    expect(_page, findsNothing);
    expect(app.composer.text, 'Desk tray, lid in line 4: ');
  });
}
