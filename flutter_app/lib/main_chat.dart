part of 'main.dart';

/// Prompt starters offered on the empty chat screen. Tapping one types it
/// into the composer — it never sends on its own, so the user still edits and
/// presses send.
typedef _ChatStarter = ({IconData icon, String prompt, String caption});

/// Built on each call so the texts follow the current app language. The
/// last-run starter only makes sense once there is a run to pick up.
List<_ChatStarter> _promptStarters({required bool hasRuns}) => <_ChatStarter>[
  if (hasRuns)
    (
      icon: Icons.restart_alt_rounded,
      prompt: appStrings.summariseMyLastRun,
      caption: appStrings.picksUpWhereYouLeftOff,
    ),
  (
    icon: Icons.event_outlined,
    prompt: appStrings.whatIsOnTomorrow,
    caption: appStrings.pullsTogetherTheDayAhead,
  ),
];

/// The send shortcut hint under the composer, on platforms with a keyboard.
///
/// A narrow window has no room for it next to the model and the effort.
String? _composerSendHint(BuildContext context, ComposerSendKey key) {
  if (MediaQuery.sizeOf(context).width < 700) return null;
  final platform = defaultTargetPlatform;
  if (!ComposerSendKey.appliesTo(platform)) return null;
  final send = appStrings.chatSendHintArg1(key.label(platform));
  return switch (key) {
    ComposerSendKey.enter => '$send · ${appStrings.chatNewLineHintArg1('⇧↵')}',
    ComposerSendKey.modifierEnter => send,
  };
}

class ChatPanel extends StatefulWidget {
  const ChatPanel({super.key, required this.controller});

  final NeoAgentController controller;

  @override
  State<ChatPanel> createState() => _ChatPanelState();
}

class _ChatPanelState extends State<ChatPanel> with WidgetsBindingObserver {
  static const double _autoScrollBottomThreshold = 120;
  static const double _stickResumeThreshold = 8;
  static const double _olderHistoryLoadThreshold = 180;
  static const int _initialSettleFrameBudget = 120;

  late final ChatView _view = widget.controller.openChatView;
  late final TextEditingController _composerController;
  late final Future<List<_ChatCommand>> _chatCommands = _fetchChatCommands(
    widget.controller,
  ).catchError((Object _) => const <_ChatCommand>[]);
  late final ScrollController _scrollController = ScrollController(
    initialScrollOffset: _view.scrollOffset ?? 0,
  );
  List<SharedChatAttachment> get _pendingSharedAttachments =>
      _view.attachments;
  set _pendingSharedAttachments(List<SharedChatAttachment> value) =>
      _view.attachments = value;
  String _lastScrollContentSignature = '';
  bool _stickToBottom = true;
  bool _ignoreScrollUpdates = false;

