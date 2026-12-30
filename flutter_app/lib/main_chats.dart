part of 'main.dart';

// ─── Chats ─────────────────────────────────────────────────────────────────
//
// An agent has a main chat and any number of further ones. The controller
// holds every chat it has met as a [ChatSession] and shows one of them, or a
// room. The list with its live state comes from the server.

extension NeoAgentChats on NeoAgentController {
  static const String _openChatPrefsKey = 'ui.openChatId';
  static const int _historyPageSize = 20;

  // ── Which chat is which ──

  /// The chat on screen, or the one behind the open room.
  ChatSession get openChat {
    final agentId = selectedAgentId ?? '';
    final open = _openChat;
    if (open != null && open.agentId == agentId) return open;
    return _openChat = mainChatOf(agentId);
  }

  ChatSummary? get openChatSummary => summaryOf(openChat);

  ChatSummary? summaryOf(ChatSession chat) =>
      chat.main ? chats.mainOf(chat.agentId) : chats[chat.id];

  ChatSession mainChatOf(String agentId) {
    for (final chat in _sessions) {
      if (chat.main && (chat.agentId == agentId || chat.agentId.isEmpty)) {
        // The first one was made before the agents were known.
        return chat..agentId = agentId;
      }
    }
    final chat = ChatSession(agentId: agentId, main: true);
    _sessions.add(chat);
    return chat;
  }

  /// The chat that shows a conversation, or null for one no chat shows: a
  /// messenger's, a room's, a routine's.
  ChatSession? chatOfConversation(String? id) {
    if (id == null || id.isEmpty || chats.isEmpty) {
      return mainChatOf(selectedAgentId ?? '');
    }
    for (final chat in _sessions) {
      if (chat.id == id) return chat;
    }
    final summary = chats[id];
    if (summary == null) return null;
    if (summary.main) return mainChatOf(summary.agentId);
    final chat = ChatSession(agentId: summary.agentId, id: id, main: false);
    _sessions.add(chat);
    return chat;
  }

  /// What a chat is called. The main chat's name says which one it is.
  String chatTitle(ChatSummary? chat) {
    if (chat == null) return appStrings.newChat;
    return chat.title.ifEmpty(
      chat.main ? appStrings.mainChat : appStrings.newChat,
    );
  }

  /// A chat's name among the chats of all agents.
  String chatTitleWithAgent(ChatSummary chat) =>
      agentProfiles.length < 2 || chat.agentId == selectedAgentId
      ? chatTitle(chat)
      : '${chatTitle(chat)} · ${agentLabelFor(chat.agentId)}';

  /// Chats that wait for the user and are not on screen.
  List<ChatSummary> get chatsWaitingElsewhere {
    final open = chatOnScreen ? openChatSummary?.id : null;
    return chats.waiting.where((chat) => chat.id != open).toList();
  }

  bool get isChatPage => selectedSection == AppSection.chat;

  bool get chatOnScreen => isChatPage && activeRoomId == null;

  /// Whether a chat has something the user has not seen.
  bool isChatUnread(ChatSummary chat) =>
      chat.unread ||
      _sessions.any(
        (session) =>
            session.error != null && summaryOf(session)?.id == chat.id,
      );

  /// Identifies what the chat page shows; every chat and room has a page of
  /// its own.
  String get chatPageKey => activeRoomId ?? openChat.key;

  ChatView get openChatView => switch (activeRoomId) {
    final roomId? => _roomView(roomId),
    null => openChat.view,
  };

  ChatView _roomView(String roomId) =>
      _roomViews.putIfAbsent(roomId, ChatView.new);

  // ── Rooms in the list ──

  bool isRoomUnread(String id) => _unreadRoomIds.contains(id);
  bool isRoomWorking(String id) => _workingRoomIds.contains(id);

