import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/features/computer_devices/add_computer_sheet.dart';

void main() {
  testWidgets('shows the command, then the machine once it connects', (tester) async {
    var status = 'pending';
    var connected = 0;
    final expires = DateTime.now().toUtc().add(const Duration(minutes: 5));
    final stamp = expires.toIso8601String().substring(0, 19).replaceFirst('T', ' ');
    await tester.pumpWidget(MaterialApp(
      home: Scaffold(
        body: AddComputerSheet(
          start: () async => <String, dynamic>{
            'code': 'abc123',
            'expiresAt': stamp,
            'command': 'neoagent connect https://agent.test abc123',
            'installCommand': 'bash <(curl -fsSL https://x/install.sh) connect https://agent.test abc123',
          },
          status: (code) async => <String, dynamic>{
            'status': status,
            if (status == 'used') 'device': <String, dynamic>{'name': 'build-box'},
          },
          onConnected: () => connected++,
        ),
      ),
    ));
    await tester.pump();
    expect(find.textContaining('install.sh) connect https://agent.test abc123'), findsOneWidget);
    expect(find.textContaining('code expires in 4:'), findsOneWidget);

    await tester.tap(find.text('Has neoagent'));
    await tester.pump();
    expect(find.text('neoagent connect https://agent.test abc123'), findsOneWidget);

    status = 'used';
    await tester.pump(const Duration(seconds: 3));
    await tester.pump();
    expect(find.text('build-box is connected'), findsOneWidget);
    expect(connected, 1);
  });

  testWidgets('offers a new code once the old one expired', (tester) async {
    var starts = 0;
    await tester.pumpWidget(MaterialApp(
      home: Scaffold(
        body: AddComputerSheet(
          start: () async {
            starts++;
            return <String, dynamic>{'code': 'c$starts', 'command': 'neoagent connect s c$starts'};
          },
          status: (code) async => <String, dynamic>{'status': 'expired'},
          onConnected: () {},
        ),
      ),
    ));
    await tester.pump();
    await tester.pump(const Duration(seconds: 3));
    expect(find.text('That code expired before it was used.'), findsOneWidget);
    await tester.tap(find.text('New code'));
    await tester.pump();
    expect(starts, 2);
    expect(find.textContaining('neoagent connect s c2'), findsOneWidget);
    await tester.pumpWidget(const SizedBox());
  });
}
