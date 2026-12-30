part of 'main.dart';

// ─── Canvases ──────────────────────────────────────────────────────────────
//
// What agents build beside the chat. The server keeps them and its page shows
// them; the app knows which there are, which one stands beside which chat, and
// passes on what the page asks for.

extension NeoAgentCanvases on NeoAgentController {
  static const String _shareKey = 'ui.canvasShare';

  void listenToCanvases(io.Socket socket) =>
      socket.on('canvas:changed', (dynamic data) {
        final payload = _jsonMap(data);
        if (payload['removed'] == true) {
          canvases.remove(payload['id']?.toString() ?? '');
        } else {
          final canvas = CanvasSummary.fromJson(payload);
          canvases.changed(canvas, place: _placeOf(canvas));
        }
        _notify();
      });

  Future<void> refreshCanvases() async {
    final response = await _backendClient.getMap(backendUrl, '/api/canvases');
    canvases.replaceAll(
      _decodeModelList(
        'canvases',
        response['canvases'],
        CanvasSummary.fromJson,
      ),
    );
  }

  // ── Which canvas stands where ──

  /// The chat or room on the chat page.
  String get _canvasPlace => activeRoomId ?? openChatSummary?.id ?? openChat.id;

  /// Where a canvas that just changed belongs. In a room every agent has a
  /// conversation of its own that the app does not know, so there it is the
  /// turn that worked on it.
  String? _placeOf(CanvasSummary canvas) {
    if (chats[canvas.conversationId] != null) return canvas.conversationId;
    return canvas.runs.contains(_roomRunId) ? activeRoomId : null;
  }

  CanvasSummary? get openCanvas => canvases.openIn(_canvasPlace);

  /// The canvases of this chat, and those its agents made elsewhere.
  ({List<CanvasSummary> here, List<CanvasSummary> elsewhere})
  get reachableCanvases {
    final place = _canvasPlace;
    final open = openCanvas?.id;
    final here = <CanvasSummary>[];
    final elsewhere = <CanvasSummary>[];
    final agents = switch (activeRoom) {
      final room? => <String>{for (final m in room.members) m.agentId},
      null => <String>{selectedAgentId ?? ''},
    };
    for (final canvas in canvases.ofAgents(agents)) {
      (canvas.conversationId == place || canvas.id == open ? here : elsewhere)
          .add(canvas);
    }
    return (here: here, elsewhere: elsewhere);
  }

  void openCanvasHere(String id) {
    canvases.open(id, _canvasPlace);
    _notify();
  }

  void closeCanvas() {
    canvases.close(_canvasPlace);
    _notify();
  }

  bool get canvasMinimized => canvases.isMinimized(_canvasPlace);

  void minimizeCanvas() {
    canvases.minimize(_canvasPlace);
    _notify();
  }

  /// The user has the newest version in front of them.
  void seeCanvas(CanvasSummary canvas) {
    if (!canvases.isNew(canvas)) return;
    canvases.see(canvas);
    _notify();
  }

  Future<void> deleteCanvas(String id) async {
    await _backendClient.deleteMap(backendUrl, _canvasPath(id));
    canvases.remove(id);
    _notify();
  }

  /// How much of the page's width the canvas takes.
  double get canvasShare => _prefs?.getDouble(_shareKey) ?? 0.58;

  Future<void> setCanvasShare(double share) async =>
      _prefs?.setDouble(_shareKey, share);

  // ── What its page needs ──

  static String _canvasPath(String id) =>
      '/api/canvases/${Uri.encodeComponent(id)}';

  /// The address of a canvas's page. It works once, within minutes, so that
  /// the page needs no sign-in of its own. [beside] says that the chat stands
  /// next to it.
  Future<Uri> canvasAddress(
    String id, {
    bool embedded = true,
    bool beside = false,
  }) async {
    final answer = await _backendClient.postMap(
      backendUrl,
      '${_canvasPath(id)}/ticket',
      const <String, dynamic>{},
    );
    final page = Uri.parse(answer['path'].toString());
    return _backendClient.resolveAssetUri(
      backendUrl,
      page
          .replace(
            queryParameters: <String, String>{
              ...page.queryParameters,
              'theme': _appBrightness.name,
              'lang': currentAppLanguage.code,
              if (embedded) 'embedded': beside ? 'beside' : '1',
            },
          )
          .toString(),
    );
  }

  Future<void> openCanvasInBrowser(CanvasSummary canvas) async {
    try {
      final address = await canvasAddress(canvas.id, embedded: false);
      await url_launcher.launchUrl(
        address,
        mode: url_launcher.LaunchMode.externalApplication,
      );
      seeCanvas(canvas);
    } catch (error) {
      showInlineError(friendlyErrorMessage(error));
    }
  }

  /// Saves a file of a canvas. [path] is from the canvas's page; anything but
  /// one of its exports is ignored.
  Future<void> saveCanvasFile(CanvasSummary canvas, String path) async {
    final files = '/canvas/${canvas.id}/export/';
    final file = Uri(path: '/canvas/${canvas.id}/').resolve(path);
    if (file.hasAuthority || !file.path.startsWith(files)) return;
    final download = await _backendClient.fetchFile(
      backendUrl,
      file.toString(),
      fallbackName: file.pathSegments.last,
    );
    await saveBytesFile(
      fileName: download.filename,
      bytes: download.bytes,
      mimeType: download.mimeType,
      dialogTitle: canvas.title,
    );
  }
}
