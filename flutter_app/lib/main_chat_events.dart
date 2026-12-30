part of 'main.dart';

/// Follows runs into the chats they belong to. Every run event names its
/// conversation, so a chat keeps its stream, steps and answer whichever chat is
/// open.
extension NeoAgentChatEvents on NeoAgentController {
  void listenToChats(io.Socket socket) {
    void on(String event, void Function(Map<String, dynamic> payload) handle) =>
        socket.on(event, (dynamic data) => handle(_jsonMap(data)));

    /// For what a run does while it works. [handle] says whether anything
    /// changed that is worth a rebuild.
    void onLive(
      String event,
      bool Function(ChatSession chat, String runId, Map<String, dynamic> payload)
      handle,
    ) => on(event, (payload) {
      final runId = _runIdOf(payload);
      final chat = _liveChatOf(runId, payload);
      if (chat != null && handle(chat, runId, payload)) _notify();
    });

    on('chats:changed', _applyChatChanges);
    on('chat:cleared', _onChatCleared);
    on('run:start', _onRunStart);
    on('run:background', _onRunBackground);
    on('run:complete', _onRunComplete);
    on('run:stopped', (payload) => _onRunCutOff(payload, 'Stopped'));
    on('run:interrupted', (payload) => _onRunCutOff(payload, 'Interrupted'));
    on('run:error', _onRunError);
    on('run:thinking', (payload) {
      _runThinkingEvents.add(RunThinkingEvent.fromJson(payload));
    });
    onLive('run:thinking', (chat, runId, payload) {
      // Comes with every bit of thinking; only a change is worth a rebuild.
      final before = chat.run;
      final iteration = _asInt(payload['iteration']);
      if (payload['status'] != 'live' ||
          (before?.phase == 'Thinking' && before?.iteration == iteration)) {
        return false;
      }
      chat.updateRun(
        runId,
        (run) => run.copyWith(phase: 'Thinking', iteration: iteration),
      );
      return !identical(before, chat.run);
    });
    onLive('run:analysis', (chat, runId, payload) {
      chat.addNote(
        [
          appStrings.modeArg1(payload['mode']?.toString() ?? 'execute'),
          appStrings.verificationArg12(
            payload['verification_need']?.toString() ?? 'none',
          ),
          appStrings.freshnessArg1(
            payload['freshness_risk']?.toString() ?? 'none',
          ),
        ].join(' | '),
        toolName: 'analysis',
        type: 'analysis',
      );
      chat.updateRun(runId, (run) => run.copyWith(phase: 'Analyzing'));
      return true;
    });
    onLive('run:plan', (chat, runId, payload) {
      final steps = _jsonList(payload['steps'], fallbackToMapValues: true)
          .map(
            (item) => item is Map
                ? item['title']?.toString() ?? ''
                : item.toString(),
          )
          .where((item) => item.trim().isNotEmpty)
          .take(4)
          .join(' | ');
      chat.addNote(
        steps.ifEmpty(appStrings.executionPlanCreated),
        toolName: 'plan',
        type: 'planning',
      );
      chat.updateRun(runId, (run) => run.copyWith(phase: 'Planning'));
      return true;
    });
    for (final (event, phase) in const <(String, String)>[
      ('run:stopping', 'Stopping'),
      ('run:pausing', 'Pausing'),
    ]) {
      onLive(event, (chat, runId, _) {
        chat.updateRun(runId, (run) => run.copyWith(phase: phase));
        return true;
      });
    }
    onLive('run:tool_start', _onToolStart);
    onLive('run:tool_end', _onToolEnd);
    onLive('run:verification', (chat, runId, payload) {
      final status = payload['status']?.toString();
      chat.addNote(
        payload['notes']?.toString().ifEmpty(
              appStrings.verificationStatusArg1(status ?? 'unknown'),
            ) ??
            appStrings.verificationCompleted,
        toolName: 'verification',
        type: 'verification',
        status: status == 'verified' ? 'completed' : 'failed',
      );
      chat.updateRun(runId, (run) => run.copyWith(phase: 'Verifying'));
      return true;
    });
    onLive('run:steer_queued', (chat, runId, payload) {
      chat.addNote(
        appStrings.queuedAsSteeringForTheCurrent(
          payload['content']?.toString() ?? '',
        ),
        toolName: 'steering',
      );
      chat.updateRun(
        runId,
        (run) => run.copyWith(
          pendingSteeringCount: _asInt(payload['pendingCount']),
        ),
        orPending: true,
      );
      return true;
    });
    onLive('run:steer_applied', (chat, runId, payload) {
      final count = _asInt(payload['count']);
      chat.addNote(
        count == 1
            ? appStrings.appliedTheLatestSteeringUpdateToThe
            : appStrings.appliedArg1QueuedSteeringUpdatesTo(count),
        toolName: 'steering',
      );
      chat.updateRun(
        runId,
        (run) => run.copyWith(
          pendingSteeringCount: _asInt(payload['pendingCount']),
          phase: appStrings.incorporatingSteering,
        ),
        orPending: true,
      );
      return true;
    });
    onLive('run:interim', (chat, runId, payload) {
      chat.addNote(payload['message']?.toString() ?? '');
      final phase = payload['phase']?.toString().trim() ?? '';
      if (phase.isNotEmpty) {
        chat.updateRun(runId, (run) => run.copyWith(phase: phase));
      }
      return true;
    });
    onLive('run:stream', (chat, runId, payload) {
      // Each model turn restarts its stream from empty, so the payload is the
      // text of that turn alone; a new turn starts a new bubble.
      chat
        ..streamingIteration = _asInt(payload['iteration'])
        ..streaming = payload['content']?.toString() ?? '';
      final usesTool = chat.toolEvents.any(
        (event) => event.status == 'running',
      );
      chat.updateRun(
        runId,
        (run) => run.copyWith(
          phase: usesTool ? appStrings.runningTool : 'Streaming',
        ),
      );
      return true;
    });
    onLive('run:usage', _noteGeneration);
    on('run:assistant_interim', (payload) {
      final runId = _runIdOf(payload);
      if (_voiceRunIds.contains(runId)) return;
      // Background work may say something in its chat, too.
      final chat = chatOfConversation(payload['conversationId']?.toString());
      if (chat == null) return;
      final content = payload['content']?.toString() ?? '';
      chat
        ..append(
          content,
          role: 'assistant',
          platform: payload['platform']?.toString().ifEmpty('web') ?? 'web',
          runId: runId,
        )
        ..updateRun(runId, (run) => run.copyWith(phase: 'Responding'));
      _notify();
    });
    on('a2ui:resolved', _onSurfaceResolved);
    on('tool:approval_required', (payload) {
      final request = ToolApprovalRequest.fromJson(payload);
      // An already-expired request must not be presented as actionable.
      if (!request.expiresAt.isAfter(DateTime.now())) return;
      pendingApproval = request;
      _notify();
      if (!kIsWeb && (Platform.isAndroid || Platform.isIOS)) {
        unawaited(_AppNotificationService.showApprovalNotification(request));
      }
    });
    on('tool:approval_resolved', (payload) {
      final id = payload['approvalId']?.toString() ?? '';
      if (!isApprovalPending(id)) return;
      unawaited(_AppNotificationService.cancelApprovalNotification(id));
      clearPendingApproval(id);
    });
  }

