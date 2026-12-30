import 'package:flutter/rendering.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:neoagent_flutter/main.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/health_bridge.dart';
import 'package:neoagent_flutter/src/markdown/app_markdown.dart';
import 'package:neolabs_flutter/neolabs_flutter.dart' show NeoLabsTheme;
import 'package:neoagent_flutter/src/theme/palette.dart';

const String _everything = '''
# Heading one

## Heading two

### Heading three

#### Heading four

Body with **strong**, *slanted*, ~~struck~~, `inline code` and a [link](https://example.com).

- bullet item
- [x] done item

1. numbered item

> quoted text

| Head | Other |
| --- | --- |
| cell | value |

```
code block
```

---
''';

/// Every piece of text on the screen with the color it is painted in.
Map<String, Color> _inks(WidgetTester tester, Finder within) {
  final inks = <String, Color>{};
  void collect(InlineSpan span, Color? inherited) {
    final color = span.style?.color ?? inherited;
    if (span is! TextSpan) return;
    final text = span.text?.trim() ?? '';
    if (text.isNotEmpty) inks[text] = color!;
    for (final child in span.children ?? const <InlineSpan>[]) {
      collect(child, color);
    }
  }

  for (final render in tester.renderObjectList(
    find.descendant(of: within, matching: find.byType(RichText)),
  )) {
    collect((render as RenderParagraph).text, null);
  }
  return inks;
}

double _contrast(Color a, Color b) {
  final x = a.computeLuminance() + 0.05;
  final y = b.computeLuminance() + 0.05;
  return x > y ? x / y : y / x;
}

const List<String> _texts = <String>[
  'Heading one',
  'Heading two',
  'Heading three',
  'Heading four',
  'strong',
  'slanted',
  'struck',
  'inline code',
  'link',
  '•',
  'bullet item',
  '1.',
  'quoted text',
  'Head',
  'cell',
  'code block',
];

void main() {
  for (final brightness in Brightness.values) {
    final palette = paletteFor(brightness);

    Future<void> pump(WidgetTester tester, Widget child) async {
      tester.view.physicalSize = const Size(1000, 2400);
      tester.view.devicePixelRatio = 1;
      tester.platformDispatcher.platformBrightnessTestValue = brightness;
      addTearDown(tester.view.reset);
      addTearDown(tester.platformDispatcher.clearAllTestValues);
      await tester.pumpWidget(
        MaterialApp(
          theme: NeoLabsTheme.build(brightness, palette: palette),
          home: Scaffold(body: child),
        ),
      );
      await tester.pumpAndSettle();
    }

    testWidgets('${brightness.name}: every element is readable', (
      tester,
    ) async {
      await pump(tester, const AppMarkdown(_everything));

      final inks = _inks(tester, find.byType(AppMarkdown));
      expect(inks.keys, containsAll(_texts));
      for (final MapEntry(key: text, value: ink) in inks.entries) {
        for (final surface in <Color>[palette.bgCard, palette.bgTertiary]) {
          expect(_contrast(ink, surface), greaterThan(4.5), reason: text);
        }
      }
    });

    testWidgets('${brightness.name}: both chat bubbles color all of it', (
      tester,
    ) async {
      final controller =
          NeoAgentController(
              backendClient: BackendClient(),
              healthBridge: HealthBridge(),
            )
            ..chatMessages = <ChatEntry>[
              for (final role in <String>['user', 'assistant'])
                ChatEntry(
                  id: role,
                  role: role,
                  content: _everything,
                  platform: 'web',
                  createdAt: DateTime.utc(2026, 8, 9, 10),
                ),
            ];
      addTearDown(controller.dispose);
      await pump(tester, ChatPanel(controller: controller));

      final bubbles = find.byType(AppMarkdown);
      expect(bubbles, findsNWidgets(2));
      for (final (index, ink) in <Color>[
        palette.onAccent,
        palette.textPrimary,
      ].indexed) {
        final inks = _inks(tester, bubbles.at(index));
        expect(inks.keys, containsAll(_texts));
        expect(inks.values.toSet(), <Color>{ink});
      }
    });
  }

  testWidgets('an image waits for a tap instead of loading', (tester) async {
    await tester.pumpWidget(
      const MaterialApp(
        home: Scaffold(
          body: AppMarkdown('![A chart](https://example.com/a.png?secret=1)'),
        ),
      ),
    );

    expect(find.text('A chart · example.com'), findsOneWidget);
    expect(find.byType(Image), findsNothing);
  });

  testWidgets('a tapped link is handed on', (tester) async {
    final opened = <String>[];
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: AppMarkdown(
            '[docs](https://example.com/docs)',
            onOpenLink: opened.add,
          ),
        ),
      ),
    );

    await tester.tap(find.text('docs', findRichText: true));
    expect(opened, <String>['https://example.com/docs']);
  });
}
