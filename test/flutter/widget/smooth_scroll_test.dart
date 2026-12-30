import 'package:flutter/gestures.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/src/smooth_scroll.dart';

void main() {
  testWidgets('what is added above moves nothing and stops no movement', (
    tester,
  ) async {
    final controller = SmoothScrollController(initialScrollOffset: 600);
    addTearDown(controller.dispose);
    Future<void> pump(double above) => tester.pumpWidget(
      Directionality(
        textDirection: TextDirection.ltr,
        child: ListView(
          controller: controller,
          children: <Widget>[
            Column(
              children: <Widget>[
                SizedBox(height: above),
                const SizedBox(height: 1000),
                const Text('here'),
                const SizedBox(height: 2000),
              ],
            ),
          ],
        ),
      ),
    );
    double here() => tester.getTopLeft(find.text('here')).dy;

    await pump(0);
    final before = here();
    controller.growsAbove();
    await pump(500);
    expect(here(), before);

    final pointer = TestPointer(1, PointerDeviceKind.mouse)
      ..hover(const Offset(100, 100));
    await tester.sendEventToBinding(pointer.scroll(const Offset(0, -200)));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 40));
    controller.growsAbove();
    await pump(900);
    await tester.pumpAndSettle();
    expect(here(), closeTo(before + 200, .1));
  });
}