  static String _runIdOf(Map<String, dynamic> payload) =>
      payload['runId']?.toString() ?? '';

  /// Runs that do not answer in a chat: routines, messaging, group rooms, and
  /// work other agents (A2A) or an editor (ACP) sent.
  static bool _isBackgroundRun(String triggerSource) =>
      const <String>{
        'schedule',
        'tasks',
        'messaging',
        'a2a',
        'acp',
      }.contains(triggerSource) ||
      triggerSource.startsWith('room');

  /// The chat that shows a working run. A run met midway, after a reload or a
  /// dropped connection, is taken up when the server says its chat is at work.
  ChatSession? _liveChatOf(String runId, Map<String, dynamic> payload) {
    if (_voiceRunIds.contains(runId) || _backgroundRunIds.contains(runId)) {
      return null;
    }
    final chat = chatOfConversation(payload['conversationId']?.toString());
    if (chat != null &&
        !chat.sending &&
        chat.endedRunId != runId &&
        runId.isNotEmpty &&
        summaryOf(chat)?.state == ChatState.running) {
      chat
        ..sending = true
        ..run = (chat.run?.runId == runId
            ? chat.run
            : ActiveRunState(
                runId: runId,
                title: appStrings.runningTask,
                model: '',
                triggerSource: 'web',
                phase: 'Starting',
                iteration: 0,
              ));
    }
    return chat;
  }

