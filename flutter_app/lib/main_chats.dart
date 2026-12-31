part of 'main.dart';

// ─── Chats ─────────────────────────────────────────────────────────────────
//
// An agent has any number of chats, none of them special. The controller holds
// every chat it has met as a [ChatSession] and shows one of them, or a room.
// The list with its live state comes from the server. It also has the agent's
// chats on messengers, which are read here and answered there.

extension NeoAgentChats on NeoAgentController {
  static const String _openChatPrefsKey = 'ui.openChatId';
  static const int _historyPageSize = 20;

  // ── Which chat is which ──

  /// The chat on screen, or the one behind the open room: the one the user
  /// had open with this agent, else the most recently active one, else a new
  /// one.
  ChatSession get openChat {
    final agentId = selectedAgentId ?? '';
    return _openChats[agentId] ??=
        chatOfConversation(chats.of(agentId).firstOrNull?.id) ??
        _newChat(agentId);
  }

  ChatSummary? get openChatSummary => chats[openChat.id];

  /// The open chat when it is on a messenger, so it can only be read here.
  ChatSummary? get openMessengerChat {
    final chat = activeRoomId == null ? openChatSummary : null;
    return chat == null || chat.inApp ? null : chat;
  }

  /// The chat that shows a conversation, or null for one no chat shows: a
  /// room's, a routine's.
  ChatSession? chatOfConversation(String? id) {
    if (id == null || id.isEmpty) return null;
    for (final chat in _sessions) {
      if (chat.id == id) return chat;
    }
    final summary = chats[id];
    if (summary == null) return null;
    final chat = ChatSession(agentId: summary.agentId, id: id);
    _sessions.add(chat);
    return chat;
  }

  /// The agent's chat that is still empty.
  ChatSession _newChat(String agentId) {
    for (final chat in _sessions) {
      if (chat.isNew && (chat.agentId == agentId || chat.agentId.isEmpty)) {
        // The first one was made before the agents were known.
        return chat..agentId = agentId;
      }
    }
    final chat = ChatSession(agentId: agentId);
    _sessions.add(chat);
    return chat;
  }

  /// What a chat is called.
  String chatTitle(ChatSummary? chat) {
    if (chat == null) return appStrings.newChat;
    return chat.title.ifEmpty(
      chat.inApp
          ? appStrings.newChat
          : _taskDeliveryPlatformLabel(chat.platform),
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
        (session) => session.error != null && session.id == chat.id,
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
    _restoreOpenChat();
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
    unawaited(_loadChat(openChat));
  }

  /// Something was written on a messenger, by either side. The event does not
  /// name the chat, so those on the platform are read again when they show.
  void _onMessengerMessage(Map<String, dynamic> payload) {
    for (final chat in _sessions) {
      final summary = chats[chat.id];
      if (summary == null || summary.inApp) continue;
      if (summary.platform == payload['platform']) chat.outdate();
    }
    unawaited(_loadChat(openChat));
  }

  void _forgetChat(String id) {
    chats.remove(id);
    _openChats.removeWhere((_, chat) => chat.id == id);
    _sessions.removeWhere((chat) => chat.id == id);
    _persistOpenChat();
  }

  void _clearChats() {
    chats.clear();
    _sessions.clear();
    _openChats.clear();
    _openChatRestored = false;
    _roomViews.clear();
    _unreadRoomIds.clear();
    _workingRoomIds.clear();
    _approvals.clear();
    _setAsideApprovalIds.clear();
    unawaited(_prefs?.remove(_openChatPrefsKey));
  }

  void _persistOpenChat() {
    final id = openChat.id;
    unawaited(
      id.isEmpty
          ? _prefs?.remove(_openChatPrefsKey)
          : _prefs?.setString(_openChatPrefsKey, id),
    );
  }

  /// Opens the chat that was open when the app was last closed, once the
  /// chats are known. One the user began meanwhile stays.
  void _restoreOpenChat() {
    final agentId = selectedAgentId ?? '';
    if (_openChatRestored || !chats.loaded || agentId.isEmpty) return;
    _openChatRestored = true;
    if (!(_openChats[agentId]?.isUntouched ?? true)) return;
    _openChats.remove(agentId);
    final last = chats[_prefs?.getString(_openChatPrefsKey)];
    if (last == null || !last.inApp || last.agentId != agentId) return;
    _openChats[agentId] = chatOfConversation(last.id)!;
  }

  /// Leaves a messenger's chat for one that can be written to here.
  void _leaveMessengerChat() {
    if (openMessengerChat == null) return;
    final agentId = selectedAgentId ?? '';
    _openChats[agentId] = _newChat(agentId);
  }

  // ── Opening and changing ──

  Future<void> openChatById(String id) async {
    final chat = chatOfConversation(id);
    if (chat != null) await _showChat(chat);
  }

  /// Opens an empty chat with the selected agent. The server hears of it with
  /// its first message, so one that is left empty leaves nothing behind.
  Future<void> openNewChat() => _showChat(_newChat(selectedAgentId ?? ''));

  Future<void> _showChat(ChatSession chat) async {
    if (selectedSection != AppSection.chat) {
      setSelectedSection(AppSection.chat);
    }
    _openChats[chat.agentId] = chat;
    if (chat.agentId != (selectedAgentId ?? '')) {
      return switchAgent(chat.agentId);
    }
    _leaveRoom();
    errorMessage = chat.error;
    chat.error = null;
    _persistOpenChat();
    markOpenChatRead();
    _notify();
    await _loadChat(chat);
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
    await _loadChat(openChat);
  }

  static String _chatPath(String id) => '/api/chats/${Uri.encodeComponent(id)}';

  // ── Transcript ──

  /// The open chat has not been read from the server yet, or it is not known
  /// yet which one that is.
  bool get isLoadingChat =>
      openChat.loading && !openChat.loaded ||
      isRefreshing && !_openChatRestored;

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
    final stored = _historyEntries(history);
    final storedIds = stored.map((entry) => entry.messageId).toSet();
    chat
      ..messages = <ChatEntry>[
        ...stored,
        ...chat.messages.where(
          (entry) =>
              chat.unconfirmed.containsKey(entry.messageId) &&
              !storedIds.contains(entry.messageId),
        ),
      ]
      ..applyCursor(history)
      ..loaded = true;
  }