  /// True from the moment a drag begins until its momentum settles. Auto-follow
  /// never re-pins while this is set.
  bool _userScrollActive = false;
  bool _loadingOlderHistory = false;
  int _scrollGeneration = 0;
  // Opacity-hide the list while the initial batch of messages settles to the
  // bottom, so the user never sees the layout jitter across settle passes.
  bool _awaitingInitialScrollSettle = false;
  int _visibleMessageCountAtLastSettle = 0;
  bool _isSendingChatMessage = false;
  bool _isDictating = false;
  bool _isTranscribing = false;
  LiveVoiceCapture? _dictationCapture;
  final List<Uint8List> _dictationChunks = [];
  Timer? _connectionBannerTimer;
  bool _showConnectionBanner = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _composerController = TextEditingController.fromValue(_view.composer);
    _composerController.addListener(_handleComposerLayoutChanged);
    _scrollController.addListener(_handleScrollPositionChanged);
    widget.controller.addListener(_consumeQueuedDraft);
    widget.controller.addListener(_updateConnectionBanner);
    _consumeQueuedDraft();
    if (_view.scrollOffset == null) {
      _scheduleScrollToBottom(force: true);
    } else {
      // Back in a chat that was scrolled up: stay where the user was.
      _stickToBottom = false;
      _lastScrollContentSignature = _scrollContentSignature(
        widget.controller.visibleChatMessages,
        widget.controller,
      );
      _visibleMessageCountAtLastSettle = 1;
    }
  }

  @override
  void didUpdateWidget(covariant ChatPanel oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.controller != widget.controller) {
      oldWidget.controller.removeListener(_consumeQueuedDraft);
      oldWidget.controller.removeListener(_updateConnectionBanner);
      widget.controller.addListener(_consumeQueuedDraft);
      widget.controller.addListener(_updateConnectionBanner);
      _lastScrollContentSignature = '';
      _stickToBottom = true;
      _awaitingInitialScrollSettle = false;
      _visibleMessageCountAtLastSettle = 0;
      _consumeQueuedDraft();
      _scheduleScrollToBottom(force: true);
    }
  }

  void _updateConnectionBanner() {
    final connected = widget.controller.socketConnected;
    if (connected) {
      _connectionBannerTimer?.cancel();
      _connectionBannerTimer = null;
      if (_showConnectionBanner) {
        setState(() => _showConnectionBanner = false);
      }
    } else if (!_showConnectionBanner && !widget.controller.isBooting) {
      // ??= keeps the first timer alive; repeated disconnect events don't reset the 2s clock.
      _connectionBannerTimer ??= Timer(const Duration(seconds: 2), () {
        if (mounted && !widget.controller.socketConnected) {
          setState(() => _showConnectionBanner = true);
        }
        _connectionBannerTimer = null;
      });
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    widget.controller.removeListener(_consumeQueuedDraft);
    widget.controller.removeListener(_updateConnectionBanner);
    _composerController.removeListener(_handleComposerLayoutChanged);
    _scrollController.removeListener(_handleScrollPositionChanged);
    widget.controller.holdChatDraftAfterSessionExpiry(_composerController.text);
    _composerController.dispose();
    _scrollController.dispose();
    _dictationCapture?.dispose();
    _connectionBannerTimer?.cancel();
    super.dispose();
  }

  @override
  void didChangeMetrics() {
    super.didChangeMetrics();
    if (_stickToBottom) {
      _scheduleScrollToBottom();
    }
  }

  Future<void> _startDictation() async {
    if (_isDictating || _isTranscribing) return;
    final capture = LiveVoiceCapture();
    _dictationCapture = capture;
    _dictationChunks.clear();
    try {
      await capture.start(
        onChunk: (chunk) => _dictationChunks.add(chunk),
        sampleRate: 16000,
        channels: 1,
      );
      if (mounted) setState(() => _isDictating = true);
    } catch (e) {
      await capture.dispose();
      _dictationCapture = null;
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(appStrings.microphoneErrorArg1(
                widget.controller.friendlyErrorMessage(e),
              ))),
        );
      }
    }
  }

  Future<void> _stopAndTranscribe() async {
    if (!_isDictating) return;
    final capture = _dictationCapture;
    _dictationCapture = null;
    setState(() {
      _isDictating = false;
      _isTranscribing = true;
    });
    try {
      await capture?.stop();
      if (_dictationChunks.isEmpty) return;
      final allBytes = _dictationChunks.fold<List<int>>(
        <int>[],
        (acc, chunk) => acc..addAll(chunk),
      );
      final audioBase64 = base64Encode(Uint8List.fromList(allBytes));
      final transcript = await widget.controller.transcribeDictationAudio(
        audioBase64: audioBase64,
      );
      if (mounted && transcript.isNotEmpty) {
        final current = _composerController.text;
        final separator = current.isNotEmpty && !current.endsWith(' ')
            ? ' '
            : '';
        _composerController.text = '$current$separator$transcript';
        _composerController.selection = TextSelection.collapsed(
          offset: _composerController.text.length,
        );
      }
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(appStrings.transcriptionFailedArg1(
                widget.controller.friendlyErrorMessage(e),
              ))),
        );
      }
    } finally {
      await capture?.dispose();
      _dictationChunks.clear();
      if (mounted) setState(() => _isTranscribing = false);
    }
  }

  void _consumeQueuedDraft() {
    final draft = widget.controller.peekPendingChatDraft();
    final attachments = widget.controller.peekPendingSharedChatAttachments();
    if (!mounted || (draft == null && attachments.isEmpty)) return;
    // From here on it is what is typed into this chat.
    widget.controller.clearPendingSharedChatPayload();
    setState(() {
      if (draft != null) {
        final typed = _composerController.text.trimRight();
        final text = typed.isEmpty ? draft : '$typed\n$draft';
        _composerController.value = TextEditingValue(
          text: text,
          selection: TextSelection.collapsed(offset: text.length),
        );
      }
      if (attachments.isNotEmpty) _pendingSharedAttachments = attachments;
    });
  }

  void _clearSharedPayload() {
    if (!mounted) {
      return;
    }
    setState(() {
      _pendingSharedAttachments = const <SharedChatAttachment>[];
    });
    if (_stickToBottom) {
      _scheduleScrollToBottom();
    }
  }

  String _mimeTypeForFileName(String fileName) {
    final ext = fileName.split('.').last.toLowerCase();
    switch (ext) {
      case 'jpg':
      case 'jpeg':
        return 'image/jpeg';
      case 'png':
        return 'image/png';
      case 'webp':
        return 'image/webp';
      case 'gif':
        return 'image/gif';
      case 'mp4':
        return 'video/mp4';
      case 'mov':
        return 'video/quicktime';
      case 'm4v':
        return 'video/x-m4v';
      case 'mp3':
        return 'audio/mpeg';
      case 'm4a':
        return 'audio/mp4';
      case 'wav':
        return 'audio/wav';
      case 'pdf':
        return 'application/pdf';
      case 'txt':
        return 'text/plain';
      default:
        return 'application/octet-stream';
    }
  }

  void _useStarter(String prompt) {
    _composerController.text = prompt;
    _composerController.selection = TextSelection.collapsed(
      offset: prompt.length,
    );
  }

  Future<void> _attachFiles() async {
    final result = await FilePicker.platform.pickFiles(
      allowMultiple: true,
      withData: kIsWeb,
      type: FileType.any,
    );
    if (!mounted || result == null || result.files.isEmpty) {
      return;
    }
    final attachments = result.files
        .where(
          (file) => kIsWeb
              ? file.bytes != null
              : file.path?.trim().isNotEmpty == true,
        )
        .map(
          (file) => SharedChatAttachment(
            uri: kIsWeb ? file.name : file.path!,
            name: file.name,
            mimeType: _mimeTypeForFileName(file.name),
            sizeBytes: file.size,
            source: 'file_picker',
          ),
        )
        .where((item) => item.isValid)
        .toList(growable: false);
    if (attachments.isEmpty) {
      return;
    }
    setState(() {
      _pendingSharedAttachments = <SharedChatAttachment>[
        ..._pendingSharedAttachments,
        ...attachments,
      ];
    });
    if (_stickToBottom) {
      _scheduleScrollToBottom();
    }
  }

  // Re-pin to the bottom whenever the content grows underneath us (late
  // markdown layout, images, expanding step boxes, streaming chunks). Growth
  // only moves maxScrollExtent, never pixels, so the scroll-position listener
  // alone never sees it.
  bool _handleScrollMetrics(ScrollMetricsNotification notification) {
    if (_ignoreScrollUpdates ||
        _userScrollActive ||
        !_stickToBottom ||
        notification.metrics.axis != Axis.vertical) {
      return false;
    }
    _pinToBottom();
    return false;
  }

  // A user scroll always wins over auto-follow, from the first pixel — drag,
  // trackpad, mouse wheel, or scrollbar. The near-bottom band is only a
  // follow heuristic for new content, not a dead zone the user has to escape.
  bool _handleUserScroll(ScrollNotification notification) {
    if (_ignoreScrollUpdates || notification.metrics.axis != Axis.vertical) {
      return false;
    }
    if (notification is UserScrollNotification) {
      if (notification.direction == ScrollDirection.idle) {
        _finishUserScroll();
      } else {
        // Forward = toward older messages (offset shrinks). Reverse keeps
        // follow suppressed for the gesture without flashing the jump button.
        _beginUserScroll(
          unstick: notification.direction == ScrollDirection.forward,
        );
      }
      return false;
    }
    if (notification is ScrollStartNotification &&
        notification.dragDetails != null) {
      _beginUserScroll(unstick: true);
    } else if (notification is ScrollEndNotification) {
      _finishUserScroll();
    }
    return false;
  }

  void _beginUserScroll({required bool unstick}) {
    _userScrollActive = true;
    // Cancels any in-flight settle pass, which re-asserts _stickToBottom.
    _scrollGeneration++;
    if (unstick && (_stickToBottom || _awaitingInitialScrollSettle)) {
      setState(() {
        _stickToBottom = false;
        _awaitingInitialScrollSettle = false;
      });
    }
  }

  void _finishUserScroll() {
    if (!_userScrollActive) return;
    _userScrollActive = false;
    // Resume follow only when they actually landed on the last pixel, not
    // merely inside the 120px near-bottom band they were trying to leave.
    final atBottom = _isAtBottom;
    if (_stickToBottom != atBottom) {
      setState(() => _stickToBottom = atBottom);
    }
    _rememberScroll();
  }

  void _pinToBottom() {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted || _userScrollActive || !_stickToBottom) return;
      if (!_scrollController.hasClients) return;
      final position = _scrollController.position;
      if (!position.hasContentDimensions) return;
      if ((position.pixels - position.maxScrollExtent).abs() <= 0.5) return;
      _ignoreScrollUpdates = true;
      _scrollController.jumpTo(position.maxScrollExtent);
      _ignoreScrollUpdates = false;
    });
  }

  bool get _isNearBottom {
    if (!_scrollController.hasClients) return true;
    final pos = _scrollController.position;
    if (!pos.hasContentDimensions) return true;
    return pos.pixels >= pos.maxScrollExtent - _autoScrollBottomThreshold;
  }

  bool get _isAtBottom {
    if (!_scrollController.hasClients) return true;
    final pos = _scrollController.position;
    if (!pos.hasContentDimensions) return true;
    return pos.pixels >= pos.maxScrollExtent - _stickResumeThreshold;
  }

  bool get _isNearTop {
    if (!_scrollController.hasClients) return false;
    final pos = _scrollController.position;
    if (!pos.hasContentDimensions) return false;
    return pos.pixels <= _olderHistoryLoadThreshold;
  }

  void _handleScrollPositionChanged() {
    if (_ignoreScrollUpdates || !_scrollController.hasClients) return;
    if (_isNearTop) {
      unawaited(_maybeLoadOlderHistory());
    }
    if (_userScrollActive) {
      _rememberScroll();
      return;
    }
    // Only release the pin here — never re-stick from a still-near-bottom
    // offset. That two-way sync fought the user's first 120px of travel.
    if (_stickToBottom && !_isNearBottom) {
      _scrollGeneration++;
      setState(() => _stickToBottom = false);
    }
    _rememberScroll();
  }

  void _rememberScroll() {
    if (!_scrollController.hasClients) return;
    _view.scrollOffset = _stickToBottom ? null : _scrollController.offset;
  }

  Future<void> _maybeLoadOlderHistory() async {
    final controller = widget.controller;
    if (_loadingOlderHistory ||
        controller.isLoadingOlderChatHistory ||
        !controller.chatHasOlderMessages ||
        !_isNearTop) {
      return;
    }
    _loadingOlderHistory = true;
    final hasClients = _scrollController.hasClients;
    final previousPixels = hasClients ? _scrollController.position.pixels : 0.0;
    final previousMaxExtent = hasClients
        ? _scrollController.position.maxScrollExtent
        : 0.0;
    final loaded = await controller.loadOlderChatHistory();
    if (!mounted || !loaded) {
      _loadingOlderHistory = false;
      return;
    }
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted || !_scrollController.hasClients) {
        _loadingOlderHistory = false;
        return;
      }
      final position = _scrollController.position;
      final extentDelta = position.maxScrollExtent - previousMaxExtent;
      final targetOffset = (previousPixels + extentDelta).clamp(
        0.0,
        position.maxScrollExtent,
      );
      _ignoreScrollUpdates = true;
      _scrollController.jumpTo(targetOffset.toDouble());
      _ignoreScrollUpdates = false;
      _loadingOlderHistory = false;
      if (_isNearTop) {
        unawaited(_maybeLoadOlderHistory());
      }
    });
  }

  void _openModelPicker() {
    final controller = widget.controller;
    if (controller.hasLiveRun) return;
    final models = controller.supportedModels
        .where((m) => m.available)
        .toList();
    final options = _modelPickerOptions(models, allowAuto: true);
    showGeneralDialog<void>(
      context: context,
      barrierDismissible: true,
      barrierLabel: 'Dismiss',
      barrierColor: Colors.black.withValues(alpha: 0.55),
      transitionDuration: const Duration(milliseconds: 230),
      transitionBuilder: (ctx, animation, secondary, child) => FadeTransition(
        opacity: CurvedAnimation(parent: animation, curve: Curves.easeOut),
        child: SlideTransition(
          position:
              Tween<Offset>(
                begin: const Offset(0, 0.04),
                end: Offset.zero,
              ).animate(
                CurvedAnimation(parent: animation, curve: Curves.easeOutCubic),
              ),
          child: child,
        ),
      ),
      pageBuilder: (dialogContext, _, __) => _ModelPickerDialog(
        title: appStrings.chatModel,
        options: options,
        currentValue: controller.defaultChatModel,
        onChanged: (v) {
          Navigator.of(dialogContext).pop();
          controller.saveSettingsPayload({'default_chat_model': v});
        },
      ),
    );
  }

  Widget _buildDictationButton(BuildContext context) {
    if (_isTranscribing) {
      return const SizedBox(
        width: 40,
        height: 40,
        child: Padding(
          padding: EdgeInsets.all(10),
          child: CircularProgressIndicator(strokeWidth: 2),
        ),
      );
    }
    return _ChatComposerIconButton(
      tooltip: _isDictating ? appStrings.stopTranscribe : appStrings.dictate,
      icon: _isDictating ? Icons.stop_circle_outlined : Icons.mic_none_rounded,
      color: _isDictating ? Theme.of(context).colorScheme.error : null,
      onPressed: _isDictating ? _stopAndTranscribe : _startDictation,
    );
  }

  void _handleComposerLayoutChanged() {
    _view.composer = _composerController.value;
    if (_stickToBottom) {
      _scheduleScrollToBottom();
    }
  }

  String _scrollContentSignature(
    List<ChatEntry> messages,
    NeoAgentController controller,
  ) {
    final last = messages.isEmpty ? null : messages.last;
    final activeRun = controller.activeRun;
    return <Object?>[
      messages.length,
      last?.id,
      last?.role,
      last?.content.length,
      last?.typing,
      activeRun?.runId,
      controller.streamingAssistant.length,
      controller.isSendingMessage,
    ].join('|');
  }

  void _scheduleScrollToBottom({bool force = false}) {
    if (!force && !_stickToBottom) return;
    final generation = ++_scrollGeneration;

    if (_awaitingInitialScrollSettle) {
      // Frame-by-frame stability detection: keep jumping and checking until
      // maxScrollExtent is the same two frames in a row, then reveal. Each pass
      // requests the next frame itself, otherwise a batch that lays out in one
      // go would leave the thread hidden with no further frame to wake it.
      double? prevExtent;
      void settleInitial(int framesLeft) {
        WidgetsBinding.instance.addPostFrameCallback((_) {
          if (!mounted ||
              generation != _scrollGeneration ||
              !_scrollController.hasClients) {
            return;
          }
          final pos = _scrollController.position;
          double? currentExtent;
          if (pos.hasContentDimensions) {
            currentExtent = pos.maxScrollExtent;
            _ignoreScrollUpdates = true;
            _scrollController.jumpTo(currentExtent);
            _ignoreScrollUpdates = false;
          }
          _stickToBottom = true;
          final stable = currentExtent != null && currentExtent == prevExtent;
          prevExtent = currentExtent;
          if (stable || framesLeft <= 0) {
            if (_awaitingInitialScrollSettle) {
              setState(() {
                _awaitingInitialScrollSettle = false;
                _visibleMessageCountAtLastSettle =
                    widget.controller.visibleChatMessages.length;
              });
            }
            return;
          }
          settleInitial(framesLeft - 1);
        });
        WidgetsBinding.instance.scheduleFrame();
      }

      settleInitial(_initialSettleFrameBudget);
      return;
    }

    // Content is already visible: a single jump is enough here, because any
    // later growth re-pins through the scroll metrics listener.
    _stickToBottom = true;
    _view.scrollOffset = null;
    _pinToBottom();
  }

  void _maybeFollowChatContent(
    List<ChatEntry> messages,
    NeoAgentController controller,
  ) {
    final signature = _scrollContentSignature(messages, controller);
    if (_lastScrollContentSignature == signature) return;
    final isInitialContent = _lastScrollContentSignature.isEmpty;
    final shouldFollow = _stickToBottom || isInitialContent;
    _lastScrollContentSignature = signature;

    if (messages.isEmpty) {
      // Agent switch resets the settle tracker so the next batch triggers hiding.
      _visibleMessageCountAtLastSettle = 0;
    } else if (_visibleMessageCountAtLastSettle == 0 &&
        !_awaitingInitialScrollSettle) {
      // Messages just went from 0 → N: hide until the scroll position settles.
      _awaitingInitialScrollSettle = true;
    }

    if (shouldFollow) {
      _scheduleScrollToBottom(force: isInitialContent);
    }
  }

  @override
  Widget build(BuildContext context) {
    final controller = widget.controller;
    final room = controller.activeRoom;
    final messages = controller.visibleChatMessages;
    _maybeFollowChatContent(messages, controller);
    // The newest assistant reply carries the live face; while the typing
    // bubble is up, its own thinking face is the live one.
    ChatEntry? liveAvatarEntry;
    if (!messages.any((entry) => entry.typing)) {
      for (final entry in messages.reversed) {
        if (entry.role != 'user') {
          liveAvatarEntry = entry;
          break;
        }
      }
    }

    final threadChildren = <Widget>[
      if (controller.isLoadingOlderChatHistory) ...<Widget>[
        const Padding(
          padding: EdgeInsets.only(bottom: 16),
          child: Center(
            child: SizedBox(
              width: 20,
              height: 20,
              child: CircularProgressIndicator(strokeWidth: 2),
            ),
          ),
        ),
      ],
      // An empty chat starts without it.
      if (controller.usageAndLimits case final usage?
          when usage.hasLimits && messages.isNotEmpty) ...<Widget>[
        _RateLimitStatusCard(usage: usage),
        const SizedBox(height: 16),
      ],
      if (controller.errorMessage != null) ...<Widget>[
        _InlineError(
          message: controller.errorMessage!,
          onDismiss: controller.clearInlineError,
        ),
        const SizedBox(height: 16),
      ],
      if (controller.needsModelSetup) ...<Widget>[
        _ModelSetupCard(controller: controller),
        const SizedBox(height: 16),
      ],
      if (room == null &&
          (controller.activeRun != null || controller.toolEvents.isNotEmpty))
        Padding(
          padding: const EdgeInsets.only(bottom: 16),
          child: _RunStatusPanel(
            run: controller.activeRun,
            tools: controller.toolEvents,
            activeDeviceLabel: controller.activeAgentDeviceLabel,
            onOpenDevices: () =>
                controller.setSelectedSection(AppSection.devices),
            runTree: controller.activeRun == null
                ? null
                : _RunTreeView(
                    controller: controller,
                    rootRunId: controller.activeRun!.runId,
                    padding: const EdgeInsets.only(top: 14),
                  ),
          ),
        ),
      if (room == null && controller.backgroundTasks.isNotEmpty)
        Padding(
          padding: const EdgeInsets.only(bottom: 16),
          child: _BackgroundTasksPanel(controller: controller),
        ),
      if (room != null && messages.isEmpty)
        Padding(
          padding: const EdgeInsets.only(top: 48),
          child: Center(
            child: controller.isLoadingRoom
                ? const CircularProgressIndicator()
                : _EmptyState(
                    title: room.title,
                    subtitle: appStrings.roomEditorSubtitle,
                  ),
          ),
        )
      else if (messages.isEmpty && controller.isLoadingChat)
        const Padding(
          padding: EdgeInsets.only(top: 48),
          child: Center(child: CircularProgressIndicator()),
        )
      else if (messages.isEmpty)
        Padding(
          padding: const EdgeInsets.only(top: 24, bottom: 8),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              _GreetingHeader(
                subtitle: appStrings.runsToolsMemorySchedulingSkillsAnd,
              ),
              const SizedBox(height: 26),
              ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 720),
                child: LayoutBuilder(
                  builder: (context, constraints) {
                    final cards =
                        _promptStarters(
                              hasRuns: controller.recentRuns.isNotEmpty,
                            )
                            .map(
                              (starter) => _PromptStarter(
                                icon: starter.icon,
                                prompt: starter.prompt,
                                caption: starter.caption,
                                onTap: () => _useStarter(starter.prompt),
                              ),
                            )
                            .toList(growable: false);
                    // Side by side once there is room for two readable
                    // cards; stacked on a phone.
                    if (constraints.maxWidth < 560) {
                      return Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: <Widget>[
                          for (final card in cards) ...<Widget>[
                            card,
                            const SizedBox(height: 10),
                          ],
                        ],
                      );
                    }
                    return IntrinsicHeight(
                      child: Row(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: <Widget>[
                          for (var i = 0; i < cards.length; i++) ...<Widget>[
                            if (i > 0) const SizedBox(width: 10),
                            Expanded(child: cards[i]),
                          ],
                        ],
                      ),
                    );
                  },
                ),
              ),
            ],
          ),
        )
      else
        ...messages.map(
          (entry) => Padding(
            padding: const EdgeInsets.only(bottom: 18),
            child: _ChatBubble(
              entry: entry,
              onLoadRunDetail: controller.fetchRunDetail,
              onAnswerSurface: controller.answerSurface,
              liveController: identical(entry, liveAvatarEntry)
                  ? controller
                  : null,
              linkController: controller,
            ),
          ),
        ),
    ];

    Future<void> sendComposerMessage() async {
      final task = _composerController.text;
      if ((task.trim().isEmpty && _pendingSharedAttachments.isEmpty) ||
          _isSendingChatMessage) {
        return;
      }
      setState(() {
        _isSendingChatMessage = true;
      });
      _composerController.clear();
      final outgoingAttachments = _pendingSharedAttachments;
      _clearSharedPayload();
      try {
        await controller.sendMessage(
          task,
          sharedAttachments: outgoingAttachments,
        );
      } finally {
        if (mounted) {
          setState(() {
            _isSendingChatMessage = false;
          });
        }
      }
    }

    final sidePadding = _chatSidePadding(context);

    return Column(
      children: <Widget>[
        _ChatTopBar(controller: controller),
        Expanded(
          child: Stack(
            children: <Widget>[
              Opacity(
                opacity: _awaitingInitialScrollSettle ? 0.0 : 1.0,
                child: SelectionArea(
                  child: NotificationListener<ScrollNotification>(
                    onNotification: _handleUserScroll,
                    child: NotificationListener<ScrollMetricsNotification>(
                      onNotification: _handleScrollMetrics,
                      child: ListView(
                        controller: _scrollController,
                        padding: EdgeInsets.fromLTRB(
                          sidePadding,
                          30,
                          sidePadding,
                          18,
                        ),
                        children: <Widget>[
                          Center(
                            child: ConstrainedBox(
                              constraints: const BoxConstraints(maxWidth: 860),
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.stretch,
                                children: threadChildren,
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                ),
              ),
              if (!_stickToBottom)
                Positioned(
                  bottom: 14,
                  right: 16,
                  child: _ScrollToBottomButton(
                    onTap: () {
                      setState(() => _stickToBottom = true);
                      _scheduleScrollToBottom(force: true);
                    },
                  ),
                ),
            ],
          ),
        ),
        Container(
          padding: EdgeInsets.fromLTRB(sidePadding, 12, sidePadding, 16),
          decoration: BoxDecoration(
            color: _bgPrimary.withValues(alpha: 0.88),
            border: Border(top: BorderSide(color: _border)),
          ),
          child: Center(
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 860),
              child: Column(
                children: <Widget>[
                  if (_showConnectionBanner)
                    Padding(
                      padding: const EdgeInsets.only(bottom: 8),
                      child: _ConnectionReconnectingBanner(
                        hasNetwork: controller.hasNetworkConnection,
                      ),
                    ),
                  if (controller.pendingApproval != null)
                    Padding(
                      padding: const EdgeInsets.only(bottom: 8),
                      child: _PendingApprovalBanner(
                        approval: controller.pendingApproval!,
                        chatTitle: controller.approvalChatTitle(
                          controller.pendingApproval!,
                        ),
                        onReview: controller.reviewPendingApproval,
                      ),
                    ),
                  if (!_hasSidebar(context))
                    _WaitingChatStrip(controller: controller),
                  _ComposerSuggestions(
                    composer: _composerController,
                    commands: _chatCommands,
                    room: room,
                  ),
                  if (_pendingSharedAttachments.isNotEmpty)
                    Padding(
                      padding: const EdgeInsets.only(bottom: 10),
                      child: _SharedAttachmentTray(
                        attachments: _pendingSharedAttachments,
                        onRemoveAt: (index) {
                          setState(() {
                            _pendingSharedAttachments =
                                _pendingSharedAttachments
                                    .asMap()
                                    .entries
                                    .where((entry) => entry.key != index)
                                    .map((entry) => entry.value)
                                    .toList(growable: false);
                          });
                          if (_stickToBottom) {
                            _scheduleScrollToBottom();
                          }
                          if (_pendingSharedAttachments.isEmpty) {
                            _clearSharedPayload();
                          }
                        },
                        onClear: _clearSharedPayload,
                      ),
                    ),
                  Container(
                    padding: const EdgeInsets.fromLTRB(8, 8, 8, 8),
                    decoration: BoxDecoration(
                      color: _bgCard,
                      borderRadius: BorderRadius.circular(21),
                      border: Border.all(color: _borderLight),
                      boxShadow: <BoxShadow>[
                        BoxShadow(
                          color: Colors.black.withValues(alpha: 0.08),
                          blurRadius: 18,
                          offset: const Offset(0, 6),
                        ),
                      ],
                    ),
                    child: Row(
                      crossAxisAlignment: CrossAxisAlignment.end,
                      children: <Widget>[
                        // A room takes text only: its members answer in
                        // turn, with no live run to attach to or call.
                        if (room == null) ...<Widget>[
                          _ChatComposerIconButton(
                            tooltip: appStrings.attachFiles,
                            icon: Icons.attach_file_rounded,
                            onPressed: _attachFiles,
                          ),
                          const SizedBox(width: 8),
                        ] else
                          const SizedBox(width: 8),
                        Expanded(
                          child: ComposerSendShortcuts(
                            sendKey: controller.composerSendKey,
                            controller: _composerController,
                            onSend: _isSendingChatMessage
                                ? null
                                : sendComposerMessage,
                            child: TextField(
                              controller: _composerController,
                              // A new chat is there to be typed into; on a
                              // phone the keyboard waits for a tap.
                              autofocus:
                                  room == null &&
                                  controller.openChat.isNew &&
                                  _hasSidebar(context),
                              minLines: 1,
                              maxLines: 6,
                              keyboardType: TextInputType.multiline,
                              textInputAction: TextInputAction.newline,
                              decoration: InputDecoration(
                                hintText: controller.chatComposerHint,
                                isDense: true,
                                filled: false,
                                border: InputBorder.none,
                                enabledBorder: InputBorder.none,
                                focusedBorder: InputBorder.none,
                                contentPadding: const EdgeInsets.symmetric(
                                  vertical: 10,
                                ),
                              ),
                            ),
                          ),
                        ),
                        const SizedBox(width: 8),
                        // Empty, the composer offers dictation and a call;
                        // with something to send, both give way to Send.
                        ValueListenableBuilder<TextEditingValue>(
                          valueListenable: _composerController,
                          builder: (context, value, _) {
                            final voice =
                                _isDictating ||
                                _isTranscribing ||
                                (value.text.trim().isEmpty &&
                                    _pendingSharedAttachments.isEmpty);
                            return AnimatedSwitcher(
                              duration: const Duration(milliseconds: 160),
                              transitionBuilder: (child, animation) =>
                                  ScaleTransition(
                                    scale: animation,
                                    child: child,
                                  ),
                              child: voice
                                  ? Row(
                                      key: const ValueKey<String>('voice'),
                                      mainAxisSize: MainAxisSize.min,
                                      children: <Widget>[
                                        _buildDictationButton(context),
                                        // Calls are part of the main chat.
                                        if (room == null &&
                                            controller
                                                .openChat
                                                .main) ...<Widget>[
                                          const SizedBox(width: 6),
                                          _ChatComposerIconButton(
                                            tooltip: appStrings.callAgent,
                                            icon: Icons.call_rounded,
                                            color: Colors.white,
                                            backgroundColor: _success,
                                            onPressed: () =>
                                                controller.setSelectedSection(
                                                  AppSection.voiceAssistant,
                                                ),
                                          ),
                                        ],
                                      ],
                                    )
                                  : _ChatComposerIconButton(
                                      key: const ValueKey<String>('send'),
                                      tooltip: appStrings.send2,
                                      icon:
                                          controller.hasLiveRun && room == null
                                          ? Icons.alt_route_rounded
                                          : Icons.north_east_rounded,
                                      color: Colors.white,
                                      backgroundColor: _accent,
                                      onPressed: _isSendingChatMessage
                                          ? null
                                          : sendComposerMessage,
                                    ),
                            );
                          },
                        ),
                      ],
                    ),
                  ),
                  const SizedBox(height: 10),
                  Row(
                    children: <Widget>[
                      Expanded(
                        child: Row(
                          children: <Widget>[
                            Container(
                              width: 6,
                              height: 6,
                              decoration: BoxDecoration(
                                shape: BoxShape.circle,
                                color: controller.isAgentWorking
                                    ? _success
                                    : _textMuted,
                              ),
                            ),
                            const SizedBox(width: 7),
                            Expanded(
                              child: Text(
                                controller.chatStatusLabel,
                                maxLines: 1,
                                overflow: TextOverflow.ellipsis,
                                style: GoogleFonts.geistMono(
                                  fontSize: 11.5,
                                  color: _textMuted,
                                ),
                              ),
                            ),
                          ],
                        ),
                      ),
                      if (controller.chatGeneration case final stats?
                          when room == null &&
                              MediaQuery.sizeOf(context).width >=
                                  700) ...<Widget>[
                        const SizedBox(width: 12),
                        Tooltip(
                          message: appStrings.chatGenerationStatsTooltip,
                          child: Text(
                            '${appStrings.chatTokensPerSecondArg1(stats.tokensPerSecondText)} · ${appStrings.chatCacheHitArg1(stats.cacheHitPercentText)}',
                            style: GoogleFonts.geistMono(
                              fontSize: 12,
                              color: _textMuted,
                            ),
                          ),
                        ),
                      ],
                      if (_composerSendHint(context, controller.composerSendKey)
                          case final hint?) ...<Widget>[
                        const SizedBox(width: 12),
                        Text(
                          hint,
                          style: GoogleFonts.geistMono(
                            fontSize: 12,
                            color: _textMuted,
                          ),
                        ),
                      ],
                      if (room == null) ...<Widget>[
                        const SizedBox(width: 12),
                        GestureDetector(
                          onTap: controller.hasLiveRun
                              ? null
                              : _openModelPicker,
                          child: Container(
                            padding: const EdgeInsets.symmetric(
                              horizontal: 9,
                              vertical: 4,
                            ),
                            constraints: const BoxConstraints(maxWidth: 200),
                            decoration: BoxDecoration(
                              color: _bgCard,
                              borderRadius: BorderRadius.circular(8),
                              border: Border.all(color: _border),
                            ),
                            child: Row(
                              mainAxisSize: MainAxisSize.min,
                              children: <Widget>[
                                Flexible(
                                  child: Text(
                                    controller.hasLiveRun
                                        ? appStrings.steeringMode
                                        : controller.modelIndicator,
                                    maxLines: 1,
                                    overflow: TextOverflow.ellipsis,
                                    style: GoogleFonts.geistMono(
                                      fontSize: 11.5,
                                      color: _textSecondary,
                                    ),
                                  ),
                                ),
                                const SizedBox(width: 5),
                                Icon(
                                  Icons.keyboard_arrow_down_rounded,
                                  size: 13,
                                  color: controller.hasLiveRun
                                      ? _textMuted
                                      : _textSecondary,
                                ),
                              ],
                            ),
                          ),
                        ),
                        const SizedBox(width: 6),
                        _ReasoningEffortChip(controller: controller),
                      ],
                    ],
                  ),
                ],
              ),
            ),
          ),
        ),
      ],
    );
  }
}

class _RateLimitStatusCard extends StatelessWidget {
  const _RateLimitStatusCard({required this.usage});

  final AccountUsageAndLimits usage;

  Widget _buildWindow({
    required String label,
    required int usageAmount,
    required int? limit,
    required int remaining,
    required bool reached,
    required DateTime? recoversAt,
    required DateTime? fullResetAt,
  }) {
    if (limit == null || limit <= 0) return const SizedBox.shrink();
    final progress = (usageAmount / limit).clamp(0.0, 1.0);
    final color = reached
        ? _danger
        : progress >= 0.8
        ? _warning
        : _accent;
    final resetLabel = _usageWindowResetLabel(
      reached: reached,
      recoversAt: recoversAt,
      fullResetAt: fullResetAt,
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        Row(
          children: <Widget>[
            Text(label, style: const TextStyle(fontWeight: FontWeight.w600)),
            const Spacer(),
            Text(
              reached
                  ? 'Limit reached'
                  : appStrings.arg1Left(_formatTokenCount(remaining)),
              style: TextStyle(
                color: color,
                fontSize: 12,
                fontWeight: FontWeight.w600,
              ),
            ),
          ],
        ),
        const SizedBox(height: 8),
        ClipRRect(
          borderRadius: BorderRadius.circular(999),
          child: LinearProgressIndicator(
            minHeight: 7,
            value: progress,
            backgroundColor: _border,
            valueColor: AlwaysStoppedAnimation<Color>(color),
          ),
        ),
        const SizedBox(height: 6),
        Text(
          '${appStrings.arg1Arg2Tokens3(_formatTokenCount(usageAmount), _formatTokenCount(limit))}${resetLabel == null ? '' : ' · $resetLabel'}',
          style: TextStyle(color: _textMuted, fontSize: 11),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final windows = <Widget>[
      _buildWindow(
        label: appStrings.n4HourUsage,
        usageAmount: usage.fourHourUsage,
        limit: usage.fourHourLimit,
        remaining: usage.fourHourRemaining,
        reached: usage.fourHourReached,
        recoversAt: usage.fourHourRecoversAt,
        fullResetAt: usage.fourHourFullResetAt,
      ),
      _buildWindow(
        label: appStrings.n7DayUsage,
        usageAmount: usage.weeklyUsage,
        limit: usage.weeklyLimit,
        remaining: usage.weeklyRemaining,
        reached: usage.weeklyReached,
        recoversAt: usage.weeklyRecoversAt,
        fullResetAt: usage.weeklyFullResetAt,
      ),
    ];
    return NeoFestiveSurface(
      cornerInset: 16,
      child: Container(
        width: double.infinity,
        padding: const EdgeInsets.all(14),
        decoration: BoxDecoration(
          color: usage.isReached ? _danger.withValues(alpha: 0.08) : _bgSecondary,
          borderRadius: BorderRadius.circular(16),
          border: Border.all(
            color: usage.isReached
                ? _danger.withValues(alpha: 0.55)
                : _borderLight,
          ),
        ),
        child: LayoutBuilder(
          builder: (context, constraints) {
            if (constraints.maxWidth < 620) {
              return Column(
                children: <Widget>[
                  windows.first,
                  const SizedBox(height: 14),
                  windows.last,
                ],
              );
            }
            return Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Expanded(child: windows.first),
                const SizedBox(width: 24),
                Expanded(child: windows.last),
              ],
            );
          },
        ),
      ),
    );
  }
}

double _chatSidePadding(BuildContext context) {
  final width = MediaQuery.sizeOf(context).width;
  if (width >= 1280) return 40;
  if (width >= 900) return 30;
  return 20;
}

class _ChatTopBar extends StatelessWidget {
  const _ChatTopBar({required this.controller});

  final NeoAgentController controller;

  @override
  Widget build(BuildContext context) {
    return Container(
      height: 58,
      padding: EdgeInsets.symmetric(horizontal: _chatSidePadding(context)),
      decoration: BoxDecoration(
        color: _bgPrimary.withValues(alpha: 0.72),
        border: Border(bottom: BorderSide(color: _border)),
      ),
      child: Row(
        children: <Widget>[
          if (controller.activeRoom case final room?)
            Expanded(
              child: _RoomTopBarDetails(controller: controller, room: room),
            )
          else ...<Widget>[
            Expanded(
              child: Text.rich(
                TextSpan(
                  text: controller.chatTitle(controller.openChatSummary),
                  children: <InlineSpan>[
                    // Without the sidebar the agent is right above.
                    if (_hasSidebar(context))
                      TextSpan(
                        text:
                            '   / ${controller.activeAgentLabel} / ${controller.modelIndicator}',
                        style: GoogleFonts.geistMono(
                          fontSize: 12,
                          fontWeight: FontWeight.w400,
                          color: _textMuted,
                        ),
                      ),
                  ],
                ),
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: GoogleFonts.geist(
                  fontSize: 15,
                  fontWeight: FontWeight.w600,
                  color: _textPrimary,
                ),
              ),
            ),
            if (controller.openChatSummary case final chat?)
              _ChatMenuButton(controller: controller, chat: chat, size: 40),
            const SizedBox(width: 8),
            _ApprovalModeChip(controller: controller),
          ],
        ],
      ),
    );
  }
}

class _ChatComposerIconButton extends StatelessWidget {
  const _ChatComposerIconButton({
    super.key,
    required this.tooltip,
    required this.icon,
    required this.onPressed,
    this.color,
    this.backgroundColor,
  });

  final String tooltip;
  final IconData icon;
  final VoidCallback? onPressed;
  final Color? color;
  final Color? backgroundColor;

  @override
  Widget build(BuildContext context) {
    final foreground = color ?? _textSecondary;
    return Tooltip(
      message: tooltip,
      child: Material(
        color: Colors.transparent,
        borderRadius: BorderRadius.circular(11),
        child: InkWell(
          borderRadius: BorderRadius.circular(11),
          onTap: onPressed,
          child: Container(
            width: 40,
            height: 40,
            decoration: BoxDecoration(
              color: onPressed == null
                  ? _bgTertiary.withValues(alpha: 0.52)
                  : backgroundColor ?? Colors.transparent,
              borderRadius: BorderRadius.circular(11),
            ),
            child: Icon(
              icon,
              size: 19,
              color: onPressed == null ? _textMuted : foreground,
            ),
          ),
        ),
      ),
    );
  }
}

class _ScrollToBottomButton extends StatelessWidget {
  const _ScrollToBottomButton({required this.onTap});

  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Tooltip(
      message: appStrings.scrollToBottom,
      child: Material(
        color: _bgCard,
        borderRadius: BorderRadius.circular(20),
        elevation: 4,
        shadowColor: Colors.black.withValues(alpha: 0.22),
        child: InkWell(
          onTap: onTap,
          borderRadius: BorderRadius.circular(20),
          child: Container(
            width: 38,
            height: 38,
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(20),
              border: Border.all(color: _border),
            ),
            child: Icon(
              Icons.keyboard_arrow_down_rounded,
              size: 22,
              color: _textSecondary,
            ),
          ),
        ),
      ),
    );
  }
}