  void _onRunStart(Map<String, dynamic> payload) {
    final triggerSource = payload['triggerSource']?.toString() ?? '';
    final runId = _runIdOf(payload);
    if (triggerSource == 'voice_live') {
      _voiceRunIds.add(runId);
      return;
    }
    // A run another run started lives in its parent's run tree.
    if (_isBackgroundRun(triggerSource) ||
        (payload['parentRunId']?.toString() ?? '').isNotEmpty) {
      _backgroundRunIds.add(runId);
      unawaited(refreshRunsOnly());
      return;
    }
    final agentId = (payload['agentId'] ?? payload['agent_id'])?.toString();
    final chat =
        chatOfConversation(payload['conversationId']?.toString()) ??
        mainChatOf((agentId ?? '').ifEmpty(selectedAgentId ?? ''));
    chat
      ..failedRunId = null
      ..error = null
      ..run = ActiveRunState(
        runId: runId,
        title:
            payload['title']?.toString().ifEmpty(appStrings.runningTask) ??
            appStrings.runningTask,
        model: payload['model']?.toString() ?? '',
        triggerSource: triggerSource,
        phase: 'Starting',
        iteration: 0,
        pendingSteeringCount: chat.run?.pendingSteeringCount ?? 0,
      )
      ..toolEvents = const <ToolEventItem>[]
      ..streaming = ''
      ..streamingIteration = 0
      ..sending = true;
    _notify();
  }

  void _onRunBackground(Map<String, dynamic> payload) {
    final runId = _runIdOf(payload);
    // Any run moving to the background (chat or messaging) joins the
    // background task list, which comes from the run list.
    unawaited(refreshRunsOnly());
    final chat = chatOfConversation(payload['conversationId']?.toString());
    if (runId.isEmpty || chat?.run?.runId != runId) return;
    _backgroundRunIds.add(runId);
    _detachedChatRunIds.add(runId);
    chat!
      ..run = null
      ..toolEvents = const <ToolEventItem>[]
      ..endLive();
    _notify();
  }

  bool _onToolStart(
    ChatSession chat,
    String runId,
    Map<String, dynamic> payload,
  ) {
    // Text streamed before a tool call was the agent thinking out loud, not
    // its answer. It goes to the activity timeline, out of the live bubble, so
    // it cannot be mistaken for a reply that later changed.
    chat
      ..addNote(chat.streaming, toolName: 'reasoning')
      ..streaming = '';
    chat.addToolEvent(
      ToolEventItem(
        id:
            payload['stepId']?.toString() ??
            DateTime.now().microsecondsSinceEpoch.toString(),
        toolName: payload['toolName']?.toString() ?? 'tool',
        type: payload['type']?.toString() ?? '',
        status: 'running',
        summary: _summarizeToolArgs(payload['toolArgs']),
        device: ToolDeviceInfo.fromJson(payload['device']),
        startedAt: DateTime.now(),
      ),
    );
    chat.updateRun(
      runId,
      (run) => run.copyWith(phase: appStrings.runningTool),
    );
    return true;
  }

  bool _onToolEnd(
    ChatSession chat,
    String runId,
    Map<String, dynamic> payload,
  ) {
    final stepId = payload['stepId']?.toString() ?? '';
    final index = chat.toolEvents.indexWhere((event) => event.id == stepId);
    final started = index < 0 ? null : chat.toolEvents[index];
    final toolName = payload['toolName']?.toString() ?? '';
    final ended = ToolEventItem(
      id: stepId,
      toolName: toolName.ifEmpty('tool'),
      type: started?.type ?? '',
      status: payload['status']?.toString() ?? 'completed',
      summary: _eventErrorText(payload['error']) ?? started?.summary ?? '',
      device: ToolDeviceInfo.fromJson(payload['device']) ?? started?.device,
      startedAt: started?.startedAt,
      completedAt: DateTime.now(),
    );
    if (index < 0) {
      chat.addToolEvent(ended);
    } else {
      chat.toolEvents = <ToolEventItem>[...chat.toolEvents]..[index] = ended;
    }
    if (toolName.startsWith('android_')) {
      final result = payload['result'];
      final screenshotPath =
          payload['screenshotPath'] ??
          (result is Map ? result['screenshotPath'] : null);
      if (screenshotPath != null && '$screenshotPath'.isNotEmpty) {
        androidScreenshotPath = '$screenshotPath';
      }
      unawaited(refreshDevices());
    }
    return true;
  }

  bool _noteGeneration(
    ChatSession chat,
    String runId,
    Map<String, dynamic> payload,
  ) {
    if (chat.run?.runId != runId) return false;
    final stats = GenerationStats.fromRunEvent(payload);
    if (stats == null) return false;
    chat.generation = stats;
    return true;
  }

