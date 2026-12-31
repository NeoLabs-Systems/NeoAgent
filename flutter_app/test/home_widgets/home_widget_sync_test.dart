import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/src/home_widgets/home_widget_bridge.dart';
import 'package:neoagent_flutter/src/home_widgets/home_widget_sync.dart';
import 'package:neoagent_flutter/src/mascot/mascot_mood.dart';

class _App extends ChangeNotifier {
  MascotMood mood = MascotMood.idle;
  HomeWidgetSession session = (
    backendUrl: 'https://agent.example.com',
    cookie: 'sid=1',
    agentId: 'main',
  );

  void show(MascotMood next) {
    mood = next;
    notifyListeners();
  }
}

void main() {
  const channel = MethodChannel('neoagent/home_widgets');
  late List<Map<Object?, Object?>> published;
  late _App app;

  Future<void> start(WidgetTester tester) async {
    published = <Map<Object?, Object?>>[];
    app = _App();
    tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(channel, (
      call,
    ) async {
      published.add(call.arguments as Map<Object?, Object?>);
      return null;
    });
    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
    final sync = HomeWidgetSync(
      source: app,
      mood: () => (app.mood, null),
      session: () => app.session,
    );
    addTearDown(() {
      sync.dispose();
      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
    });
    await tester.pump(const Duration(seconds: 1));
  }

  testWidgets('publishes the mood and the sign-in once', (tester) async {
    await start(tester);
    app.show(MascotMood.idle);
    await tester.pump(const Duration(seconds: 1));
    expect(published, <Object>[
      <String, Object?>{
        'mood': 'idle',
        'live': true,
        'backendUrl': 'https://agent.example.com',
        'sessionCookie': 'sid=1',
        'agentId': 'main',
      },
    ]);
  });

  testWidgets('gathers a burst of changes into one', (tester) async {
    await start(tester);
    for (var i = 0; i < 20; i++) {
      app.show(i.isEven ? MascotMood.listening : MascotMood.waiting);
      await tester.pump(const Duration(milliseconds: 10));
    }
    await tester.pump(const Duration(seconds: 1));
    expect(published, hasLength(2));
    expect(published.last['mood'], 'waiting');
  });

  testWidgets('tells at once that the app left the screen', (tester) async {
    await start(tester);
    app.show(MascotMood.working);
    tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
    await tester.pump();
    expect(published.last['mood'], 'working');
    expect(published.last['live'], false);
    final count = published.length;
    await tester.pump(const Duration(seconds: 1));
    expect(published.length, count);
  });

  testWidgets('signing out takes the sign-in from the widgets', (tester) async {
    await start(tester);
    app.session = (
      backendUrl: 'https://agent.example.com',
      cookie: '',
      agentId: '',
    );
    app.show(MascotMood.asleep);
    await tester.pump(const Duration(seconds: 1));
    expect(published.last['sessionCookie'], '');
    expect(published.last['mood'], 'asleep');
  });
}