  /// Keeps the rooms' rows current; the open room's page has listeners of its
  /// own.
  void _listenToRoomList(io.Socket socket) {
    void on(String event, void Function(String roomId, bool byAgent) handle) =>
        socket.on(event, (dynamic data) {
          final payload = _jsonMap(data);
          handle(
            payload['roomId']?.toString() ?? '',
            (payload['agentId']?.toString() ?? '').isNotEmpty,
          );
          _notify();
        });
    on('room:turn', (id, _) => _workingRoomIds.add(id));
    on('room:turn_failed', (id, _) => _workingRoomIds.remove(id));
    on('room:idle', (id, _) => _workingRoomIds.remove(id));
    on('room:message', (id, byAgent) {
      rooms = <RoomItem>[
        for (final room in rooms) room.id == id ? room.spokenIn() : room,
      ];
      if (byAgent && (activeRoomId != id || !isChatPage)) {
        _unreadRoomIds.add(id);
      }
    });
  }

  // ── The list ──

  Future<void> refreshChats() async {
    final response = await _backendClient.getMap(backendUrl, '/api/chats');
    chats.replaceAll(
      _decodeModelList('chats', response['chats'], ChatSummary.fromJson),
    );
    _followRuns();
  }

  void _applyChatChanges(Map<String, dynamic> payload) {
    chats.put(
      _decodeModelList('chats', payload['chats'], ChatSummary.fromJson),
    );
    for (final id in _jsonList(payload['deleted'])) {
      _forgetChat(id.toString());
    }
    _followRuns();
    markOpenChatRead();
    _notify();
  }

  void _forgetChat(String id) {
    chats.remove(id);
    if (_openChat?.id == id) _openChat = null;
    _sessions.removeWhere((chat) => chat.id == id);
    _persistOpenChat();
  }

  void _clearChats() {
    chats.clear();
    _sessions.clear();
    _openChat = null;
    _openChatRestored = false;
    _roomViews.clear();
    _unreadRoomIds.clear();
    _workingRoomIds.clear();
    _approvals.clear();
    _setAsideApprovalIds.clear();
    unawaited(_prefs?.remove(_openChatPrefsKey));
  }

  void _persistOpenChat() {
    final id = _openChat?.id ?? '';
    unawaited(
      id.isEmpty
          ? _prefs?.remove(_openChatPrefsKey)
          : _prefs?.setString(_openChatPrefsKey, id),
    );
  }

  /// Opens the chat that was open when the app was last closed.
  void _restoreOpenChat() {
    if (_openChatRestored) return;
    _openChatRestored = true;
    final summary = chats[_prefs?.getString(_openChatPrefsKey)];
    if (summary == null || summary.agentId != selectedAgentId) return;
    _openChat = chatOfConversation(summary.id);
  }

  // ── Opening and changing ──

  Future<void> openChatById(String id) async {
    final chat = chatOfConversation(id);
    if (chat != null) await _showChat(chat);
  }

  /// Opens an empty chat with the selected agent. The server hears of it with
  /// its first message, so one that is left empty leaves nothing behind.
  Future<void> openNewChat() {
    final agentId = selectedAgentId ?? '';
    var chat = _sessions
        .where((chat) => chat.isNew && chat.agentId == agentId)
        .firstOrNull;
    if (chat == null) {
      chat = ChatSession(agentId: agentId, main: false)..loaded = true;
      _sessions.add(chat);
    }
    return _showChat(chat);
  }

  Future<void> showMainChat() => _showChat(mainChatOf(selectedAgentId ?? ''));

  Future<void> _showChat(ChatSession chat) async {
    if (selectedSection != AppSection.chat) {
      setSelectedSection(AppSection.chat);
    }
    if (chat.agentId != (selectedAgentId ?? '')) {
      return switchAgent(chat.agentId, chat: chat);
    }
    _leaveRoom();
    _openChat = chat;
    errorMessage = chat.error;
    chat.error = null;
    _persistOpenChat();
    markOpenChatRead();
    _notify();
    if (!chat.loaded) await _loadChat(chat);
  }