class _SharedAttachmentTray extends StatelessWidget {
  const _SharedAttachmentTray({
    required this.attachments,
    required this.onRemoveAt,
    required this.onClear,
  });

  final List<SharedChatAttachment> attachments;
  final void Function(int index) onRemoveAt;
  final VoidCallback onClear;

  IconData _iconForMime(String mime) {
    final normalized = mime.toLowerCase();
    if (normalized.startsWith('image/')) return Icons.image_outlined;
    if (normalized.startsWith('video/')) return Icons.videocam_outlined;
    if (normalized.startsWith('audio/')) return Icons.audiotrack_outlined;
    if (normalized.contains('pdf')) return Icons.picture_as_pdf_outlined;
    return Icons.attach_file_rounded;
  }

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(10),
      decoration: BoxDecoration(
        color: _bgSecondary,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: _borderLight),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Row(
            children: <Widget>[
              Icon(Icons.forward_to_inbox_outlined, size: 15, color: _info),
              const SizedBox(width: 6),
              Expanded(
                child: Text(
                  appStrings.sharedFromAnotherApp,
                  style: TextStyle(
                    color: _textPrimary,
                    fontSize: 12,
                    fontWeight: FontWeight.w700,
                  ),
                ),
              ),
              TextButton(onPressed: onClear, child: Text(appStrings.clear)),
            ],
          ),
          const SizedBox(height: 6),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: attachments
                .asMap()
                .entries
                .map((entry) {
                  final item = entry.value;
                  return Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 10,
                      vertical: 7,
                    ),
                    decoration: BoxDecoration(
                      color: _bgCard,
                      borderRadius: BorderRadius.circular(999),
                      border: Border.all(color: _border),
                    ),
                    child: Row(
                      mainAxisSize: MainAxisSize.min,
                      children: <Widget>[
                        Icon(
                          _iconForMime(item.mimeType),
                          size: 14,
                          color: _textSecondary,
                        ),
                        const SizedBox(width: 6),
                        ConstrainedBox(
                          constraints: const BoxConstraints(maxWidth: 170),
                          child: Text(
                            item.name,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: TextStyle(color: _textPrimary, fontSize: 12),
                          ),
                        ),
                        const SizedBox(width: 6),
                        GestureDetector(
                          onTap: () => onRemoveAt(entry.key),
                          child: Icon(
                            Icons.close_rounded,
                            size: 14,
                            color: _textMuted,
                          ),
                        ),
                      ],
                    ),
                  );
                })
                .toList(growable: false),
          ),
        ],
      ),
    );
  }
}

class _TypingIndicatorBubble extends StatefulWidget {
  const _TypingIndicatorBubble({this.speaker});

  /// The room member replying; the agent's own face when null.
  final String? speaker;

  @override
  State<_TypingIndicatorBubble> createState() => _TypingIndicatorBubbleState();
}

class _TypingIndicatorBubbleState extends State<_TypingIndicatorBubble>
    with SingleTickerProviderStateMixin {
  late final AnimationController _controller;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 1200),
    )..repeat();
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        ExcludeSemantics(
          child: switch (widget.speaker) {
            final speaker? => _ToolLetterBadge(name: speaker, size: 34),
            null => const NeoMascot(mood: MascotMood.thinking, size: 34),
          },
        ),
        const SizedBox(width: 12),
        Flexible(
          child: Container(
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 14),
            decoration: BoxDecoration(
              color: _bgCard,
              borderRadius: BorderRadius.circular(14),
              border: Border.all(color: _border),
            ),
            child: AnimatedBuilder(
              animation: _controller,
              builder: (context, _) {
                return Row(
                  mainAxisSize: MainAxisSize.min,
                  children: List<Widget>.generate(3, (index) {
                    final phase = ((_controller.value * 3) - index).clamp(
                      0.0,
                      1.0,
                    );
                    final offset = Curves.easeOut.transform(
                      phase > 0.5 ? 1 - phase : phase,
                    );
                    return Padding(
                      padding: EdgeInsets.only(
                        right: index == 2 ? 0 : 6,
                        top: (1 - offset) * 6,
                      ),
                      child: Container(
                        width: 8,
                        height: 8,
                        decoration: BoxDecoration(
                          color: _textSecondary.withValues(
                            alpha: 0.45 + (offset * 0.5),
                          ),
                          shape: BoxShape.circle,
                        ),
                      ),
                    );
                  }),
                );
              },
            ),
          ),
        ),
      ],
    );
  }
}

MessagingPlatformDescriptor? _messagingPlatformById(String id) {
  for (final platform in messagingPlatforms) {
    if (platform.id == id) return platform;
  }
  return null;
}

class _ModelSetupCard extends StatelessWidget {
  const _ModelSetupCard({required this.controller});

  final NeoAgentController controller;

