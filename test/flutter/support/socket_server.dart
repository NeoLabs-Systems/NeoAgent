import 'dart:async';
import 'dart:convert';
import 'dart:io';

/// A Socket.IO server on this machine, as far as the app talks to one.
class SocketServer {
  SocketServer._(this._http) {
    _http.listen((request) async {
      if (!WebSocketTransformer.isUpgradeRequest(request)) {
        request.response.statusCode = HttpStatus.notFound;
        return request.response.close();
      }
      _serve(await WebSocketTransformer.upgrade(request));
    });
  }

  static Future<SocketServer> start() async =>
      SocketServer._(await HttpServer.bind(InternetAddress.loopbackIPv4, 0));

  final HttpServer _http;
  WebSocket? _client;
  final StreamController<Map<String, dynamic>> _messages =
      StreamController<Map<String, dynamic>>();

  /// The messages of the chats, in the order they arrive.
  late final StreamIterator<Map<String, dynamic>> messages =
      StreamIterator<Map<String, dynamic>>(_messages.stream);

  /// Whether a message that arrives is confirmed.
  bool confirms = true;

  String get url => 'http://127.0.0.1:${_http.port}';

  void _serve(WebSocket client) {
    _client = client;
    client
      ..add(
        '0{"sid":"s","upgrades":[],"pingInterval":60000,"pingTimeout":60000}',
      )
      ..listen((packet) {
        if (packet == '40') client.add('40{"sid":"s"}');
        final event = RegExp(r'^42(\d*)(\[.*)$').firstMatch('$packet');
        if (event == null) return;
        final args = jsonDecode(event.group(2)!) as List<dynamic>;
        if (args.first != 'agent:run') return;
        _messages.add(args[1] as Map<String, dynamic>);
        if (confirms) client.add('43${event.group(1)}[]');
      });
  }

  /// The connection breaks; the app comes back by itself.
  Future<void> drop() async => _client?.close();

  Future<void> stop() async {
    await _client?.close();
    await _http.close(force: true);
  }
}