  Future<void> _loadChat(ChatSession chat) async {
    if (chat.loaded || chat.loading) return;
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

  /// Sends a message, and with it files that are already uploaded.
  Future<void> sendMessage(
    String task, {
    List<SharedChatAttachment> sharedAttachments =
        const <SharedChatAttachment>[],
  }) async {
    if (activeRoomId case final roomId?) {
      return _postRoomMessage(roomId, task.trim());
    }
    _leaveMessengerChat();
    final chat = openChat;
    final trimmed = task.trim();
    final attachments = sharedAttachments
        .where((item) => item.isUploaded)
        .toList(growable: false);
    final attachmentIds = <String>[for (final item in attachments) item.id];
    final connected = _socket != null && socketConnected;
    final addressed = connected ? addressedRun : null;
    final canSteerLiveRun = chat.sending && connected;
    if ((trimmed.isEmpty && attachments.isEmpty) ||
        (chat.sending && !canSteerLiveRun)) {
      return;
    }
    final messageId = _randomId();
    chat.messages = <ChatEntry>[
      ...chat.messages,
      ChatEntry(
        id: '',
        role: 'user',
        content: trimmed,
        platform: 'flutter',
        createdAt: DateTime.now(),
        runId: addressed?.runId,
        metadata: <String, dynamic>{
          'messageId': messageId,
          if (attachments.isNotEmpty)
            'attachments': attachments
                .map((item) => item.toJson())
                .toList(growable: false),
        },
      ),
    ];
    errorMessage = null;
    aiModelsUnavailable = false;
    chat.view.addressedRunId = null;
    if (!canSteerLiveRun && addressed == null) {
      chat.startSending(trimmed.ifEmpty(attachments.firstOrNull?.name ?? ''));
    }
    _notify();

    var sentOverSocket = false;
    try {
      if (chat.isNew) await (chat.creation ??= _createChat(chat));
      if (_socket != null && socketConnected) {
        _emitRun(
          chat,
          messageId,
          trimmed,
          options: <String, dynamic>{
            'steerRunId': ?addressed?.runId,
            if (attachmentIds.isNotEmpty) 'attachmentIds': attachmentIds,
          },
        );
        sentOverSocket = true;
        return;
      }
      final response = await _backendClient.runTask(
        backendUrl,
        trimmed,
        agentId: chat.agentId,
        conversationId: chat.id,
        attachmentIds: attachmentIds,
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
    } finally {
      // Run events end a send over the socket. Nothing else ends one over HTTP,
      // even when the socket came back meanwhile.
      if (!sentOverSocket) {
        chat.run = null;
        _notify();
      }
    }
  }

  /// Whether a message can be said differently: the user's own, written here,
  /// that the server has. An answer to a question belongs to the question.
  bool canEditMessage(ChatEntry entry) =>
      activeRoomId == null &&
      openMessengerChat == null &&
      entry.role == 'user' &&
      entry.platformTag == null &&
      entry.metadata['a2ui'] == null &&
      (entry.id.isNotEmpty ||
          entry.messageId != null &&
              !openChat.unconfirmed.containsKey(entry.messageId));

  /// Takes the open chat back to before a message, for the agent too. What was
  /// done since stays done.
  Future<void> rewindTo(ChatEntry entry) async {
    final chat = openChat;
    await _backendClient.postMap(
      backendUrl,
      '${_chatPath(chat.id)}/rewind',
      <String, dynamic>{
        'historyId': entry.id,
        'messageId': entry.messageId ?? '',
      },
    );
    chat.rewindTo(entry);
    _notify();
  }

  /// The chat a call is started from. Null leaves the choice to the server:
  /// the chats are not known yet, or the open one is on a messenger.
  Future<String?> _chatForCall() async {
    final chat = openChat;
    if (!_openChatRestored || !(chats[chat.id]?.inApp ?? true)) return null;
    if (chat.isNew) await (chat.creation ??= _createChat(chat));
    return chat.id;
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
    String messageId,
    String task, {
    Map<String, dynamic> options = const <String, dynamic>{},
  }) {
    final agentId = chat.agentId.isEmpty ? null : chat.agentId;
    chat.unconfirmed[messageId] = <String, dynamic>{
      'messageId': messageId,
      'task': task,
      'agentId': agentId,
      'options': <String, dynamic>{
        'agentId': agentId,
        if (chat.id.isNotEmpty) 'conversationId': chat.id,
        'originDeviceId': ?_originDeviceId,
        ...options,
      },
    };
    _emitUnconfirmed(chat, messageId);
  }

  void _emitUnconfirmed(ChatSession chat, String messageId) {
    _socket!.emitWithAck(
      'agent:run',
      chat.unconfirmed[messageId],
      ack: ([Object? _]) {
        _serverConfirmsMessages = true;
        chat.confirm(messageId);
      },
    );
  }

  /// Sends again what may have been lost with the last connection. The server
  /// takes a message with the same id once.
  void _resendUnconfirmed() {
    for (final chat in _sessions) {
      if (!_serverConfirmsMessages) chat.unconfirmed.clear();
      for (final messageId in chat.unconfirmed.keys.toList()) {
        _emitUnconfirmed(chat, messageId);
      }
    }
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
      _randomId(),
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