  @override
  Widget build(BuildContext context) {
    final admin = controller.isAdmin;
    return NeoFestiveSurface(
      cornerInset: AppRadius.card,
      child: Container(
        padding: const EdgeInsets.all(18),
        decoration: BoxDecoration(
          color: _warning.withValues(alpha: 0.08),
          borderRadius: BorderRadius.circular(AppRadius.card),
          border: Border.all(color: _warning.withValues(alpha: 0.3)),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Row(
              children: <Widget>[
                Icon(Icons.key_rounded, color: _warning, size: 20),
                const SizedBox(width: 10),
                Expanded(
                  child: Text(
                    appStrings.noAiModelTitle,
                    style: TextStyle(
                      color: _textPrimary,
                      fontSize: 16,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 8),
            Text(
              admin
                  ? appStrings.noAiModelChatBodyAdmin
                  : appStrings.noAiModelChatBody,
              style: TextStyle(color: _textSecondary, height: 1.45),
            ),
            const SizedBox(height: 14),
            // An admin can fix it for everyone, which is usually the point;
            // their own key stays a step away.
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: <Widget>[
                if (admin)
                  FilledButton.icon(
                    onPressed: () => controller.openAdmin(
                      tab: 'providers',
                      returnToChat: true,
                    ),
                    icon: const Icon(Icons.dns_outlined, size: 18),
                    label: Text(appStrings.noAiModelSetUpForEveryone),
                  ),
                if (admin)
                  OutlinedButton(
                    onPressed: () => controller.openSettings(SettingsPage.models),
                    child: Text(appStrings.noAiModelJustForMe),
                  )
                else
                  FilledButton.icon(
                    onPressed: () => controller.openSettings(SettingsPage.models),
                    icon: const Icon(Icons.add_rounded, size: 18),
                    label: Text(appStrings.addApiKey),
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class MessagingQrPanel extends StatelessWidget {
  const MessagingQrPanel({super.key, required this.qrState});

  final MessagingQrState qrState;

  @override
  Widget build(BuildContext context) {
    final loading = qrState.isLoading || qrState.qr.trim().isEmpty;
    final qrBox = AnimatedSwitcher(
      duration: const Duration(milliseconds: 260),
      switchInCurve: Curves.easeOut,
      switchOutCurve: Curves.easeIn,
      child: loading
          ? const _MessagingQrLoadingBox(key: ValueKey<String>('qr-loading'))
          : Container(
              key: ValueKey<String>('qr-${qrState.qr}'),
              padding: const EdgeInsets.all(10),
              decoration: BoxDecoration(
                color: Colors.white,
                borderRadius: BorderRadius.circular(8),
              ),
              child: QrImageView(
                data: qrState.qr,
                size: 168,
                eyeStyle: const QrEyeStyle(
                  eyeShape: QrEyeShape.square,
                  color: Colors.black,
                ),
                dataModuleStyle: const QrDataModuleStyle(
                  dataModuleShape: QrDataModuleShape.square,
                  color: Colors.black,
                ),
              ),
            ),
    );
    final copy = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        _StatusPill(
          label: loading ? appStrings.connecting : appStrings.awaitingScan,
          color: _warning,
        ),
        const SizedBox(height: 12),
        Text(
          loading
              ? appStrings.waitingForCode
              : appStrings.scanToFinishArg1(qrState.platformLabel),
          style: TextStyle(
            color: _textPrimary,
            fontSize: 22,
            fontWeight: FontWeight.w800,
          ),
        ),
        const SizedBox(height: 8),
        Text(
          appStrings.keepThisPanelOpenUntilThe,
          style: TextStyle(color: _textSecondary, height: 1.45),
        ),
      ],
    );
    return Container(
      padding: const EdgeInsets.all(18),
      decoration: BoxDecoration(
        color: _warning.withValues(alpha: 0.08),
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: _warning.withValues(alpha: 0.3)),
      ),
      child: LayoutBuilder(
        builder: (context, constraints) {
          if (constraints.maxWidth < 680) {
            return Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                copy,
                const SizedBox(height: 16),
                Center(child: qrBox),
              ],
            );
          }
          return Row(
            children: [
              Expanded(child: copy),
              const SizedBox(width: 24),
              qrBox,
            ],
          );
        },
      ),
    );
  }
}

class _MessagingQrLoadingBox extends StatefulWidget {
  const _MessagingQrLoadingBox({super.key});

  @override
  State<_MessagingQrLoadingBox> createState() => _MessagingQrLoadingBoxState();
}

class _MessagingQrLoadingBoxState extends State<_MessagingQrLoadingBox>
    with SingleTickerProviderStateMixin {
  late final AnimationController _pulse = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 1100),
  )..repeat(reverse: true);

  @override
  void dispose() {
    _pulse.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AnimatedBuilder(
      animation: _pulse,
      builder: (context, _) {
        final t = Curves.easeInOut.transform(_pulse.value);
        return Container(
          width: 188,
          height: 188,
          decoration: BoxDecoration(
            color: _bgCard.withValues(alpha: 0.55 + (0.25 * t)),
            borderRadius: BorderRadius.circular(8),
            border: Border.all(
              color: _warning.withValues(alpha: 0.22 + (0.28 * t)),
            ),
          ),
          child: Stack(
            alignment: Alignment.center,
            children: <Widget>[
              Icon(
                Icons.qr_code_2_rounded,
                size: 112,
                color: _warning.withValues(alpha: 0.09 + (0.09 * t)),
              ),
              SizedBox(
                width: 30,
                height: 30,
                child: CircularProgressIndicator(
                  strokeWidth: 2.8,
                  valueColor: AlwaysStoppedAnimation<Color>(_warning),
                ),
              ),
            ],
          ),
        );
      },
    );
  }
}

class _IgnoredChatsPanel extends StatelessWidget {
  const _IgnoredChatsPanel({required this.controller});

  final NeoAgentController controller;

  @override
  Widget build(BuildContext context) {
    final ignored = controller.ignoredChats;
    return Container(
      padding: const EdgeInsets.all(18),
      decoration: BoxDecoration(
        color: _bgCard,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: _borderLight),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      appStrings.ignoredChannels,
                      style: TextStyle(
                        color: _textPrimary,
                        fontSize: 18,
                        fontWeight: FontWeight.w800,
                      ),
                    ),
                    const SizedBox(height: 3),
                    Text(
                      appStrings.theseChannelsStaySilentToHear,
                      style: TextStyle(
                        color: _textSecondary,
                        fontSize: 13,
                        height: 1.4,
                      ),
                    ),
                  ],
                ),
              ),
              _StatusPill(label: '${ignored.length}', color: _textMuted),
            ],
          ),
          const SizedBox(height: 14),
          for (final key in ignored)
            Builder(
              builder: (context) {
                final sep = key.indexOf(':');
                final platform = sep > 0 ? key.substring(0, sep) : key;
                final chatId = sep > 0 ? key.substring(sep + 1) : '';
                return Container(
                  margin: const EdgeInsets.only(bottom: 8),
                  padding: const EdgeInsets.symmetric(
                    horizontal: 14,
                    vertical: 10,
                  ),
                  decoration: BoxDecoration(
                    color: _bgSecondary,
                    borderRadius: BorderRadius.circular(8),
                    border: Border.all(color: _borderLight),
                  ),
                  child: Row(
                    children: [
                      Icon(Icons.block_rounded, size: 16, color: _textMuted),
                      const SizedBox(width: 10),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              platform.toUpperCase(),
                              style: TextStyle(
                                color: _textMuted,
                                fontSize: 10,
                                fontWeight: FontWeight.w700,
                                letterSpacing: 0.6,
                              ),
                            ),
                            Text(
                              chatId.isNotEmpty ? chatId : platform,
                              style: TextStyle(
                                color: _textPrimary,
                                fontSize: 13,
                              ),
                            ),
                          ],
                        ),
                      ),
                      TextButton(
                        onPressed: () => controller.removeIgnoredChat(key),
                        child: Text(appStrings.remove),
                      ),
                    ],
                  ),
                );
              },
            ),
        ],
      ),
    );
  }
}

class _MessagingActivityPanel extends StatelessWidget {
  const _MessagingActivityPanel({required this.messages});

  final List<MessagingMessage> messages;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(18),
      decoration: BoxDecoration(
        color: _bgCard,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: _borderLight),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  appStrings.recentChannelActivity,
                  style: TextStyle(
                    color: _textPrimary,
                    fontSize: 18,
                    fontWeight: FontWeight.w800,
                  ),
                ),
              ),
              _StatusPill(
                label: appStrings.arg1Events(messages.length),
                color: _info,
              ),
            ],
          ),
          const SizedBox(height: 14),
          if (messages.isEmpty)
            _EmptyCard(
              title: appStrings.noRecentChannelActivity,
              subtitle: appStrings.incomingAndOutgoingChannelMessagesWill,
            )
          else
            Column(
              children: [
                for (final message in messages.take(12))
                  _MessagingActivityItem(message: message),
              ],
            ),
        ],
      ),
    );
  }
}

class _MessagingActivityItem extends StatelessWidget {
  const _MessagingActivityItem({required this.message});

  final MessagingMessage message;

