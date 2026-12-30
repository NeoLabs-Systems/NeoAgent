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
      bool Function(RunActivity run, Map<String, dynamic> payload) handle,
    ) => on(event, (payload) {
      final run = _activityOf(payload);
      if (run != null && handle(run, payload)) _notify();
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
    onLive('run:thinking', (run, payload) {
      // Comes with every bit of thinking; only a change is worth a rebuild.
      final iteration = _asInt(payload['iteration']);
      if (payload['status'] != 'live' ||
          (run.phase == 'Thinking' && run.iteration == iteration)) {
        return false;
      }
      run
        ..phase = 'Thinking'
        ..iteration = iteration;
      return true;
    });
    onLive('run:analysis', (run, payload) {
      run
        ..phase = 'Analyzing'
        ..addNote(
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
      return true;
    });
    onLive('run:plan', (run, payload) {
      final steps = _jsonList(payload['steps'], fallbackToMapValues: true)
          .map(
            (item) => item is Map
                ? item['title']?.toString() ?? ''
                : item.toString(),
          )
          .where((item) => item.trim().isNotEmpty)
          .take(4)
          .join(' | ');
      run
        ..phase = 'Planning'
        ..addNote(
          steps.ifEmpty(appStrings.executionPlanCreated),
          toolName: 'plan',
          type: 'planning',
        );
      return true;
    });
    for (final (event, phase) in const <(String, String)>[
      ('run:stopping', RunActivity.stopping),
      ('run:pausing', 'Pausing'),
    ]) {
      onLive(event, (run, _) {
        run.phase = phase;
        return true;
      });
    }
    onLive('run:tool_start', _onToolStart);
    onLive('run:tool_end', _onToolEnd);
    onLive('run:verification', (run, payload) {
      final status = payload['status']?.toString();
      run
        ..phase = 'Verifying'
        ..addNote(
          payload['notes']?.toString().ifEmpty(
                appStrings.verificationStatusArg1(status ?? 'unknown'),
              ) ??
              appStrings.verificationCompleted,
          toolName: 'verification',
          type: 'verification',
          status: status == 'verified' ? 'completed' : 'failed',
        );
      return true;
    });
    onLive('run:steer_queued', (run, payload) {
      run
        ..pendingSteeringCount = _asInt(payload['pendingCount'])
        ..addNote(
          appStrings.queuedAsSteeringForTheCurrent(
            payload['content']?.toString() ?? '',
          ),
          toolName: 'steering',
        );
      return true;
    });
    onLive('run:steer_applied', (run, payload) {
      final count = _asInt(payload['count']);
      run
        ..pendingSteeringCount = _asInt(payload['pendingCount'])
        ..phase = appStrings.incorporatingSteering
        ..addNote(
          count == 1
              ? appStrings.appliedTheLatestSteeringUpdateToThe
              : appStrings.appliedArg1QueuedSteeringUpdatesTo(count),
          toolName: 'steering',
        );
      return true;
    });
    onLive('run:interim', (run, payload) {
      final phase = payload['phase']?.toString().trim() ?? '';
      if (phase.isNotEmpty) run.phase = phase;
      run.addNote(payload['message']?.toString() ?? '');
      return true;
    });
    onLive('run:stream', (run, payload) {
      // Each model turn restarts its stream from empty, so the payload is the
      // text of that turn alone; a new turn starts a new bubble.
      final usesTool = run.steps.any((step) => step.status == 'running');
      run
        ..streaming = payload['content']?.toString() ?? ''
        ..phase = usesTool ? appStrings.runningTool : 'Streaming';
      return true;
    });
    onLive('run:usage', _noteGeneration);
    on('run:assistant_interim', (payload) {
      final runId = _runIdOf(payload);
      if (_voiceRunIds.contains(runId)) return;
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
        ..activityOf(runId)?.phase = 'Responding';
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
  static bool _answersElsewhere(String triggerSource) =>
      const <String>{
        'schedule',
        'tasks',
        'messaging',
        'a2a',
        'acp',
      }.contains(triggerSource) ||
      triggerSource.startsWith('room');

  /// What is seen of a working run in the chat that shows it, or null for one
  /// no chat shows. A run met midway, after a reload or a dropped connection,
  /// is taken up when the server says its chat is at work.
  RunActivity? _activityOf(Map<String, dynamic> payload) {
    final runId = _runIdOf(payload);
    if (runId.isEmpty ||
        _voiceRunIds.contains(runId) ||
        _runsElsewhere.contains(runId) ||
        _isChildRun(payload)) {
      return null;
    }
    final chat = chatOfConversation(payload['conversationId']?.toString());
    if (chat == null) return null;
    if (payload['background'] == true) return chat.moveToBackground(runId);
    final known = chat.activityOf(runId);
    if (known != null) return known;
    final awaited =
        chat.run?.isPending ?? summaryOf(chat)?.state == ChatState.running;
    return awaited ? chat.takeUpRun(runId) : null;
  }

  /// A run another run started lives in its parent's run tree.
  static bool _isChildRun(Map<String, dynamic> payload) =>
      (payload['parentRunId']?.toString() ?? '').isNotEmpty;

  void _onRunStart(Map<String, dynamic> payload) {
    final triggerSource = payload['triggerSource']?.toString() ?? '';
    final runId = _runIdOf(payload);
    if (triggerSource == 'voice_live') {
      _voiceRunIds.add(runId);
      return;
    }
    if (_answersElsewhere(triggerSource) || _isChildRun(payload)) {
      _runsElsewhere.add(runId);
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
      ..run = RunActivity(
        runId: runId,
        title:
            payload['title']?.toString().ifEmpty(appStrings.runningTask) ??
            appStrings.runningTask,
        model: payload['model']?.toString() ?? '',
        triggerSource: triggerSource,
        pendingSteeringCount: chat.run?.pendingSteeringCount ?? 0,
      );
    _notify();
  }

  void _onRunBackground(Map<String, dynamic> payload) {
    final runId = _runIdOf(payload);
    // Messenger chats move work to the background, too. All of it comes with
    // the run list.
    unawaited(refreshRunsOnly());
    if (_voiceRunIds.contains(runId) || _runsElsewhere.contains(runId)) return;
    chatOfConversation(
      payload['conversationId']?.toString(),
    )?.moveToBackground(runId);
    _notify();
  }

  /// Brings the runs of the chats in line with what the server lists, which
  /// knows what started or ended while the app was not looking.
  void _followRuns() {
    for (final run in recentRuns) {
      final summary = chats[run.conversationId];
      if (summary == null || !run.ranInBackground) continue;
      final chat = chatOfConversation(summary.id)!;
      if (run.isActive) {
        chat.moveToBackground(run.id)
          ?..title = run.title
          ..startedAt = run.createdAt;
      } else if (chat.background.containsKey(run.id)) {
        chat.end(run.id, run.statusLabel);
      }
    }
    for (final chat in _sessions) {
      final state = summaryOf(chat)?.state;
      final free = state == ChatState.idle || state == ChatState.background;
      if (free && !(chat.run?.isPending ?? true)) chat.loseSight();
      if (state == ChatState.idle) chat.background.clear();
    }
  }

  bool _onToolStart(RunActivity run, Map<String, dynamic> payload) {
    // Text streamed before a tool call was the agent thinking out loud, not
    // its answer. It goes to the activity timeline, out of the live bubble, so
    // it cannot be mistaken for a reply that later changed.
    run
      ..addNote(run.streaming, toolName: 'reasoning')
      ..streaming = ''
      ..phase = appStrings.runningTool
      ..addStep(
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
    return true;
  }

  bool _onToolEnd(RunActivity run, Map<String, dynamic> payload) {
    final stepId = payload['stepId']?.toString() ?? '';
    final index = run.steps.indexWhere((step) => step.id == stepId);
    final started = index < 0 ? null : run.steps[index];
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
      run.addStep(ended);
    } else {
      run.steps = <ToolEventItem>[...run.steps]..[index] = ended;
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

  bool _noteGeneration(RunActivity run, Map<String, dynamic> payload) {
    final stats = GenerationStats.fromRunEvent(payload);
    if (stats == null) return false;
    run.generation = stats;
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
    final elsewhere = _runsElsewhere.remove(runId);
    final unwatched =
        elsewhere || (chat?.background.containsKey(runId) ?? false);
    if (chat != null && !elsewhere) {
      if (chat.activityOf(runId) case final run?) _noteGeneration(run, payload);
      final surface = payload['a2ui'];
      chat
        ..append(
          content,
          role: 'assistant',
          platform: 'web',
          runId: runId,
          metadata: surface is Map
              ? <String, dynamic>{'a2ui': _jsonMap(surface)}
              : const <String, dynamic>{},
        )
        ..end(runId, RunActivity.completed);
    }
    unawaited(refreshRunsOnly());
    if (unwatched) _refreshMemoryAfterRun();
    unawaited(refreshRateLimitUsage());
    _notify();
  }

  /// Work nobody watched may have left something to remember.
  void _refreshMemoryAfterRun() => unawaited(
    refreshMemory().catchError(_noteRefreshError('memory')),
  );

  /// A run that ended without an answer: stopped by the user, or interrupted
  /// by the server going down.
  void _onRunCutOff(Map<String, dynamic> payload, String phase) {
    final runId = _runIdOf(payload);
    clearPendingApprovalForRun(runId);
    if (_voiceRunIds.remove(runId)) return;
    unawaited(refreshRunsOnly());
    if (_runsElsewhere.remove(runId)) {
      _refreshMemoryAfterRun();
    } else {
      chatOfConversation(payload['conversationId']?.toString())
        ?..appendEnd(runId, appStrings.runStopped)
        ..end(runId, phase);
    }
    _notify();
  }

  void _onRunError(Map<String, dynamic> payload) {
    final runId = _runIdOf(payload);
    if (_voiceRunIds.remove(runId)) return;
    unawaited(refreshRunsOnly());
    final chat = chatOfConversation(payload['conversationId']?.toString());
    if (_runsElsewhere.remove(runId) || chat == null) {
      _notify();
      return;
    }
    if (!chat.background.containsKey(runId)) {
      if (chat.isNewerRunActive(runId)) return;
      chat.failedRunId = runId.ifEmpty(
        DateTime.now().microsecondsSinceEpoch.toString(),
      );
    }
    chat
      ..appendEnd(runId, appStrings.failed)
      ..end(runId, 'Failed');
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