  /// Tells the server the user has seen the open chat, when they have.
  void markOpenChatRead() {
    if (isChatPage) _unreadRoomIds.remove(activeRoomId);
    final chat = openChatSummary;
    final lifecycle = WidgetsBinding.instance.lifecycleState;
    final visible =
        lifecycle == null ||
        lifecycle == AppLifecycleState.resumed ||
        lifecycle == AppLifecycleState.inactive;
    if (chat == null || !chat.unread || !chatOnScreen || !visible) return;
    chats.put(<ChatSummary>[chat.seen()]);
    unawaited(
      _backendClient
          .postMap(backendUrl, '${_chatPath(chat.id)}/read', const {})
          .then<void>((_) {}, onError: (Object _) {}),
    );
  }

  Future<void> renameChat(String id, String title) async {
    final renamed = await _backendClient.patchMap(
      backendUrl,
      _chatPath(id),
      <String, dynamic>{'title': title},
    );
    chats.put(<ChatSummary>[ChatSummary.fromJson(renamed)]);
    _notify();
  }

  Future<void> deleteChat(String id) async {
    await _backendClient.deleteMap(backendUrl, _chatPath(id));
    _forgetChat(id);
    _notify();
    if (!openChat.loaded) await _loadChat(openChat);
  }

  static String _chatPath(String id) => '/api/chats/${Uri.encodeComponent(id)}';

  // ── Transcript ──

  /// The open chat has not been read from the server yet.
  bool get isLoadingChat => openChat.loading && !openChat.loaded;

  Future<Map<String, dynamic>> _fetchHistory(
    ChatSession chat, {
    bool older = false,
  }) => _backendClient.fetchChatHistory(
    backendUrl,
    agentId: chat.agentId,
    conversationId: chat.id,
    limit: _historyPageSize,
    beforeCreatedAt: older ? chat.beforeCreatedAt : null,
    beforeSource: older ? chat.beforeSource : null,
    beforeId: older ? chat.beforeId : null,
  );

  void _applyHistory(ChatSession chat, Map<String, dynamic> history) {
    chat
      ..messages = _historyEntries(history)
      ..applyCursor(history)
      ..loaded = true;
  }

  Future<void> _loadChat(ChatSession chat) async {
    if (chat.isNew || chat.loading) return;
    chat.loading = true;
    _notify();
    try {
      // A reply that arrives meanwhile may be missing from what was read.
      for (var attempt = 0; attempt < 3; attempt++) {
        final revision = chat.revision;
        final history = await _fetchHistory(chat);
        if (chat.revision != revision && attempt < 2) continue;
        _applyHistory(chat, history);
        break;
      }
    } catch (error) {
      _reportChatError(chat, _friendlyErrorMessage(error));
    } finally {
      chat.loading = false;
      _notify();
    }
  }

  List<ChatEntry> _historyEntries(Map<String, dynamic> history) =>
      _decodeModelList(
        'chat_history',
        history['messages'],
        ChatEntry.fromJson,
        fallbackToMapValues: true,
      );

  Future<bool> _loadOlderMessages(ChatSession chat) async {
    if (!isAuthenticated ||
        chat.isLoadingOlder ||
        !chat.hasMore ||
        chat.beforeCreatedAt == null ||
        chat.beforeSource == null ||
        chat.beforeId == null) {
      return false;
    }
    chat.isLoadingOlder = true;
    _notify();
    try {
      final history = await _fetchHistory(chat, older: true);
      final known = chat.messages.map(_entryKey).toSet();
      final older = _historyEntries(
        history,
      ).where((entry) => known.add(_entryKey(entry))).toList(growable: false);
      chat.applyCursor(history);
      if (older.isEmpty) return false;
      chat.messages = <ChatEntry>[...older, ...chat.messages];
      return true;
    } catch (error) {
      _reportChatError(chat, _friendlyErrorMessage(error));
      return false;
    } finally {
      chat.isLoadingOlder = false;
      _notify();
    }
  }

