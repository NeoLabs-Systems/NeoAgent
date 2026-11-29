import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:neoagent_flutter/src/backend_client.dart';
import 'package:neoagent_flutter/src/network/app_http_client.dart';
import 'package:neolabs_flutter/neolabs_flutter.dart';

import '../support/scripted_http_client.dart';

void main() {
  test(
    'the export posts the identity and keeps the server file name',
    () async {
      final http = ScriptedHttpClient(
        (method, uri, body) => HttpResponseData(
          statusCode: 200,
          body: '{"userId":2}',
          bodyBytes: Uint8List.fromList(utf8.encode('{"userId":2}')),
          headers: const <String, String>{
            'content-type': 'application/json; charset=utf-8',
            'content-disposition':
                'attachment; filename="neoagent-data-export-2.json"',
          },
        ),
      );
      final file = await BackendClient(httpClient: http)
          .accountApi('http://localhost:3333')
          .exportData(const NeoIdentity(password: 'pw', code: ' 123456 '));

      final sent = http.requests.single;
      expect(sent.$1, 'POST');
      expect(sent.$2.path, '/api/account/export');
      expect(jsonDecode(sent.$3! as String), <String, dynamic>{
        'currentPassword': 'pw',
        'code': '123456',
      });
      expect(file.filename, 'neoagent-data-export-2.json');
      expect(utf8.decode(file.bytes), '{"userId":2}');
    },
  );

  test('a refused password is not an expired session; a bare 401 is', () async {
    var expired = 0;
    var answer = <String, dynamic>{
      'error': 'Current password is incorrect.',
      'code': 'WRONG_PASSWORD',
    };
    final client = BackendClient(
      httpClient: ScriptedHttpClient(
        (method, uri, body) => jsonResponse(401, answer),
      ),
    )..onSessionExpired = () => expired += 1;
    final api = client.accountApi('http://localhost:3333');

    await expectLater(
      api.deleteAccount(const NeoIdentity(password: 'bad')),
      throwsA(
        isA<BackendException>().having((e) => e.code, 'code', 'WRONG_PASSWORD'),
      ),
    );
    expect(expired, 0);

    answer = <String, dynamic>{'error': 'Unauthorized'};
    await expectLater(api.sessions(), throwsA(isA<BackendException>()));
    expect(expired, 1);
  });
}