  void _onRunComplete(Map<String, dynamic> payload) {
    final runId = _runIdOf(payload);
    final content = payload['content']?.toString() ?? '';
    final chat = chatOfConversation(payload['conversationId']?.toString());
    if (_voiceRunIds.remove(runId)) {
      // A hand-off that finished after the call ended arrives as a chat
      // delivery instead of speech.
      if (!voiceAssistantLiveState.hasActiveSession &&
          payload['outboxId'] != null) {
        chat?.append(content, role: 'assistant', platform: 'voice_live');
      }
      unawaited(refreshRateLimitUsage());
      _notify();
      return;
    }
    final detached = _detachedChatRunIds.remove(runId);
    final background = _backgroundRunIds.remove(runId);
    if (chat != null && (detached || !background)) {
      _noteGeneration(chat, runId, payload);
      final surface = payload['a2ui'];
      chat.append(
        content,
        role: 'assistant',
        platform: 'web',
        runId: runId,
        metadata: surface is Map
            ? <String, dynamic>{'a2ui': _jsonMap(surface)}
            : const <String, dynamic>{},
      );
    }
    if (chat != null && !background) {
      if (!chat.isNewerRunActive(runId)) chat.endLive(runId);
      chat.updateRun(
        runId,
        (run) => run.copyWith(phase: 'Completed', pendingSteeringCount: 0),
      );
      // A command like /status is answered without a run.
      if (runId.isEmpty && chat.run?.runId == 'pending') chat.run = null;
    }
    unawaited(refreshRunsOnly());
    if (background) unawaited(refreshMemory());
    unawaited(refreshRateLimitUsage());
    _notify();
  }

  /// A run that ended without an answer: stopped by the user, or interrupted
  /// by the server going down.
  void _onRunCutOff(Map<String, dynamic> payload, String phase) {
    final runId = _runIdOf(payload);
    clearPendingApprovalForRun(runId);
    if (_voiceRunIds.remove(runId)) return;
    _detachedChatRunIds.remove(runId);
    unawaited(refreshRunsOnly());
    if (_backgroundRunIds.remove(runId)) {
      unawaited(refreshMemory());
    } else if (chatOfConversation(payload['conversationId']?.toString())
        case final chat?) {
      if (!chat.isNewerRunActive(runId)) chat.endLive(runId);
      chat
        ..appendEnd(runId, appStrings.runStopped)
        ..updateRun(
          runId,
          (run) => run.copyWith(phase: phase, pendingSteeringCount: 0),
        );
    }
    _notify();
  }

  void _onRunError(Map<String, dynamic> payload) {
    final runId = _runIdOf(payload);
    if (_voiceRunIds.remove(runId)) return;
    unawaited(refreshRunsOnly());
    final chat = chatOfConversation(payload['conversationId']?.toString());
    final detached = _detachedChatRunIds.remove(runId);
    final background = _backgroundRunIds.remove(runId);
    if (chat == null || (background && !detached)) {
      _notify();
      return;
    }
    if (!background) {
      if (chat.isNewerRunActive(runId)) return;
      chat
        ..endLive(runId)
        ..appendEnd(runId, appStrings.failed)
        ..failedRunId = runId.ifEmpty(
          DateTime.now().microsecondsSinceEpoch.toString(),
        )
        ..run = null;
    }
    if (payload['code'] == NeoAgentController._aiModelsUnavailableCode) {
      _showModelSetupNotice(fromChat: true);
      _notify();
      return;
    }
    final limited = payload['code'] == 'RATE_LIMIT_EXCEEDED';
    _reportChatError(
      chat,
      _friendlyErrorMessage(
        BackendException(
          payload['error']?.toString().trim() ??
              appStrings.iCouldNotCompleteThatRequest,
          statusCode: limited ? 429 : null,
        ),
      ),
    );
    if (limited) unawaited(refreshRateLimitUsage());
    _notify();
  }

  void _onChatCleared(Map<String, dynamic> payload) {
    final id = payload['conversationId']?.toString() ?? '';
    if (id.isNotEmpty) {
      chatOfConversation(id)?.clear();
    } else {
      // A messenger chat began anew; its messages show in the main chat.
      final main = mainChatOf(selectedAgentId ?? '')..loaded = false;
      if (identical(main, openChat)) unawaited(_loadChat(main));
    }
    _notify();
  }

  void _onSurfaceResolved(Map<String, dynamic> payload) {
    final surfaceId = payload['surfaceId']?.toString() ?? '';
    if (surfaceId.isEmpty) return;
    for (final chat in _sessions) {
      final index = chat.messages.indexWhere(
        (entry) => entry.a2uiSurfaceId == surfaceId,
      );
      if (index < 0) continue;
      final entry = chat.messages[index];
      final state = _jsonMap(payload['state']);
      chat.messages = <ChatEntry>[...chat.messages]
        ..[index] = entry.withMetadata(<String, dynamic>{'a2uiState': state});
      // An answer given in the app is the person's next message here; one
      // given in a messenger arrives with that chat's messages.
      if (state['status'] == 'answered' && entry.platformTag == null) {
        chat.append(
          state['answer']?.toString() ?? '',
          role: 'user',
          platform: 'flutter',
        );
      }
      _notify();
      return;
    }
  }
}