  static String _entryKey(ChatEntry entry) => <String>[
    if (entry.id.trim().isNotEmpty) entry.id.trim() else entry.content,
    entry.platform,
    entry.role,
    entry.createdAt.toIso8601String(),
  ].join('|');

  /// Shows an error in its chat: now if it is on screen, else when the user
  /// gets there.
  void _reportChatError(ChatSession chat, String message) {
    if (identical(chat, openChat) && activeRoomId == null) {
      errorMessage = message;
    } else {
      chat.error = message;
    }
  }

  // ── Sending ──

  Future<void> sendMessage(
    String task, {
    List<SharedChatAttachment> sharedAttachments =
        const <SharedChatAttachment>[],
  }) async {
    if (activeRoomId case final roomId?) {
      return _postRoomMessage(roomId, task.trim());
    }
    final chat = openChat;
    final trimmed = task.trim();
    final attachments = sharedAttachments
        .where((item) => item.isValid)
        .toList(growable: false);
    final outgoingTask = _taskWithSharedAttachments(trimmed, attachments);
    final connected = _socket != null && socketConnected;
    final addressed = connected ? addressedRun : null;
    final canSteerLiveRun = chat.sending && connected;
    if (outgoingTask.isEmpty || (chat.sending && !canSteerLiveRun)) return;
    chat.messages = <ChatEntry>[
      ...chat.messages,
      ChatEntry(
        id: '',
        role: 'user',
        content: trimmed.isNotEmpty
            ? trimmed
            : (attachments.isNotEmpty
                  ? 'Sent shared attachments from mobile app.'
                  : outgoingTask),
        platform: 'flutter',
        createdAt: DateTime.now(),
        runId: addressed?.runId,
        metadata: attachments.isEmpty
            ? const <String, dynamic>{}
            : <String, dynamic>{
                'sharedAttachments': attachments
                    .map((item) => item.toJson())
                    .toList(growable: false),
              },
      ),
    ];
    errorMessage = null;
    aiModelsUnavailable = false;
    chat.view.addressedRunId = null;
    if (!canSteerLiveRun && addressed == null) chat.startSending(outgoingTask);
    _notify();

    var sentOverSocket = false;
    try {
      if (chat.isNew) await (chat.creation ??= _createChat(chat));
      if (_socket != null && socketConnected) {
        _emitRun(
          chat,
          outgoingTask,
          options: <String, dynamic>{'steerRunId': ?addressed?.runId},
        );
        sentOverSocket = true;
        return;
      }
      final response = await _backendClient.runTask(
        backendUrl,
        outgoingTask,
        agentId: chat.agentId,
        conversationId: chat.id,
        originDeviceId: _originDeviceId,
      );
      chat
        ..append(
          response['content']?.toString() ?? '',
          role: 'assistant',
          platform: 'web',
        )
        ..run = null;
      await refreshRunsOnly();
      await refreshRateLimitUsage();
    } catch (error) {
      chat.run = null;
      if (error is BackendException &&
          error.code == NeoAgentController._aiModelsUnavailableCode) {
        _showModelSetupNotice(fromChat: true);
        return;
      }
      final friendlyError = _friendlyErrorMessage(error);
      chat.append(friendlyError, role: 'assistant', platform: 'flutter');
      _reportChatError(chat, friendlyError);
      if (error is BackendException && error.statusCode == 429) {
        await refreshRateLimitUsage();
      }
    } finally {
      // Run events end a send over the socket. Nothing else ends one over HTTP,
      // even when the socket came back meanwhile.
      if (!sentOverSocket) {
        chat.run = null;
        _notify();
      }
    }
  }

  Future<void> _createChat(ChatSession chat) async {
    try {
      final created = ChatSummary.fromJson(
        await _backendClient.postMap(
          backendUrl,
          '/api/chats',
          <String, dynamic>{'agentId': chat.agentId},
        ),
      );
      chat.id = created.id;
      chats.put(<ChatSummary>[created]);
      _persistOpenChat();
    } finally {
      chat.creation = null;
    }
  }