  @override
  Widget build(BuildContext context) {
    final isOutbound = message.outgoing;
    final color = isOutbound ? _accent : _success;
    return Container(
      margin: const EdgeInsets.only(bottom: 10),
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: _bgSecondary,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: _borderLight),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Container(
            width: 36,
            height: 36,
            decoration: BoxDecoration(
              color: color.withValues(alpha: 0.12),
              borderRadius: BorderRadius.circular(8),
            ),
            child: Icon(
              isOutbound ? Icons.north_east_rounded : Icons.south_west_rounded,
              color: color,
              size: 18,
            ),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Wrap(
                  spacing: 8,
                  runSpacing: 6,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    _StatusPill(
                      label: message.platform.toUpperCase(),
                      color: _info,
                    ),
                    Text(
                      message.senderLabel,
                      style: TextStyle(
                        color: _textPrimary,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                    Text(
                      message.createdAtLabel,
                      style: TextStyle(color: _textMuted, fontSize: 12),
                    ),
                  ],
                ),
                const SizedBox(height: 6),
                Text(
                  message.content.trim().isEmpty
                      ? appStrings.noMessageText
                      : message.content,

                  style: TextStyle(color: _textSecondary, height: 1.35),
                  maxLines: 3,
                  overflow: TextOverflow.ellipsis,
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

// ─── Connection reconnecting banner (#65) ─────────────────────────────────

class _ConnectionReconnectingBanner extends StatelessWidget {
  const _ConnectionReconnectingBanner({required this.hasNetwork});

  final bool hasNetwork;

  @override
  Widget build(BuildContext context) {
    final msg = hasNetwork
        ? appStrings.reconnectingToServer
        : appStrings.noNetworkConnection;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
      decoration: BoxDecoration(
        color: _warning.withValues(alpha: 0.12),
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: _warning.withValues(alpha: 0.32)),
      ),
      child: Row(
        children: <Widget>[
          if (hasNetwork)
            SizedBox.square(
              dimension: 14,
              child: CircularProgressIndicator(strokeWidth: 2, color: _warning),
            )
          else
            Icon(Icons.wifi_off_outlined, size: 16, color: _warning),
          const SizedBox(width: 10),
          Expanded(
            child: Text(
              msg,
              style: TextStyle(
                color: _warning,
                fontSize: 13,
                fontWeight: FontWeight.w600,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

// ─── Pending approval banner (#62) ────────────────────────────────────────

class _PendingApprovalBanner extends StatefulWidget {
  const _PendingApprovalBanner({
    required this.approval,
    this.chatTitle,
    required this.onReview,
  });

  final ToolApprovalRequest approval;

  /// The chat it is from, when that is another one.
  final String? chatTitle;

  /// Brings back the approval sheet after "Not now".
  final VoidCallback onReview;

  @override
  State<_PendingApprovalBanner> createState() => _PendingApprovalBannerState();
}

class _PendingApprovalBannerState extends State<_PendingApprovalBanner> {
  late Timer _timer;
  int _secondsRemaining = 0;

  @override
  void initState() {
    super.initState();
    _secondsRemaining = _remaining();
    _timer = Timer.periodic(const Duration(seconds: 1), (_) {
      if (mounted) setState(() => _secondsRemaining = _remaining());
    });
  }

  @override
  void didUpdateWidget(covariant _PendingApprovalBanner oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.approval.approvalId != widget.approval.approvalId) {
      _timer.cancel();
      _timer = Timer.periodic(const Duration(seconds: 1), (_) {
        if (mounted) setState(() => _secondsRemaining = _remaining());
      });
      setState(() => _secondsRemaining = _remaining());
    }
  }

  int _remaining() {
    final expiry = widget.approval.expiresAt;
    return expiry.difference(DateTime.now()).inSeconds.clamp(0, 86400);
  }

  @override
  void dispose() {
    _timer.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final action = widget.approval.displayAction;
    return Material(
      color: _accent.withValues(alpha: 0.10),
      borderRadius: BorderRadius.circular(12),
      child: InkWell(
        borderRadius: BorderRadius.circular(12),
        onTap: widget.onReview,
        child: Container(
          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(12),
            border: Border.all(color: _accent.withValues(alpha: 0.32)),
          ),
          child: Row(
            children: <Widget>[
              _PulseHalo(
                color: _accent,
                animate: true,
                child: Container(
                  width: 22,
                  height: 22,
                  decoration: BoxDecoration(
                    color: _accent.withValues(alpha: 0.16),
                    shape: BoxShape.circle,
                  ),
                  child: Icon(
                    Icons.security_outlined,
                    size: 13,
                    color: _accent,
                  ),
                ),
              ),
              const SizedBox(width: 10),
              Expanded(
                child: RichText(
                  text: TextSpan(
                    style: TextStyle(color: _textPrimary, fontSize: 13),
                    children: <TextSpan>[
                      TextSpan(
                        text: appStrings.waitingForApproval,
                        style: TextStyle(fontWeight: FontWeight.w600),
                      ),
                      TextSpan(
                        text: action,
                        style: TextStyle(color: _accent),
                      ),
                      if (widget.chatTitle case final title?)
                        TextSpan(
                          text: ' · ${appStrings.approvalFromChat(title)}',
                        ),
                    ],
                  ),
                ),
              ),
              const SizedBox(width: 10),
              Text(
                _formatCountdown(_secondsRemaining),
                style: TextStyle(
                  color: _textSecondary,
                  fontSize: 12.5,
                  fontFeatures: const <FontFeature>[
                    FontFeature.tabularFigures(),
                  ],
                ),
              ),
              Icon(Icons.chevron_right_rounded, size: 18, color: _textMuted),
            ],
          ),
        ),
      ),
    );
  }
}

class _MessagingRuleSelection {
  const _MessagingRuleSelection({required this.bucket, required this.rule});

  final String bucket;
  final MessagingAccessRule rule;
}

Future<void> _showMessagingAccessPolicyDialog(
  BuildContext context, {
  required MessagingPlatformDescriptor platform,
  required String agentName,
  required MessagingAccessCatalog initialCatalog,
  required Future<MessagingAccessCatalog> Function() onRefreshCatalog,
  required Future<void> Function(MessagingAccessPolicy policy) onSave,
  required Future<List<BehaviorDecisionEntry>> Function() onLoadDecisions,
}) async {
  var catalog = initialCatalog;
  var policy = initialCatalog.policy;

  List<MessagingAccessRule> dedupeRules(List<MessagingAccessRule> rules) {
    final result = <MessagingAccessRule>[];
    for (final rule in rules) {
      if (rule.value.trim().isEmpty) continue;
      final index = result.indexWhere((item) => item.id == rule.id);
      if (index < 0) {
        result.add(rule);
        continue;
      }
      final current = result[index];
      if (looksLikeRawMessagingId(current.displayLabel) &&
          !looksLikeRawMessagingId(rule.displayLabel)) {
        result[index] = MessagingAccessRule(
          scope: current.scope,
          value: current.value,
          label: rule.label ?? rule.value,
          spaceScope: current.spaceScope ?? rule.spaceScope,
          spaceValue: current.spaceValue ?? rule.spaceValue,
          spaceLabel: (current.spaceLabel ?? '').trim().isNotEmpty
              ? current.spaceLabel
              : rule.spaceLabel,
        );
      }
    }
    return result;
  }

  List<MessagingAccessRule> sharedSpaces() {
    final spaces = <MessagingAccessRule>[
      ...policy.sharedSpaceRules,
      ...policy.sharedMemberRules
          .where(
            (rule) =>
                (rule.spaceScope ?? '').isNotEmpty &&
                (rule.spaceValue ?? '').isNotEmpty,
          )
          .map(
            (rule) => MessagingAccessRule(
              scope: rule.spaceScope!,
              value: rule.spaceValue!,
              label: rule.spaceLabel,
            ),
          ),
      ...policy.sharedParticipationRules.map(
        (rule) => MessagingAccessRule(
          scope: rule.scope,
          value: rule.value,
          label: rule.label,
        ),
      ),
      ...catalog.suggestedTargets
          .where((target) => target.bucket == 'sharedSpaceRules')
          .map((target) => target.asRule),
      ...catalog.discoveredTargets
          .where((target) => target.bucket == 'sharedSpaceRules')
          .map((target) => target.asRule),
    ];
    return dedupeRules(spaces).where((rule) => rule.isSharedSpace).toList();
  }

  bool allowsUntagged(MessagingAccessRule space) {
    for (final rule in policy.sharedParticipationRules) {
      if (rule.scope == space.scope && rule.value == space.value) {
        return rule.allowUntagged;
      }
    }
    return policy.defaultAllowUntaggedInShared;
  }

  void addRule(
    _MessagingRuleSelection selection,
    void Function(void Function()) setLocalState,
  ) {
    setLocalState(() {
      switch (selection.bucket) {
        case 'directRules':
          policy = policy.copyWith(
            directPolicy: policy.directPolicy == 'disabled'
                ? 'allowlist'
                : policy.directPolicy,
            directRules: dedupeRules(<MessagingAccessRule>[
              ...policy.directRules,
              selection.rule,
            ]),
          );
          break;
        case 'sharedActorRules':
          policy = policy.copyWith(
            directPolicy: policy.directPolicy == 'disabled'
                ? 'allowlist'
                : policy.directPolicy,
            sharedPolicy: policy.sharedPolicy == 'disabled'
                ? 'allowlist'
                : policy.sharedPolicy,
            sharedActorRules: dedupeRules(<MessagingAccessRule>[
              ...policy.sharedActorRules,
              selection.rule,
            ]),
          );
          break;
        case 'sharedMemberRules':
          policy = policy.copyWith(
            sharedPolicy: policy.sharedPolicy == 'disabled'
                ? 'allowlist'
                : policy.sharedPolicy,
            sharedMemberRules: dedupeRules(<MessagingAccessRule>[
              ...policy.sharedMemberRules,
              selection.rule,
            ]),
          );
          break;
        default:
          policy = policy.copyWith(
            sharedPolicy: policy.sharedPolicy == 'disabled'
                ? 'allowlist'
                : policy.sharedPolicy,
            sharedSpaceRules: dedupeRules(<MessagingAccessRule>[
              ...policy.sharedSpaceRules,
              selection.rule,
            ]),
          );
      }
    });
  }

  void removeRule(
    String bucket,
    MessagingAccessRule rule,
    void Function(void Function()) setLocalState,
  ) {
    setLocalState(() {
      switch (bucket) {
        case 'directRules':
          policy = policy.copyWith(
            directRules: policy.directRules
                .where((item) => item.id != rule.id)
                .toList(growable: false),
          );
          break;
        case 'sharedActorRules':
          policy = policy.copyWith(
            sharedActorRules: policy.sharedActorRules
                .where((item) => item.id != rule.id)
                .toList(growable: false),
          );
          break;
        case 'sharedMemberRules':
          policy = policy.copyWith(
            sharedMemberRules: policy.sharedMemberRules
                .where((item) => item.id != rule.id)
                .toList(growable: false),
          );
          break;
        default:
          policy = policy.copyWith(
            sharedSpaceRules: policy.sharedSpaceRules
                .where((item) => item.id != rule.id)
                .toList(growable: false),
          );
      }
    });
  }

  await showDialog<void>(
    context: context,
    builder: (dialogContext) {
      return StatefulBuilder(
        builder: (context, setLocalState) {
          final capabilities = catalog.capabilities;
          final participationSpaces = sharedSpaces();
          final previewCatalog = MessagingAccessCatalog(
            platform: catalog.platform,
            policy: policy,
            capabilities: capabilities,
            discoveredTargets: catalog.discoveredTargets,
            suggestedTargets: catalog.suggestedTargets,
            summary: catalog.summary,
          );

          return AlertDialog(
            backgroundColor: _bgCard,
            insetPadding: const EdgeInsets.symmetric(
              horizontal: 24,
              vertical: 18,
            ),
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(24),
            ),
            title: Row(
              children: <Widget>[
                Container(
                  width: 42,
                  height: 42,
                  decoration: BoxDecoration(
                    color: platform.accent.withValues(alpha: 0.12),
                    borderRadius: BorderRadius.circular(13),
                  ),
                  child: Icon(Icons.forum_outlined, color: platform.accent),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Text(
                        appStrings.whoCanMessageOnArg1(platform.label),
                        style: TextStyle(fontWeight: FontWeight.w800),
                      ),
                      Text(
                        appStrings.chooseWhoArg1TalksToAnd(agentName),
                        style: TextStyle(
                          color: _textSecondary,
                          fontSize: 13,
                          fontWeight: FontWeight.w400,
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
            content: SizedBox(
              width: 760,
              child: SingleChildScrollView(
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    MessagingAccessSummaryCard(
                      accent: platform.accent,
                      headline: previewCatalog.accessHeadline(
                        agentName: agentName,
                      ),
                      hint: previewCatalog.accessHint(agentName: agentName),
                      details: previewCatalog.accessDetailChips,
                    ),
                    const SizedBox(height: 18),
                    if (capabilities.supportsDirectPolicy)
                      _AccessModeField(
                        icon: Icons.chat_bubble_outline_rounded,
                        label: appStrings.privateChats,
                        description: appStrings.whoCanSendArg1AOne(agentName),
                        value: policy.directPolicy,
                        shared: false,
                        agentName: agentName,
                        onChanged: (value) => setLocalState(() {
                          policy = policy.copyWith(directPolicy: value);
                        }),
                      ),
                    if (capabilities.supportsSharedPolicy) ...<Widget>[
                      const SizedBox(height: 12),
                      _AccessModeField(
                        icon: Icons.groups_2_outlined,
                        label: appStrings.groupsAndChannels,
                        description: appStrings.whoCanTalkToArg1In(agentName),
                        value: policy.sharedPolicy,
                        shared: true,
                        modes: capabilities.sharedModes,
                        agentName: agentName,
                        onChanged: (value) => setLocalState(() {
                          policy = policy.copyWith(sharedPolicy: value);
                        }),
                      ),
                    ],
                    if (capabilities.supportsUntaggedGroupToggle) ...<Widget>[
                      const SizedBox(height: 16),
                      _GroupParticipationSection(
                        spaces: participationSpaces,
                        agentName: agentName,
                        approvedOnly: policy.sharedPolicy == 'allowlist',
                        supportsMentionGate: capabilities.supportsMentionGate,
                        defaultAllowUntagged:
                            policy.defaultAllowUntaggedInShared,
                        allowsUntagged: allowsUntagged,
                        onShowDecisions: () => _showGroupDecisionsDialog(
                          context,
                          platform: platform,
                          agentName: agentName,
                          onLoad: onLoadDecisions,
                        ),
                        onEdit: () async {
                          final selection = await _showSocialIntelligencePicker(
                            context,
                            spaces: participationSpaces,
                            agentName: agentName,
                            approvedOnly: policy.sharedPolicy == 'allowlist',
                            supportsMentionGate:
                                capabilities.supportsMentionGate,
                            defaultAllowUntagged:
                                policy.defaultAllowUntaggedInShared,
                            allowsUntagged: allowsUntagged,
                          );
                          if (selection == null) return;
                          setLocalState(() {
                            final selectedKeys = <String>{
                              for (final space in participationSpaces)
                                '${space.scope}:${space.value}',
                            };
                            policy = policy.copyWith(
                              defaultAllowUntaggedInShared:
                                  selection.defaultAllowUntagged,
                              sharedParticipationRules:
                                  <MessagingSharedParticipationRule>[
                                    ...policy.sharedParticipationRules.where(
                                      (rule) => !selectedKeys.contains(rule.id),
                                    ),
                                    ...selection.participationRules,
                                  ],
                            );
                          });
                        },
                      ),
                    ],
                    const SizedBox(height: 18),
                    Text(
                      appStrings.approvedPeopleAndGroups,
                      style: TextStyle(
                        fontWeight: FontWeight.w800,
                        fontSize: 15,
                      ),
                    ),
                    const SizedBox(height: 4),
                    Text(
                      policy.directPolicy == 'allowlist' ||
                              policy.sharedPolicy == 'allowlist'
                          ? appStrings.addThePeopleAndGroupsArg1Is(agentName)
                          : appStrings.theseListsAreOptionalUnlessA,
                      style: TextStyle(color: _textSecondary, height: 1.35),
                    ),
                    const SizedBox(height: 12),
                    Wrap(
                      spacing: 10,
                      runSpacing: 10,
                      children: <Widget>[
                        FilledButton.icon(
                          onPressed: () async {
                            final selection =
                                await _showMessagingAccessRulePicker(
                                  context,
                                  platform: platform,
                                  catalog: catalog,
                                );
                            if (selection != null) {
                              addRule(selection, setLocalState);
                            }
                          },
                          icon: Icon(Icons.add_rounded),
                          label: Text(appStrings.addPeopleOrGroups),
                        ),
                        OutlinedButton.icon(
                          onPressed: () async {
                            final refreshed = await onRefreshCatalog();
                            if (!context.mounted) return;
                            setLocalState(() {
                              catalog = refreshed;
                            });
                          },
                          icon: Icon(Icons.travel_explore_rounded),
                          label: Text(appStrings.findRecentChats),
                        ),
                      ],
                    ),
                    if (capabilities.supportsDirectPolicy) ...<Widget>[
                      const SizedBox(height: 18),
                      _AccessRuleSection(
                        icon: Icons.chat_bubble_outline_rounded,
                        title: appStrings.peopleInPrivateChats,
                        subtitle: appStrings.thesePeopleCanMessageArg1One(
                          agentName,
                        ),
                        rules: policy.directRules,
                        emptyLabel: appStrings.noOneAddedYet,
                        onRemove: (rule) =>
                            removeRule('directRules', rule, setLocalState),
                      ),
                    ],
                    if (capabilities.supportsSharedPolicy) ...<Widget>[
                      const SizedBox(height: 16),
                      _AccessRuleSection(
                        icon: Icons.groups_2_outlined,
                        title: capabilities.requireSharedActor
                            ? appStrings.whereArg1Listens(agentName)
                            : appStrings.wholeGroups,
                        subtitle: capabilities.requireSharedActor
                            ? appStrings
                                  .arg1WatchesThesePlacesForMentionsAnyone(
                                    agentName,
                                  )
                            : appStrings.everyoneInTheseGroupsChannelsOr(
                                agentName,
                              ),
                        rules: policy.sharedSpaceRules,
                        emptyLabel: appStrings.noGroupsAddedYet,
                        onRemove: (rule) =>
                            removeRule('sharedSpaceRules', rule, setLocalState),
                      ),
                      const SizedBox(height: 16),
                      _AccessRuleSection(
                        icon: Icons.person_outline_rounded,
                        title: appStrings.thesePeopleAnywhere,
                        subtitle: capabilities.requireSharedActor
                            ? appStrings.thesePeopleCanAskArg1WhereverThey(
                                agentName,
                              )
                            : appStrings.thesePeopleCanMessageArg1In(agentName),
                        rules: policy.sharedActorRules,
                        emptyLabel: appStrings.noPeopleAddedYet,
                        onRemove: (rule) =>
                            removeRule('sharedActorRules', rule, setLocalState),
                      ),
                      const SizedBox(height: 16),
                      _AccessRuleSection(
                        icon: Icons.person_pin_circle_outlined,
                        title: appStrings.thesePeopleInOneGroup,
                        subtitle: appStrings.thesePeopleCanOnlyMessageArg1(
                          agentName,
                        ),
                        rules: policy.sharedMemberRules,
                        emptyLabel: appStrings.noGroupSpecificPeopleAddedYet,
                        onRemove: (rule) => removeRule(
                          'sharedMemberRules',
                          rule,
                          setLocalState,
                        ),
                        showSpace: true,
                      ),
                    ],
                  ],
                ),
              ),
            ),
            actions: <Widget>[
              TextButton(
                onPressed: () => Navigator.of(dialogContext).pop(),
                child: Text(appStrings.cancel),
              ),
              FilledButton(
                onPressed: () async {
                  await onSave(policy);
                  if (dialogContext.mounted) {
                    Navigator.of(dialogContext).pop();
                  }
                },
                child: Text(appStrings.saveChanges),
              ),
            ],
          );
        },
      );
    },
  );
}

class _AccessModeField extends StatelessWidget {
  const _AccessModeField({
    required this.icon,
    required this.label,
    required this.description,
    required this.value,
    required this.onChanged,
    required this.agentName,
    this.shared = false,
    this.modes = const <String>['allowlist', 'open', 'disabled'],
  });

  final IconData icon;
  final String label;
  final String description;
  final String value;
  final ValueChanged<String> onChanged;
  final String agentName;
  final bool shared;

  /// The modes this platform offers; public platforms leave out 'open'.
  final List<String> modes;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: _bgCard,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: _borderLight),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Icon(icon, color: _accent),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text(label, style: TextStyle(fontWeight: FontWeight.w700)),
                const SizedBox(height: 3),
                Text(description, style: TextStyle(color: _textSecondary)),
                const SizedBox(height: 12),
                Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  children: <Widget>[
                    if (modes.contains('allowlist'))
                      ChoiceChip(
                        avatar: Icon(Icons.verified_user_outlined, size: 18),
                        label: Text(appStrings.approvedOnly),
                        selected: value == 'allowlist',
                        onSelected: (_) => onChanged('allowlist'),
                      ),
                    if (modes.contains('open'))
                      ChoiceChip(
                        avatar: Icon(Icons.public_rounded, size: 18),
                        label: Text(appStrings.anyone),
                        selected: value == 'open',
                        onSelected: (_) => onChanged('open'),
                      ),
                    if (modes.contains('disabled'))
                      ChoiceChip(
                        avatar: Icon(Icons.block_rounded, size: 18),
                        label: Text(appStrings.noOne),
                        selected: value == 'disabled',
                        onSelected: (_) => onChanged('disabled'),
                      ),
                  ],
                ),
                const SizedBox(height: 10),
                Text(
                  messagingAccessModeHelp(
                    value,
                    shared: shared,
                    agentName: agentName,
                  ),
                  style: TextStyle(
                    color: _textSecondary,
                    height: 1.35,
                    fontSize: 13,
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _SocialIntelligenceSelection {
  const _SocialIntelligenceSelection({
    required this.defaultAllowUntagged,
    required this.participationRules,
  });

  final bool defaultAllowUntagged;
  final List<MessagingSharedParticipationRule> participationRules;
}

class _GroupParticipationSection extends StatelessWidget {
  const _GroupParticipationSection({
    required this.spaces,
    required this.agentName,
    required this.approvedOnly,
    required this.supportsMentionGate,
    required this.defaultAllowUntagged,
    required this.allowsUntagged,
    required this.onEdit,
    required this.onShowDecisions,
  });

  final List<MessagingAccessRule> spaces;
  final String agentName;
  final bool approvedOnly;
  final bool supportsMentionGate;
  final bool defaultAllowUntagged;
  final bool Function(MessagingAccessRule) allowsUntagged;
  final VoidCallback onEdit;
  final VoidCallback onShowDecisions;

  @override
  Widget build(BuildContext context) {
    final enabledSpaces = spaces.where(allowsUntagged).toList(growable: false);
    final summaryText = spaces.isEmpty
        ? appStrings.noGroupsFoundYet
        : enabledSpaces.isEmpty
        ? defaultAllowUntagged
              ? appStrings.onForNewGroupsOnly
              : appStrings.onlyWhenArg1IsTagged(agentName)
        : enabledSpaces.length == spaces.length
        ? appStrings.onForAllArg1Groups(spaces.length)
        : appStrings.onForArg1OfArg2Groups(enabledSpaces.length, spaces.length);

    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: _bgCard,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: _borderLight),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Row(
            children: <Widget>[
              Icon(Icons.chat_bubble_outline_rounded, color: _accent),
              const SizedBox(width: 10),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Text(
                      appStrings.socialIntelligence2,
                      style: TextStyle(fontWeight: FontWeight.w700),
                    ),
                    const SizedBox(height: 3),
                    Text(
                      approvedOnly
                          ? supportsMentionGate
                                ? appStrings.arg1StillOnlyHearsPeopleAndGroups(
                                    agentName,
                                  )
                                : appStrings.arg1StillOnlyHearsPeopleAndGroups2(
                                    agentName,
                                  )
                          : supportsMentionGate
                          ? appStrings.ifSomeoneTagsArg1OrRepliesArg1(agentName)
                          : appStrings.chooseWhichGroupsArg1ShouldJoin(
                              agentName,
                            ),
                      style: TextStyle(color: _textSecondary, height: 1.35),
                    ),
                  ],
                ),
              ),
            ],
          ),
          const SizedBox(height: 12),
          if (spaces.isEmpty) ...<Widget>[
            Container(
              width: double.infinity,
              padding: const EdgeInsets.all(12),
              decoration: BoxDecoration(
                color: _bgSecondary,
                borderRadius: BorderRadius.circular(12),
              ),
              child: Text(
                appStrings.noGroupsFoundYetAfterArg1(agentName),
                style: TextStyle(color: _textMuted),
              ),
            ),
            const SizedBox(height: 12),
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: <Widget>[
                OutlinedButton.icon(
                  onPressed: onEdit,
                  icon: Icon(Icons.tune_rounded),
                  label: Text(appStrings.defaultForNewGroups),
                ),
                TextButton.icon(
                  onPressed: onShowDecisions,
                  icon: Icon(Icons.history_rounded),
                  label: Text(appStrings.recentDecisions),
                ),
              ],
            ),
          ] else ...<Widget>[
            Container(
              width: double.infinity,
              padding: const EdgeInsets.all(12),
              decoration: BoxDecoration(
                color: _bgSecondary,
                borderRadius: BorderRadius.circular(12),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Text(
                    summaryText,
                    style: TextStyle(fontWeight: FontWeight.w600),
                  ),
                  const SizedBox(height: 4),
                  Text(
                    defaultAllowUntagged
                        ? approvedOnly
                              ? appStrings.newGroupsWillLetArg1JoinOrdinary(
                                  agentName,
                                )
                              : appStrings.newGroupsWillLetArg1JoinOrdinary2(
                                  agentName,
                                )
                        : approvedOnly
                        ? appStrings.newGroupsStayQuietUnlessAnApproved(
                            agentName,
                          )
                        : appStrings.newGroupsStayQuietUnlessSomeone(agentName),
                    style: TextStyle(color: _textSecondary, height: 1.35),
                  ),
                  if (enabledSpaces.isNotEmpty) ...<Widget>[
                    const SizedBox(height: 10),
                    Wrap(
                      spacing: 8,
                      runSpacing: 8,
                      children: <Widget>[
                        ...enabledSpaces
                            .take(4)
                            .map(
                              (space) => Chip(
                                avatar: Icon(
                                  Icons.chat_bubble_outline_rounded,
                                  size: 16,
                                  color: _accent,
                                ),
                                label: Text(space.displayLabel),
                              ),
                            ),
                        if (enabledSpaces.length > 4)
                          Chip(
                            label: Text(
                              appStrings.arg1More(enabledSpaces.length - 4),
                            ),
                          ),
                      ],
                    ),
                  ],
                ],
              ),
            ),
            const SizedBox(height: 12),
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: <Widget>[
                FilledButton.icon(
                  onPressed: onEdit,
                  icon: Icon(Icons.tune_rounded),
                  label: Text(appStrings.chooseGroups),
                ),
                TextButton.icon(
                  onPressed: onShowDecisions,
                  icon: Icon(Icons.history_rounded),
                  label: Text(appStrings.recentDecisions),
                ),
              ],
            ),
          ],
        ],
      ),
    );
  }
}

Future<_SocialIntelligenceSelection?> _showSocialIntelligencePicker(
  BuildContext context, {
  required List<MessagingAccessRule> spaces,
  required String agentName,
  required bool approvedOnly,
  required bool supportsMentionGate,
  required bool defaultAllowUntagged,
  required bool Function(MessagingAccessRule) allowsUntagged,
}) {
  return showDialog<_SocialIntelligenceSelection>(
    context: context,
    builder: (dialogContext) {
      return _SocialIntelligencePickerDialog(
        spaces: spaces,
        agentName: agentName,
        approvedOnly: approvedOnly,
        supportsMentionGate: supportsMentionGate,
        defaultAllowUntagged: defaultAllowUntagged,
        allowsUntagged: allowsUntagged,
      );
    },
  );
}

class _SocialIntelligencePickerDialog extends StatefulWidget {
  const _SocialIntelligencePickerDialog({
    required this.spaces,
    required this.agentName,
    required this.approvedOnly,
    required this.supportsMentionGate,
    required this.defaultAllowUntagged,
    required this.allowsUntagged,
  });

  final List<MessagingAccessRule> spaces;
  final String agentName;
  final bool approvedOnly;
  final bool supportsMentionGate;
  final bool defaultAllowUntagged;
  final bool Function(MessagingAccessRule) allowsUntagged;

  @override
  State<_SocialIntelligencePickerDialog> createState() =>
      _SocialIntelligencePickerDialogState();
}

class _SocialIntelligencePickerDialogState
    extends State<_SocialIntelligencePickerDialog> {
  static const String _filterAll = 'all';
  static const String _filterOn = 'on';
  static const String _filterOff = 'off';

  late final TextEditingController _searchController;
  late bool _defaultAllowUntagged;
  late final Set<String> _enabledIds;
  String _filter = _filterAll;

  @override
  void initState() {
    super.initState();
    _searchController = TextEditingController();
    _defaultAllowUntagged = widget.defaultAllowUntagged;
    _enabledIds = <String>{
      for (final space in widget.spaces)
        if (widget.allowsUntagged(space)) space.id,
    };
  }

  @override
  void dispose() {
    _searchController.dispose();
    super.dispose();
  }

  bool _isEnabled(MessagingAccessRule space) => _enabledIds.contains(space.id);

  void _setEnabled(MessagingAccessRule space, bool enabled) {
    setState(() {
      if (enabled) {
        _enabledIds.add(space.id);
      } else {
        _enabledIds.remove(space.id);
      }
    });
  }

  List<MessagingAccessRule> get _filteredSpaces {
    final query = _searchController.text.trim().toLowerCase();
    return widget.spaces
        .where((space) {
          final enabled = _isEnabled(space);
          if (_filter == _filterOn && !enabled) return false;
          if (_filter == _filterOff && enabled) return false;
          if (_filter != _filterAll &&
              _filter != _filterOn &&
              _filter != _filterOff &&
              space.scope != _filter) {
            return false;
          }
          if (query.isEmpty) return true;
          final haystack = appStrings
              .arg1Arg2Arg3Arg42(
                space.displayLabel,
                space.scopeLabel,
                space.scope,
                space.value,
              )
              .toLowerCase();
          return haystack.contains(query);
        })
        .toList(growable: false);
  }

  Map<String, List<MessagingAccessRule>> get _groupedSpaces {
    final grouped = <String, List<MessagingAccessRule>>{};
    for (final space in _filteredSpaces) {
      grouped.putIfAbsent(space.scopeLabel, () => <MessagingAccessRule>[]);
      grouped[space.scopeLabel]!.add(space);
    }
    return grouped;
  }

  List<String> get _availableScopes {
    final seen = <String>{};
    final scopes = <String>[];
    for (final space in widget.spaces) {
      if (seen.add(space.scope)) {
        scopes.add(space.scope);
      }
    }
    return scopes;
  }

  _SocialIntelligenceSelection _selection() {
    return _SocialIntelligenceSelection(
      defaultAllowUntagged: _defaultAllowUntagged,
      participationRules: widget.spaces
          .map(
            (space) => MessagingSharedParticipationRule(
              scope: space.scope,
              value: space.value,
              label: space.label,
              allowUntagged: _isEnabled(space),
            ),
          )
          .toList(growable: false),
    );
  }

  IconData _scopeIcon(String scope) {
    switch (scope) {
      case 'group':
        return Icons.groups_2_outlined;
      case 'channel':
        return Icons.tag_rounded;
      case 'server':
        return Icons.dns_outlined;
      case 'room':
        return Icons.meeting_room_outlined;
      case 'chat':
        return Icons.forum_outlined;
      default:
        return Icons.chat_bubble_outline_rounded;
    }
  }

  @override
  Widget build(BuildContext context) {
    final grouped = _groupedSpaces;
    final enabledCount = widget.spaces.where(_isEnabled).length;
    final query = _searchController.text.trim();

    return Center(
      child: ConstrainedBox(
        constraints: BoxConstraints(
          maxWidth: 560,
          minWidth: 320,
          maxHeight: MediaQuery.sizeOf(context).height * 0.82,
        ),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 24),
          child: Material(
            color: _bgCard,
            borderRadius: BorderRadius.circular(20),
            elevation: 24,
            shadowColor: Colors.black.withValues(alpha: 0.5),
            child: Container(
              decoration: BoxDecoration(
                borderRadius: BorderRadius.circular(20),
                border: Border.all(color: _borderLight),
              ),
              child: ClipRRect(
                borderRadius: BorderRadius.circular(20),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: <Widget>[
                    Padding(
                      padding: const EdgeInsets.fromLTRB(20, 16, 10, 8),
                      child: Row(
                        children: <Widget>[
                          Container(
                            width: 40,
                            height: 40,
                            decoration: BoxDecoration(
                              color: _accent.withValues(alpha: 0.12),
                              borderRadius: BorderRadius.circular(12),
                            ),
                            child: Icon(
                              Icons.chat_bubble_outline_rounded,
                              color: _accent,
                            ),
                          ),
                          const SizedBox(width: 12),
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: <Widget>[
                                Text(
                                  appStrings.socialIntelligence2,
                                  style: TextStyle(
                                    fontSize: 17,
                                    fontWeight: FontWeight.w800,
                                    color: _textPrimary,
                                  ),
                                ),
                                Text(
                                  enabledCount == 0
                                      ? widget.approvedOnly
                                            ? appStrings
                                                  .onlyWhenAnApprovedPersonTagsArg1(
                                                    widget.agentName,
                                                  )
                                            : appStrings
                                                  .onlyWhenArg1IsTaggedUnlessYou(
                                                    widget.agentName,
                                                  )
                                      : widget.approvedOnly
                                      ? appStrings
                                            .arg1OfArg2GroupsJoinOrdinaryChat(
                                              enabledCount,
                                              widget.spaces.length,
                                            )
                                      : appStrings.arg1OfArg2GroupsJoinOrdinary(
                                          enabledCount,
                                          widget.spaces.length,
                                        ),
                                  style: TextStyle(
                                    color: _textSecondary,
                                    fontSize: 13,
                                  ),
                                ),
                              ],
                            ),
                          ),
                          IconButton(
                            onPressed: () => Navigator.of(context).pop(),
                            icon: Icon(
                              Icons.close_rounded,
                              size: 20,
                              color: _textSecondary,
                            ),
                            style: IconButton.styleFrom(
                              minimumSize: const Size(36, 36),
                              padding: EdgeInsets.zero,
                              tapTargetSize: MaterialTapTargetSize.shrinkWrap,
                            ),
                          ),
                        ],
                      ),
                    ),
                    Padding(
                      padding: const EdgeInsets.fromLTRB(20, 0, 20, 12),
                      child: Text(
                        widget.approvedOnly
                            ? widget.supportsMentionGate
                                  ? appStrings.thisDoesNotApproveNewPeopleTags(
                                      widget.agentName,
                                    )
                                  : appStrings.thisDoesNotApproveNewPeopleTurn(
                                      widget.agentName,
                                    )
                            : widget.supportsMentionGate
                            ? appStrings.tagsAndRepliesAlwaysGetAResponse(
                                widget.agentName,
                              )
                            : appStrings.turnAGroupOnIfArg1(widget.agentName),
                        style: TextStyle(
                          color: _textSecondary,
                          height: 1.35,
                          fontSize: 13,
                        ),
                      ),
                    ),
                    Padding(
                      padding: const EdgeInsets.fromLTRB(14, 0, 14, 10),
                      child: TextField(
                        controller: _searchController,
                        autofocus: true,
                        onChanged: (_) => setState(() {}),
                        style: TextStyle(color: _textPrimary, fontSize: 14),
                        decoration: InputDecoration(
                          hintText: appStrings.searchGroups,
                          hintStyle: TextStyle(color: _textMuted, fontSize: 14),
                          prefixIcon: Icon(
                            Icons.search_rounded,
                            size: 18,
                            color: _textMuted,
                          ),
                          suffixIcon: query.isNotEmpty
                              ? IconButton(
                                  onPressed: () => setState(() {
                                    _searchController.clear();
                                  }),
                                  icon: Icon(
                                    Icons.cancel_rounded,
                                    size: 16,
                                    color: _textMuted,
                                  ),
                                )
                              : null,
                          isDense: true,
                          contentPadding: const EdgeInsets.symmetric(
                            vertical: 10,
                          ),
                          filled: true,
                          fillColor: _bgSecondary,
                          border: OutlineInputBorder(
                            borderRadius: BorderRadius.circular(12),
                            borderSide: BorderSide(color: _border),
                          ),
                          enabledBorder: OutlineInputBorder(
                            borderRadius: BorderRadius.circular(12),
                            borderSide: BorderSide(color: _border),
                          ),
                          focusedBorder: OutlineInputBorder(
                            borderRadius: BorderRadius.circular(12),
                            borderSide: BorderSide(color: _accent, width: 1.5),
                          ),
                        ),
                      ),
                    ),
                    Padding(
                      padding: const EdgeInsets.fromLTRB(14, 0, 14, 10),
                      child: Wrap(
                        spacing: 8,
                        runSpacing: 8,
                        children: <Widget>[
                          ChoiceChip(
                            label: Text(appStrings.all),
                            selected: _filter == _filterAll,
                            onSelected: (_) =>
                                setState(() => _filter = _filterAll),
                          ),
                          ChoiceChip(
                            label: Text(appStrings.on),
                            selected: _filter == _filterOn,
                            onSelected: (_) =>
                                setState(() => _filter = _filterOn),
                          ),
                          ChoiceChip(
                            label: Text(appStrings.off),
                            selected: _filter == _filterOff,
                            onSelected: (_) =>
                                setState(() => _filter = _filterOff),
                          ),
                          ..._availableScopes.map(
                            (scope) => ChoiceChip(
                              avatar: Icon(_scopeIcon(scope), size: 16),
                              label: Text(
                                MessagingAccessRule(
                                  scope: scope,
                                  value: scope,
                                ).scopeLabel,
                              ),
                              selected: _filter == scope,
                              onSelected: (_) =>
                                  setState(() => _filter = scope),
                            ),
                          ),
                        ],
                      ),
                    ),
                    Padding(
                      padding: const EdgeInsets.fromLTRB(14, 0, 14, 8),
                      child: Container(
                        decoration: BoxDecoration(
                          color: _bgSecondary,
                          borderRadius: BorderRadius.circular(12),
                        ),
                        child: SwitchListTile(
                          contentPadding: const EdgeInsets.symmetric(
                            horizontal: 12,
                            vertical: 2,
                          ),
                          title: Text(
                            appStrings.onByDefaultForNewGroups,
                            style: TextStyle(fontWeight: FontWeight.w600),
                          ),
                          subtitle: Text(
                            appStrings.groupsArg1HasNotSeenYet(
                              widget.agentName,
                            ),
                            style: TextStyle(color: _textSecondary),
                          ),
                          value: _defaultAllowUntagged,
                          onChanged: (value) => setState(() {
                            _defaultAllowUntagged = value;
                          }),
                        ),
                      ),
                    ),
                    Divider(height: 1, thickness: 1, color: _border),
                    Flexible(
                      child: widget.spaces.isEmpty
                          ? Padding(
                              padding: const EdgeInsets.all(28),
                              child: Text(
                                appStrings.noGroupsFoundYetAfterArg12(
                                  widget.agentName,
                                ),
                                style: TextStyle(color: _textMuted),
                                textAlign: TextAlign.center,
                              ),
                            )
                          : _filteredSpaces.isEmpty
                          ? Padding(
                              padding: const EdgeInsets.all(36),
                              child: Column(
                                mainAxisSize: MainAxisSize.min,
                                children: <Widget>[
                                  Icon(
                                    Icons.search_off_rounded,
                                    size: 36,
                                    color: _textMuted,
                                  ),
                                  const SizedBox(height: 12),
                                  Text(
                                    query.isEmpty
                                        ? appStrings.noGroupsInThisCategory
                                        : appStrings.noResultsForArg1(query),
                                    style: TextStyle(
                                      color: _textSecondary,
                                      fontSize: 14,
                                    ),
                                  ),
                                ],
                              ),
                            )
                          : ListView(
                              padding: const EdgeInsets.fromLTRB(10, 8, 10, 12),
                              shrinkWrap: true,
                              children: grouped.entries
                                  .expand((entry) {
                                    return <Widget>[
                                      Padding(
                                        padding: const EdgeInsets.fromLTRB(
                                          8,
                                          8,
                                          8,
                                          4,
                                        ),
                                        child: Text(
                                          entry.key,
                                          style: TextStyle(
                                            fontWeight: FontWeight.w700,
                                            color: _textSecondary,
                                            fontSize: 12,
                                            letterSpacing: 0.3,
                                          ),
                                        ),
                                      ),
                                      ...entry.value.map((space) {
                                        final enabled = _isEnabled(space);
                                        return Container(
                                          margin: const EdgeInsets.only(
                                            bottom: 6,
                                          ),
                                          decoration: BoxDecoration(
                                            color: _bgSecondary,
                                            borderRadius: BorderRadius.circular(
                                              12,
                                            ),
                                          ),
                                          child: SwitchListTile(
                                            contentPadding:
                                                const EdgeInsets.symmetric(
                                                  horizontal: 12,
                                                  vertical: 2,
                                                ),
                                            secondary: Icon(
                                              enabled
                                                  ? Icons
                                                        .chat_bubble_outline_rounded
                                                  : _scopeIcon(space.scope),
                                              color: enabled
                                                  ? _accent
                                                  : _textMuted,
                                            ),
                                            title: Text(
                                              space.displayLabel,
                                              style: TextStyle(
                                                fontWeight: FontWeight.w600,
                                              ),
                                            ),
                                            subtitle: Text(
                                              enabled
                                                  ? widget.approvedOnly
                                                        ? appStrings
                                                              .arg1JoinsOrdinaryChatWithApprovedPeople(
                                                                widget
                                                                    .agentName,
                                                              )
                                                        : appStrings
                                                              .arg1CanJoinOrdinaryChat(
                                                                widget
                                                                    .agentName,
                                                              )
                                                  : widget.approvedOnly
                                                  ? appStrings
                                                        .arg1OnlyRepliesWhenAnApprovedPerson(
                                                          widget.agentName,
                                                        )
                                                  : appStrings
                                                        .arg1OnlyRepliesWhenTagged(
                                                          widget.agentName,
                                                        ),
                                              style: TextStyle(
                                                color: _textSecondary,
                                              ),
                                            ),
                                            value: enabled,
                                            onChanged: (value) =>
                                                _setEnabled(space, value),
                                          ),
                                        );
                                      }),
                                    ];
                                  })
                                  .toList(growable: false),
                            ),
                    ),
                    Padding(
                      padding: const EdgeInsets.fromLTRB(14, 10, 14, 14),
                      child: Row(
                        children: <Widget>[
                          TextButton(
                            onPressed: () => Navigator.of(context).pop(),
                            child: Text(appStrings.cancel),
                          ),
                          const Spacer(),
                          FilledButton(
                            onPressed: () =>
                                Navigator.of(context).pop(_selection()),
                            child: Text(appStrings.apply),
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _AccessRuleSection extends StatelessWidget {
  const _AccessRuleSection({
    required this.title,
    required this.subtitle,
    required this.rules,
    required this.emptyLabel,
    required this.onRemove,
    this.icon,
    this.showSpace = false,
  });

  final IconData? icon;
  final String title;
  final String subtitle;
  final List<MessagingAccessRule> rules;
  final String emptyLabel;
  final ValueChanged<MessagingAccessRule> onRemove;
  final bool showSpace;

  IconData _scopeIcon(String scope) {
    switch (scope) {
      case 'group':
        return Icons.groups_2_outlined;
      case 'channel':
        return Icons.tag_rounded;
      case 'server':
        return Icons.dns_outlined;
      case 'room':
        return Icons.meeting_room_outlined;
      case 'phone_number':
        return Icons.phone_outlined;
      case 'email':
        return Icons.alternate_email_rounded;
      case 'role':
        return Icons.badge_outlined;
      case 'user':
      case 'dm':
        return Icons.person_outline_rounded;
      default:
        return Icons.chat_bubble_outline_rounded;
    }
  }

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: _bgCard,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: _borderLight),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Row(
            children: <Widget>[
              if (icon != null) ...<Widget>[
                Icon(icon, color: _accent, size: 20),
                const SizedBox(width: 8),
              ],
              Expanded(
                child: Text(
                  title,
                  style: TextStyle(fontWeight: FontWeight.w700),
                ),
              ),
            ],
          ),
          const SizedBox(height: 4),
          Text(subtitle, style: TextStyle(color: _textSecondary, height: 1.35)),
          const SizedBox(height: 12),
          if (rules.isEmpty)
            Text(emptyLabel, style: TextStyle(color: _textMuted))
          else
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: rules
                  .map((rule) {
                    final spaceSuffix =
                        showSpace && rule.spaceDisplayLabel.isNotEmpty
                        ? appStrings.inArg1(rule.spaceDisplayLabel)
                        : '';
                    return Chip(
                      avatar: Icon(_scopeIcon(rule.scope), size: 16),
                      label: Text('${rule.displayLabel}$spaceSuffix'),
                      deleteIcon: Icon(Icons.close_rounded, size: 18),
                      onDeleted: () => onRemove(rule),
                    );
                  })
                  .toList(growable: false),
            ),
        ],
      ),
    );
  }
}

Future<_MessagingRuleSelection?> _showMessagingAccessRulePicker(
  BuildContext context, {
  required MessagingPlatformDescriptor platform,
  required MessagingAccessCatalog catalog,
}) async {
  // Use BottomSheet for contextual actions, AlertDialog for confirmations.
  return showModalBottomSheet<_MessagingRuleSelection>(
    context: context,
    isScrollControlled: true,
    backgroundColor: _bgCard,
    builder: (sheetContext) =>
        _MessagingAccessRulePickerSheet(platform: platform, catalog: catalog),
  );
}

class _MessagingAccessRulePickerSheet extends StatefulWidget {
  const _MessagingAccessRulePickerSheet({
    required this.platform,
    required this.catalog,
  });

  final MessagingPlatformDescriptor platform;
  final MessagingAccessCatalog catalog;

  @override
  State<_MessagingAccessRulePickerSheet> createState() =>
      _MessagingAccessRulePickerSheetState();
}

class _MessagingAccessRulePickerSheetState
    extends State<_MessagingAccessRulePickerSheet> {
  late final TextEditingController _queryController;
  late final TextEditingController _valueController;
  late final TextEditingController _spaceValueController;
  late String _selectedBucket;
  late String _selectedScope;
  late String _selectedSpaceScope;
  late bool _showManualEntry;

  @override
  void initState() {
    super.initState();
    _queryController = TextEditingController();
    _valueController = TextEditingController();
    _spaceValueController = TextEditingController();
    _showManualEntry =
        widget.catalog.discoveredTargets.isEmpty &&
        widget.catalog.suggestedTargets.isEmpty;
    _selectedBucket =
        widget.catalog.capabilities.sharedActorRuleScopes.isNotEmpty
        ? 'sharedActorRules'
        : _directOnlyScopes().isNotEmpty
        ? 'directRules'
        : (widget.catalog.capabilities.sharedSpaceRuleScopes.isNotEmpty
              ? 'sharedSpaceRules'
              : 'sharedActorRules');
    _selectedScope =
        widget.catalog.capabilities.sharedActorRuleScopes.isNotEmpty
        ? widget.catalog.capabilities.sharedActorRuleScopes.first
        : _directOnlyScopes().isNotEmpty
        ? _directOnlyScopes().first
        : (widget.catalog.capabilities.sharedSpaceRuleScopes.isNotEmpty
              ? widget.catalog.capabilities.sharedSpaceRuleScopes.first
              : (widget.catalog.capabilities.sharedActorRuleScopes.isNotEmpty
                    ? widget.catalog.capabilities.sharedActorRuleScopes.first
                    : 'chat'));
    _selectedSpaceScope =
        widget.catalog.capabilities.sharedSpaceRuleScopes.isNotEmpty
        ? widget.catalog.capabilities.sharedSpaceRuleScopes.first
        : 'chat';
  }

  @override
  void dispose() {
    _queryController.dispose();
    _valueController.dispose();
    _spaceValueController.dispose();
    super.dispose();
  }

  @override
  void didUpdateWidget(covariant _MessagingAccessRulePickerSheet oldWidget) {
    super.didUpdateWidget(oldWidget);
    _syncSelectedScope();
  }

  List<String> _scopesForBucket() {
    switch (_selectedBucket) {
      case 'directRules':
        return _directOnlyScopes();
      case 'sharedActorRules':
      case 'sharedMemberRules':
        return widget.catalog.capabilities.sharedActorRuleScopes;
      default:
        return widget.catalog.capabilities.sharedSpaceRuleScopes;
    }
  }

  List<String> _directOnlyScopes() {
    final sharedActorScopes = widget.catalog.capabilities.sharedActorRuleScopes
        .toSet();
    return widget.catalog.capabilities.directRuleScopes
        .where((scope) => !sharedActorScopes.contains(scope))
        .toList(growable: false);
  }

  void _syncSelectedScope() {
    final availableScopes = _scopesForBucket();
    if (availableScopes.isEmpty || availableScopes.contains(_selectedScope)) {
      return;
    }
    _selectedScope = availableScopes.first;
  }

  void _submitManualRule(BuildContext context) {
    final value = _valueController.text.trim();
    if (value.isEmpty) return;
    final isMemberRule = _selectedBucket == 'sharedMemberRules';
    final spaceValue = _spaceValueController.text.trim();
    if (isMemberRule && spaceValue.isEmpty) return;
    Navigator.of(context).pop(
      _MessagingRuleSelection(
        bucket: _selectedBucket,
        rule: MessagingAccessRule(
          scope: _selectedScope,
          value: value,
          spaceScope: isMemberRule ? _selectedSpaceScope : null,
          spaceValue: isMemberRule ? spaceValue : null,
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final availableScopes = _scopesForBucket();
    final query = _queryController.text.trim().toLowerCase();
    final allTargets = <MessagingAccessTarget>[
      ...widget.catalog.suggestedTargets,
      ...widget.catalog.discoveredTargets,
    ];
    bool matchesQuery(MessagingAccessTarget target) {
      if (query.isEmpty) return true;
      final haystack = appStrings
          .arg1Arg2Arg3Arg42(
            target.label,
            target.subtitle,
            target.scope,
            target.value,
          )
          .toLowerCase();
      return haystack.contains(query);
    }

    final targets = allTargets
        .where((target) {
          if (target.bucket != _selectedBucket) return false;
          return matchesQuery(target);
        })
        .toList(growable: false);
    final memberActorTargets = allTargets
        .where(
          (target) =>
              target.bucket == 'sharedActorRules' && matchesQuery(target),
        )
        .toList(growable: false);
    final memberSpaceTargets = allTargets
        .where(
          (target) =>
              target.bucket == 'sharedSpaceRules' && matchesQuery(target),
        )
        .toList(growable: false);

    return Padding(
      padding: EdgeInsets.only(
        left: 20,
        right: 20,
        top: 18,
        bottom: MediaQuery.of(context).viewInsets.bottom + 20,
      ),
      child: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Text(
              appStrings.addSomeoneOrAGroup,
              style: TextStyle(fontSize: 18, fontWeight: FontWeight.w800),
            ),
            const SizedBox(height: 6),
            Text(
              appStrings.pickFromRecentArg1ChatsOr(widget.platform.label),
              style: TextStyle(color: _textSecondary, height: 1.35),
            ),
            const SizedBox(height: 16),
            Text(
              appStrings.whatAreYouAdding,
              style: TextStyle(fontWeight: FontWeight.w700),
            ),
            const SizedBox(height: 8),
            Wrap(
              spacing: 8,
              runSpacing: 8,
              children: <Widget>[
                if (_directOnlyScopes().isNotEmpty)
                  ChoiceChip(
                    label: Text(appStrings.privateChat),
                    selected: _selectedBucket == 'directRules',
                    onSelected: (_) => setState(() {
                      _selectedBucket = 'directRules';
                      _syncSelectedScope();
                    }),
                  ),
                if (widget
                    .catalog
                    .capabilities
                    .sharedSpaceRuleScopes
                    .isNotEmpty)
                  ChoiceChip(
                    label: Text(appStrings.wholeGroup),
                    selected: _selectedBucket == 'sharedSpaceRules',
                    onSelected: (_) => setState(() {
                      _selectedBucket = 'sharedSpaceRules';
                      _syncSelectedScope();
                    }),
                  ),
                if (widget
                    .catalog
                    .capabilities
                    .sharedActorRuleScopes
                    .isNotEmpty)
                  ChoiceChip(
                    label: Text(appStrings.thisPersonAnywhere),
                    selected: _selectedBucket == 'sharedActorRules',
                    onSelected: (_) => setState(() {
                      _selectedBucket = 'sharedActorRules';
                      _syncSelectedScope();
                    }),
                  ),
                if (widget
                        .catalog
                        .capabilities
                        .sharedActorRuleScopes
                        .isNotEmpty &&
                    widget
                        .catalog
                        .capabilities
                        .sharedSpaceRuleScopes
                        .isNotEmpty)
                  ChoiceChip(
                    label: Text(appStrings.thisPersonInOneGroup),
                    selected: _selectedBucket == 'sharedMemberRules',
                    onSelected: (_) => setState(() {
                      _selectedBucket = 'sharedMemberRules';
                      _syncSelectedScope();
                    }),
                  ),
              ],
            ),
            const SizedBox(height: 14),
            TextField(
              controller: _queryController,
              onChanged: (_) => setState(() {}),
              decoration: InputDecoration(
                prefixIcon: Icon(Icons.search_rounded),
                labelText: appStrings.searchRecentPeopleAndGroups,
              ),
            ),
            const SizedBox(height: 16),
            if (targets.isNotEmpty) ...<Widget>[
              Text(
                appStrings.recentChats,
                style: TextStyle(fontWeight: FontWeight.w700),
              ),
              const SizedBox(height: 8),
              ...targets.take(10).map((target) {
                return ListTile(
                  contentPadding: EdgeInsets.zero,
                  leading: Icon(
                    target.bucket == 'sharedSpaceRules'
                        ? Icons.groups_2_outlined
                        : Icons.person_outline_rounded,
                    color: _accent,
                  ),
                  title: Text(target.label),
                  subtitle: Text(
                    target.subtitle.ifEmpty(
                      messagingScopePickerLabel(target.scope),
                    ),
                  ),
                  trailing: Icon(Icons.add_circle_outline_rounded),
                  onTap: () => Navigator.of(context).pop(
                    _MessagingRuleSelection(
                      bucket: target.bucket,
                      rule: target.asRule,
                    ),
                  ),
                );
              }),
              const Divider(height: 24),
            ],
            if (_selectedBucket == 'sharedMemberRules' &&
                (memberActorTargets.isNotEmpty ||
                    memberSpaceTargets.isNotEmpty)) ...<Widget>[
              if (memberActorTargets.isNotEmpty) ...<Widget>[
                Text(
                  appStrings.chooseAPerson,
                  style: TextStyle(fontWeight: FontWeight.w700),
                ),
                const SizedBox(height: 8),
                Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  children: memberActorTargets
                      .take(10)
                      .map((target) {
                        return ActionChip(
                          label: Text(target.label),
                          onPressed: () => setState(() {
                            _selectedScope = target.scope;
                            _valueController.text = target.value;
                            _showManualEntry = true;
                          }),
                        );
                      })
                      .toList(growable: false),
                ),
                const SizedBox(height: 14),
              ],
              if (memberSpaceTargets.isNotEmpty) ...<Widget>[
                Text(
                  appStrings.chooseTheirGroup,
                  style: TextStyle(fontWeight: FontWeight.w700),
                ),
                const SizedBox(height: 8),
                Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  children: memberSpaceTargets
                      .take(10)
                      .map((target) {
                        return ActionChip(
                          label: Text(target.label),
                          onPressed: () => setState(() {
                            _selectedSpaceScope = target.scope;
                            _spaceValueController.text = target.value;
                            _showManualEntry = true;
                          }),
                        );
                      })
                      .toList(growable: false),
                ),
                const SizedBox(height: 14),
              ],
              const Divider(height: 10),
            ],
            if (!_showManualEntry)
              TextButton.icon(
                onPressed: () => setState(() => _showManualEntry = true),
                icon: Icon(Icons.edit_outlined),
                label: Text(appStrings.addByNameOrIdInstead),
              )
            else ...<Widget>[
              Text(
                appStrings.addByNameOrId,
                style: TextStyle(fontWeight: FontWeight.w700),
              ),
              const SizedBox(height: 8),
              if (availableScopes.isNotEmpty)
                InputDecorator(
                  decoration: InputDecoration(labelText: appStrings.type),
                  child: DropdownButtonHideUnderline(
                    child: DropdownButton<String>(
                      value: _selectedScope,
                      isExpanded: true,
                      items: availableScopes
                          .map(
                            (scope) => DropdownMenuItem<String>(
                              value: scope,
                              child: Text(messagingScopePickerLabel(scope)),
                            ),
                          )
                          .toList(growable: false),
                      onChanged: (value) {
                        if (value != null) {
                          setState(() => _selectedScope = value);
                        }
                      },
                    ),
                  ),
                ),
              const SizedBox(height: 12),
              TextField(
                controller: _valueController,
                decoration: InputDecoration(
                  labelText: _selectedBucket == 'sharedMemberRules'
                      ? 'Person'
                      : _selectedBucket == 'sharedSpaceRules'
                      ? appStrings.groupOrChannel
                      : appStrings.personOrChat,
                  helperText: widget.catalog.capabilities.manualEntryHint
                      .ifEmpty(appStrings.useANamePhoneNumberOr),
                  helperMaxLines: 3,
                ),
                onSubmitted: _selectedBucket == 'sharedMemberRules'
                    ? null
                    : (_) => _submitManualRule(context),
              ),
              if (_selectedBucket == 'sharedMemberRules') ...<Widget>[
                const SizedBox(height: 12),
                InputDecorator(
                  decoration: InputDecoration(labelText: appStrings.groupType),
                  child: DropdownButtonHideUnderline(
                    child: DropdownButton<String>(
                      value: _selectedSpaceScope,
                      isExpanded: true,
                      items: widget.catalog.capabilities.sharedSpaceRuleScopes
                          .map(
                            (scope) => DropdownMenuItem<String>(
                              value: scope,
                              child: Text(messagingScopePickerLabel(scope)),
                            ),
                          )
                          .toList(growable: false),
                      onChanged: (value) {
                        if (value != null) {
                          setState(() => _selectedSpaceScope = value);
                        }
                      },
                    ),
                  ),
                ),
                const SizedBox(height: 12),
                TextField(
                  controller: _spaceValueController,
                  decoration: InputDecoration(
                    labelText: appStrings.groupChannelOrRoom,
                  ),
                  onSubmitted: (_) => _submitManualRule(context),
                ),
              ],
              const SizedBox(height: 14),
              Align(
                alignment: Alignment.centerRight,
                child: FilledButton.icon(
                  onPressed: () => _submitManualRule(context),
                  icon: Icon(Icons.add_rounded),
                  label: Text(appStrings.add),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _MessagingWebhookCard extends StatelessWidget {
  const _MessagingWebhookCard({
    required this.url,
    required this.platformLabel,
    required this.agentName,
  });

  final String url;
  final String platformLabel;
  final String agentName;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: _bgSecondary,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: _borderLight),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Text(
            appStrings.incomingMessages,
            style: TextStyle(fontWeight: FontWeight.w700),
          ),
          const SizedBox(height: 4),
          Text(
            appStrings.ifArg1AsksForAWebhook(platformLabel, agentName),
            style: TextStyle(color: _textSecondary, height: 1.35),
          ),
          const SizedBox(height: 10),
          Row(
            children: <Widget>[
              Expanded(
                child: SelectableText(
                  url,
                  style: TextStyle(fontSize: 12, color: _textPrimary),
                ),
              ),
              IconButton(
                tooltip: appStrings.copyWebhookUrl,
                onPressed: () async {
                  await Clipboard.setData(ClipboardData(text: url));
                  if (!context.mounted) return;
                  ScaffoldMessenger.of(context).showSnackBar(
                    SnackBar(content: Text(appStrings.webhookUrlCopied)),
                  );
                },
                icon: Icon(Icons.copy_outlined, size: 18),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

// ──────────────────────────────────────────────────────────────────────────────

Future<void> _openPersonalMessagingConfig(
  BuildContext context,
  NeoAgentController controller,
  MessagingPlatformDescriptor platform,
) async {
  if (platform.connectMethod == MessagingConnectMethod.integration) {
    return _connectIntegrationMessagingPlatform(context, controller, platform);
  }
  if (platform.connectMethod == MessagingConnectMethod.mailbox) {
    return _openMailboxMessagingConfig(context, controller, platform);
  }
  switch (platform.id) {
    case 'whatsapp':
      return _openWhatsAppModeDialog(context, controller, platform);
    default:
      return _openGenericMessagingConfigHelper(context, controller, platform);
  }
}

Future<void> _connectIntegrationMessagingPlatform(
  BuildContext context,
  NeoAgentController controller,
  MessagingPlatformDescriptor platform,
) async {
  final messenger = ScaffoldMessenger.maybeOf(context);
  try {
    await controller.connectIntegrationMessagingPlatform(platform);
    messenger?.showSnackBar(
      SnackBar(
        content: Text(
          appStrings.arg1ConnectedChooseRepositoriesAndPeople(platform.label),
        ),
      ),
    );
  } catch (error) {
    messenger?.showSnackBar(
      SnackBar(
        content: Text(
          appStrings.failedToConnectArg1Arg2(
            platform.label,
            controller.friendlyErrorMessage(error),
          ),
        ),
      ),
    );
  }
}

bool readWhatsAppSelfChatMode(NeoAgentController controller) {
  final saved = _jsonMap(
    _decodeMaybeJson(controller.settings['whatsapp_config']),
  );
  return saved['selfChatMode'] == true ||
      saved['selfChatMode']?.toString() == 'true';
}

Future<void> _openWhatsAppModeDialog(
  BuildContext context,
  NeoAgentController controller,
  MessagingPlatformDescriptor platform,
) async {
  var selfChatMode = readWhatsAppSelfChatMode(controller);

  await showDialog<void>(
    context: context,
    builder: (dialogContext) {
      return StatefulBuilder(
        builder: (dialogContext, setLocalState) {
          Widget modeTile({
            required bool value,
            required IconData icon,
            required String title,
            required String description,
          }) {
            final selected = selfChatMode == value;
            return Padding(
              padding: const EdgeInsets.only(bottom: 10),
              child: InkWell(
                borderRadius: BorderRadius.circular(10),
                onTap: () => setLocalState(() => selfChatMode = value),
                child: Container(
                  padding: const EdgeInsets.all(14),
                  decoration: BoxDecoration(
                    borderRadius: BorderRadius.circular(10),
                    color: selected
                        ? platform.accent.withValues(alpha: 0.08)
                        : Colors.transparent,
                    border: Border.all(
                      color: selected ? platform.accent : _borderLight,
                    ),
                  ),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Icon(
                        icon,
                        size: 20,
                        color: selected ? platform.accent : _textSecondary,
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: <Widget>[
                            Text(
                              title,
                              style: TextStyle(
                                color: _textPrimary,
                                fontWeight: FontWeight.w700,
                              ),
                            ),
                            const SizedBox(height: 4),
                            Text(
                              description,
                              style: TextStyle(
                                color: _textSecondary,
                                height: 1.4,
                                fontSize: 13,
                              ),
                            ),
                          ],
                        ),
                      ),
                      Icon(
                        selected
                            ? Icons.check_circle_rounded
                            : Icons.radio_button_unchecked_rounded,
                        size: 20,
                        color: selected ? platform.accent : _textMuted,
                      ),
                    ],
                  ),
                ),
              ),
            );
          }

          return AlertDialog(
            backgroundColor: _bgCard,
            insetPadding: const EdgeInsets.symmetric(
              horizontal: 24,
              vertical: 18,
            ),
            title: Row(
              children: <Widget>[
                Container(
                  width: 42,
                  height: 42,
                  decoration: BoxDecoration(
                    color: platform.accent.withValues(alpha: 0.12),
                    borderRadius: BorderRadius.circular(13),
                  ),
                  child: Icon(platform.icon, color: platform.accent),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Text(
                        appStrings.connectWhatsapp,
                        style: TextStyle(fontWeight: FontWeight.w800),
                      ),
                      Text(
                        appStrings.pickHowArg1UsesThisAccount(
                          controller.activeAgentLabel,
                        ),
                        style: TextStyle(
                          color: _textSecondary,
                          fontSize: 13,
                          fontWeight: FontWeight.w400,
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
            content: SizedBox(
              width: 560,
              child: SingleChildScrollView(
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    modeTile(
                      value: false,
                      icon: Icons.smartphone_rounded,
                      title: appStrings.separateAccount,
                      description:
                          appStrings.whatsappSeparateAccountDescription,
                    ),
                    modeTile(
                      value: true,
                      icon: Icons.bookmark_border_rounded,
                      title: appStrings.personalSelfChat,
                      description: appStrings.whatsappSelfChatDescription,
                    ),
                    const SizedBox(height: 4),
                    Text(
                      selfChatMode
                          ? appStrings.notesYouWriteToYourselfStartA
                          : appStrings.chooseWhoMayMessageTheAgent,
                      style: TextStyle(color: _textSecondary, height: 1.4),
                    ),
                  ],
                ),
              ),
            ),
            actions: <Widget>[
              TextButton(
                onPressed: () => Navigator.of(dialogContext).pop(),
                child: Text(appStrings.cancel),
              ),
              FilledButton(
                onPressed: () {
                  // The QR code shows on the page behind this dialog, so the
                  // dialog closes first; errors surface on the page instead.
                  Navigator.of(dialogContext).pop();
                  final config = <String, dynamic>{
                    'selfChatMode': selfChatMode,
                  };
                  _connectMessagingPlatformHelper(
                    context,
                    controller,
                    platform: platform.id,
                    platformLabel: platform.label,
                    config: config,
                    configSnapshot: <String, dynamic>{
                      platform.settingsKey: jsonEncode(config),
                    },
                  );
                },
                child: Text(appStrings.connect),
              ),
            ],
          );
        },
      );
    },
  );
}

Future<bool> _connectMessagingPlatformHelper(
  BuildContext context,
  NeoAgentController controller, {
  required String platform,
  required String platformLabel,
  Map<String, dynamic>? config,
  Map<String, dynamic>? configSnapshot,
}) async {
  try {
    await controller.connectMessagingPlatform(
      platform: platform,
      config: config,
      configSnapshot: configSnapshot,
    );
    return true;
  } catch (error) {
    if (!context.mounted) return false;
    final messenger = ScaffoldMessenger.maybeOf(context);
    messenger?.showSnackBar(
      SnackBar(
        content: Text(
          appStrings.failedToConnectArg1Arg2(
            platformLabel,
            controller.friendlyErrorMessage(error),
          ),
        ),
      ),
    );
    return false;
  }
}

Future<void> _openGenericMessagingConfigHelper(
  BuildContext context,
  NeoAgentController controller,
  MessagingPlatformDescriptor platform,
) async {
  final saved = _jsonMap(
    _decodeMaybeJson(controller.settings[platform.settingsKey]),
  );
  final textControllers = <String, TextEditingController>{};
  final boolValues = <String, bool>{};
  for (final field in platform.configFields) {
    final savedValue = field.settingsKey == null
        ? saved[field.key]
        : controller.settings[field.storageKey];
    if (field.kind == MessagingConfigFieldKind.boolean) {
      boolValues[field.key] =
          savedValue == true || savedValue?.toString() == 'true';
    } else {
      textControllers[field.key] = TextEditingController(
        text: savedValue?.toString() ?? field.defaultValue ?? '',
      );
    }
  }

  final formKey = GlobalKey<FormState>();
  var connecting = false;
  String? connectError;

  await showDialog<void>(
    context: context,
    builder: (context) {
      return _DisposesDialogResources(
        resources: textControllers.values,
        child: StatefulBuilder(
          builder: (context, setLocalState) {
            return AlertDialog(
              backgroundColor: _bgCard,
              insetPadding: const EdgeInsets.symmetric(
                horizontal: 24,
                vertical: 18,
              ),
              title: Row(
                children: <Widget>[
                  Container(
                    width: 42,
                    height: 42,
                    decoration: BoxDecoration(
                      color: platform.accent.withValues(alpha: 0.12),
                      borderRadius: BorderRadius.circular(13),
                    ),
                    child: Icon(platform.icon, color: platform.accent),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: <Widget>[
                        Text(
                          appStrings.connectArg1(platform.label),
                          style: TextStyle(fontWeight: FontWeight.w800),
                        ),
                        Text(
                          platform.subtitle,
                          style: TextStyle(
                            color: _textSecondary,
                            fontSize: 13,
                            fontWeight: FontWeight.w400,
                          ),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
              content: _ScrollableDialogBody(
                width: 620,
                child: Form(
                  key: formKey,
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Text(
                        platform.configFields.isEmpty
                            ? appStrings.nothingExtraIsNeededConnectToStart(
                                platform.label,
                              )
                            : appStrings.enterTheDetailsArg1GaveYou(
                                platform.label,
                                controller.activeAgentLabel,
                              ),
                        style: TextStyle(color: _textSecondary, height: 1.4),
                      ),
                      const SizedBox(height: 16),
                      if (platform.setupInstructions != null) ...<Widget>[
                        Text(platform.setupInstructions!),
                        const SizedBox(height: AppSpacing.md),
                      ],
                      if (platform.configFields.isEmpty)
                        const SizedBox.shrink()
                      else
                        ...platform.configFields.map((field) {
                          if (field.kind == MessagingConfigFieldKind.boolean) {
                            return Padding(
                              padding: const EdgeInsets.only(bottom: 8),
                              child: SwitchListTile(
                                contentPadding: EdgeInsets.zero,
                                title: Text(field.label),
                                subtitle: field.hint == null
                                    ? null
                                    : Text(
                                        field.hint!,
                                        style: TextStyle(color: _textSecondary),
                                      ),
                                value: boolValues[field.key] ?? false,
                                onChanged: (value) {
                                  setLocalState(() {
                                    boolValues[field.key] = value;
                                  });
                                },
                              ),
                            );
                          }
                          final fieldController = textControllers[field.key]!;
                          return Padding(
                            padding: const EdgeInsets.only(bottom: 12),
                            child: TextFormField(
                              autovalidateMode:
                                  AutovalidateMode.onUserInteraction,
                              controller: fieldController,
                              enabled: !connecting,
                              validator: (value) =>
                                  field.isRequired &&
                                      (value == null || value.trim().isEmpty)
                                  ? appStrings.uxFieldRequired(field.label)
                                  : null,
                              obscureText:
                                  field.obscure ||
                                  field.kind ==
                                      MessagingConfigFieldKind.password,
                              minLines:
                                  field.kind ==
                                      MessagingConfigFieldKind.multiline
                                  ? 4
                                  : 1,
                              maxLines:
                                  field.kind ==
                                      MessagingConfigFieldKind.multiline
                                  ? 8
                                  : 1,
                              decoration: InputDecoration(
                                labelText: field.label,
                                helperText: field.hint,
                                helperMaxLines: 3,
                              ),
                            ),
                          );
                        }),
                      const SizedBox(height: 8),
                      if (platform.receivesViaWebhook)
                        _MessagingWebhookCard(
                          url:
                              '${controller.backendUrl}/api/messaging/webhook/${platform.id}',
                          platformLabel: platform.label,
                          agentName: controller.activeAgentLabel,
                        ),
                    ],
                  ),
                ),
              ),
              actions: <Widget>[
                _DialogFormActions(
                  busy: connecting,
                  busyLabel: appStrings.connecting,
                  error: connectError,
                  submitLabel: appStrings.connect,
                  onSubmit: () async {
                    if (!_validateDialogForm(formKey)) return;
                    setLocalState(() {
                      connecting = true;
                      connectError = null;
                    });
                    final config = <String, dynamic>{};
                    final snapshot = <String, dynamic>{};
                    for (final field in platform.configFields) {
                      if (field.kind == MessagingConfigFieldKind.boolean ||
                          !field.includeInConfig) {
                        continue;
                      }
                      final controller = textControllers[field.key];
                      final value = controller?.text.trim() ?? '';
                      if (value.isNotEmpty) config[field.key] = value;
                    }
                    for (final field in platform.configFields) {
                      if (field.kind == MessagingConfigFieldKind.boolean) {
                        final value = boolValues[field.key] ?? false;
                        if (field.includeInConfig) {
                          config[field.key] = value;
                        }
                        if (field.settingsKey != null) {
                          snapshot[field.storageKey] = value;
                        }
                      } else if (field.settingsKey != null) {
                        final controller = textControllers[field.key];
                        final value = controller?.text.trim() ?? '';
                        if (value.isNotEmpty) {
                          snapshot[field.storageKey] = value;
                        }
                      }
                    }
                    snapshot[platform.settingsKey] = jsonEncode(config);
                    try {
                      await controller.connectMessagingPlatform(
                        platform: platform.id,
                        config: config,
                        configSnapshot: snapshot,
                      );
                      if (context.mounted) Navigator.of(context).pop();
                    } catch (error) {
                      if (!context.mounted) return;
                      setLocalState(() {
                        connecting = false;
                        connectError = controller.friendlyErrorMessage(error);
                      });
                    }
                  },
                ),
              ],
            );
          },
        ),
      );
    },
  );
}

/// Tasks the server moved to the background keep working while the chat stays
/// free. Each one can be opened in the Runs page or stopped from here.
class _BackgroundTasksPanel extends StatefulWidget {
  const _BackgroundTasksPanel({required this.controller});

  final NeoAgentController controller;

  @override
  State<_BackgroundTasksPanel> createState() => _BackgroundTasksPanelState();
}

class _BackgroundTasksPanelState extends State<_BackgroundTasksPanel> {
  final _RunClock _clock = _RunClock();

  @override
  void dispose() {
    _clock.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final controller = widget.controller;
    final tasks = controller.backgroundTasks;
    return Card(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(18, 14, 8, 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Text(
              '${appStrings.backgroundTasks} · ${tasks.length}',
              style: GoogleFonts.geistMono(fontSize: 11.5, color: _textMuted),
            ),
            const SizedBox(height: 4),
            for (final run in tasks)
              InkWell(
                borderRadius: BorderRadius.circular(8),
                onTap: () => unawaited(controller.openRunDetails(run.id)),
                child: Padding(
                  padding: const EdgeInsets.symmetric(vertical: 2),
                  child: Row(
                    children: <Widget>[
                      _RunStatusGlyph(status: run.status),
                      const SizedBox(width: 10),
                      Expanded(
                        child: Text(
                          run.title,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: TextStyle(
                            fontSize: 13.5,
                            fontWeight: FontWeight.w600,
                            color: _textPrimary,
                          ),
                        ),
                      ),
                      if (run.triggerLabel != 'web') ...<Widget>[
                        const SizedBox(width: 8),
                        Text(
                          run.triggerLabel,
                          style: TextStyle(fontSize: 12, color: _textMuted),
                        ),
                      ],
                      const SizedBox(width: 8),
                      _RunTimeLabel(run: run, clock: _clock),
                      IconButton(
                        tooltip: appStrings.stopRun,
                        visualDensity: VisualDensity.compact,
                        icon: Icon(
                          Icons.stop_circle_outlined,
                          size: 18,
                          color: _textMuted,
                        ),
                        onPressed: () => unawaited(controller.stopRun(run.id)),
                      ),
                    ],
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}