  String? get _originDeviceId {
    final id = localComputerDeviceId.trim();
    return localComputerSupported && localComputerEnabled && id.isNotEmpty
        ? id
        : null;
  }

  void _emitRun(
    ChatSession chat,
    String task, {
    Map<String, dynamic> options = const <String, dynamic>{},
  }) {
    final agentId = chat.agentId.isEmpty ? null : chat.agentId;
    _socket!.emit('agent:run', <String, dynamic>{
      'task': task,
      'agentId': agentId,
      'options': <String, dynamic>{
        'agentId': agentId,
        if (chat.id.isNotEmpty) 'conversationId': chat.id,
        'originDeviceId': ?_originDeviceId,
        ...options,
      },
    });
  }

  /// Answers a question the agent asked as an A2UI surface. The server words
  /// the answer from the surface and starts the next run with it.
  void answerSurface(
    Map<String, dynamic> message,
    Map<String, dynamic>? dataModel,
  ) {
    if (_socket == null || !socketConnected) return;
    final chat = openChat;
    final steers = chat.sending;
    final action = _jsonMap(message['action']);
    final task = (action['userMessage'] ?? action['name'])?.toString() ?? '';
    errorMessage = null;
    if (!steers) chat.startSending(task);
    _emitRun(
      chat,
      task,
      options: <String, dynamic>{
        'a2ui': <String, dynamic>{'message': message, 'dataModel': dataModel},
      },
    );
    _notify();
  }

  // ── Approvals ──

  /// The approval the chat page points at: the open chat's own before those
  /// from elsewhere.
  ToolApprovalRequest? get pendingApproval {
    final here = chatOnScreen ? openChatSummary?.id : null;
    return _approvals.where((item) => item.conversationId == here).firstOrNull ??
        _approvals.firstOrNull;
  }

  set pendingApproval(ToolApprovalRequest? request) {
    if (request == null) {
      _approvals.clear();
    } else {
      _approvals
        ..removeWhere((item) => item.approvalId == request.approvalId)
        ..add(request);
    }
  }

  /// The next approval to ask about, leaving out those set aside.
  ToolApprovalRequest? get approvalToShow {
    bool open(ToolApprovalRequest? item) =>
        item != null &&
        !_setAsideApprovalIds.contains(item.approvalId) &&
        item.expiresAt.isAfter(DateTime.now());
    final first = pendingApproval;
    return open(first) ? first : _approvals.where(open).firstOrNull;
  }

  bool isApprovalPending(String approvalId) =>
      _approvals.any((item) => item.approvalId == approvalId);

  /// The chat an approval is from, unless the user is looking at it.
  String? approvalChatTitle(ToolApprovalRequest request) {
    final chat = chats[request.conversationId];
    if (chat == null || (chatOnScreen && chat.id == openChatSummary?.id)) {
      return null;
    }
    return chatTitleWithAgent(chat);
  }

  /// Set aside with "Not now": it keeps waiting, only the sheet stays closed
  /// until the user comes back to it.
  void dismissApprovalSheet(String approvalId) {
    _setAsideApprovalIds.add(approvalId);
    _notify();
  }

  void reviewPendingApproval() {
    _setAsideApprovalIds.remove(pendingApproval?.approvalId);
    _notify();
  }

  void clearPendingApproval([String? approvalId]) {
    _approvals.removeWhere(
      (item) => approvalId == null || item.approvalId == approvalId,
    );
    _notify();
  }

  void clearPendingApprovalForRun(String runId) {
    final gone = _approvals.where((item) => item.runId == runId).toList();
    if (gone.isEmpty) return;
    for (final item in gone) {
      unawaited(
        _AppNotificationService.cancelApprovalNotification(item.approvalId),
      );
    }
    _approvals.removeWhere(gone.contains);
    _notify();
  }
}
