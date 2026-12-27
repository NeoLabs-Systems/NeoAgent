part of 'main.dart';

void _showFormError(BuildContext context, String message) {
  if (!context.mounted) return;
  ScaffoldMessenger.of(
    context,
  ).showSnackBar(SnackBar(content: Text(message), backgroundColor: Colors.red));
}

class LogsPanel extends StatefulWidget {
  const LogsPanel({super.key, required this.controller, this.embedded = false});

  final NeoAgentController controller;
  final bool embedded;

  @override
  State<LogsPanel> createState() => _LogsPanelState();
}

class _LogsPanelState extends State<LogsPanel> {
  static const JsonEncoder _debugJsonEncoder = JsonEncoder.withIndent('  ');
  bool _isExportingRecentMessages = false;

  String _recentLogsText() =>
      widget.controller.logs.map((log) => log.clipboardLine).join('\n');

  String _prettyJson(Object? value) => _debugJsonEncoder.convert(value);

  Future<Map<String, dynamic>?> _buildRunExport(
    String runId,
    Map<String, Map<String, dynamic>> cache,
  ) async {
    if (runId.trim().isEmpty) {
      return null;
    }
    if (cache.containsKey(runId)) {
      return cache[runId];
    }
    try {
      final detail = await widget.controller.fetchRunDetail(runId);
      final payload = <String, dynamic>{
        'run': <String, dynamic>{
          'id': detail.run.id,
          'title': detail.run.title,
          'status': detail.run.status,
          'statusLabel': detail.run.statusLabel,
          'triggerSource': detail.run.triggerSource,
          'triggerLabel': detail.run.triggerLabel,
          'model': detail.run.model,
          'createdAt': detail.run.createdAt.toIso8601String(),
          'completedAt': detail.run.completedAt?.toIso8601String(),
          'durationLabel': detail.run.durationLabel,
          'totalTokens': detail.run.totalTokens,
          'error': detail.run.error,
        },
        'response': detail.response,
        'steps': detail.steps
            .map(
              (step) => <String, dynamic>{
                'id': step.id,
                'index': step.index,
                'displayIndex': step.displayIndex,
                'type': step.type,
                'status': step.status,
                'description': step.description,
                'toolName': step.toolName,
                'toolInput': step.toolInput,
                'result': step.result,
                'error': step.error,
                'tokensUsed': step.tokensUsed,
                'startedAt': step.startedAt?.toIso8601String(),
                'completedAt': step.completedAt?.toIso8601String(),
              },
            )
            .toList(),
      };
      cache[runId] = payload;
      return payload;
    } catch (error) {
      final payload = <String, dynamic>{
        'runId': runId,
        'error': formatCaughtError(error),
      };
      cache[runId] = payload;
      return payload;
    }
  }

  Future<String> _buildRecentMessagesExport() async {
    final controller = widget.controller;
    final recentMessages = controller.visibleChatMessages.reversed
        .take(5)
        .toList()
        .reversed
        .toList();
    final runCache = <String, Map<String, dynamic>>{};

    final messages = <Map<String, dynamic>>[];
    for (final entry in recentMessages) {
      final runId = entry.runId?.trim() ?? '';
      messages.add(<String, dynamic>{
        'id': entry.id,
        'role': entry.role,
        'content': entry.content,
        'platform': entry.platform,
        'senderName': entry.senderName,
        'createdAt': entry.createdAt.toIso8601String(),
        'transient': entry.transient,
        'runId': runId.isEmpty ? null : runId,
        'metadata': entry.metadata,
        'toolCalls': entry.toolCalls,
        if (runId.isNotEmpty)
          'runDetail': await _buildRunExport(runId, runCache),
      });
    }

    final export = <String, dynamic>{
      'generatedAt': DateTime.now().toIso8601String(),
      'kind': 'recent_chat_export',
      'messageCount': messages.length,
      'agent': <String, dynamic>{
        'id': controller.selectedAgentId,
        'label': controller.activeAgentLabel,
      },
      'liveRun': controller.activeRun == null
          ? null
          : <String, dynamic>{
              'runId': controller.activeRun!.runId,
              'title': controller.activeRun!.title,
              'model': controller.activeRun!.model,
              'phase': controller.activeRun!.phase,
              'iteration': controller.activeRun!.iteration,
              'pendingSteeringCount':
                  controller.activeRun!.pendingSteeringCount,
              'triggerSource': controller.activeRun!.triggerSource,
            },
      'liveToolEvents': controller.toolEvents
          .map(
            (event) => <String, dynamic>{
              'id': event.id,
              'toolName': event.toolName,
              'type': event.type,
              'status': event.status,
              'summary': event.summary,
            },
          )
          .toList(),
      'messages': messages,
    };
    return _prettyJson(export);
  }

  String _buildDebugInfo() {
    final controller = widget.controller;
    final now = DateTime.now().toIso8601String();
    final versionInfo = controller.versionInfo;
    final backendStatus = controller.backendHealthStatus;
    final lastRun = _jsonMap(backendStatus?['lastRun']);
    final lastNonEmptyRun = _jsonMap(backendStatus?['lastNonEmptyRun']);

    final snapshot = <String, dynamic>{
      'generatedAt': now,
      'platform': kIsWeb ? 'web' : defaultTargetPlatform.name,
      'session': <String, dynamic>{
        'backendUrl': controller.backendUrl,
        'authenticated': controller.isAuthenticated,
        'socketConnected': controller.socketConnected,
        'selectedSection': controller.selectedSection.label,
        'account': controller.accountLabel,
      },
      'version': <String, dynamic>{
        'name': versionInfo?['name'],
        'version': versionInfo?['version'],
        'packageVersion': versionInfo?['packageVersion'],
        'gitVersion': versionInfo?['gitVersion'],
        'gitBranch': versionInfo?['gitBranch'],
        'gitSha': versionInfo?['gitSha'],
        'deploymentMode':
            versionInfo?['deploymentMode'],
        'allowSelfUpdate':
            versionInfo?['allowSelfUpdate'],
        'releaseChannel':
            versionInfo?['releaseChannel'],
        'targetBranch':
            versionInfo?['targetBranch'],
      },
      'ai': <String, dynamic>{
        'defaultChatModel': controller.defaultChatModel,
        'defaultSubagentModel': controller.defaultSubagentModel,
        'enabledModelCount': controller.enabledModelIds.length,
        'availableModelCount': controller.supportedModels
            .where((model) => model.available)
            .length,
        'providerStatus': controller.aiProviders
            .map(
              (provider) => <String, dynamic>{
                'id': provider.id,
                'enabled': provider.enabled,
                'available': provider.available,
                'status': provider.status,
                'statusLabel': provider.statusLabel,
                'modelCount': provider.modelCount,
                'availableModelCount': provider.availableModelCount,
                'baseUrl': provider.supportsBaseUrl ? provider.baseUrl : null,
                'credentialConfigured': provider.credentialConfigured,
              },
            )
            .toList(),
      },
      'runtime': <String, dynamic>{
        'headlessBrowser': controller.headlessBrowser,
        'computerState': controller.computerRuntime['state'],
        'teachState': controller.teachRuntime['status'],
        'hasLiveRun': controller.hasLiveRun,
        'activeRun': controller.activeRun == null
            ? null
            : <String, dynamic>{
                'runId': controller.activeRun!.runId,
                'title': controller.activeRun!.title,
                'model': controller.activeRun!.model,
                'phase': controller.activeRun!.phase,
                'iteration': controller.activeRun!.iteration,
                'pendingSteeringCount':
                    controller.activeRun!.pendingSteeringCount,
                'triggerSource': controller.activeRun!.triggerSource,
              },
      },
      'health': <String, dynamic>{
        'status': backendStatus?['status'],
        'timestamp': backendStatus?['timestamp'],
        'metricsCount': _jsonList(
          backendStatus?['metrics'],
          fallbackToMapValues: true,
        ).length,
        'lastRun': lastRun.isEmpty
            ? null
            : <String, dynamic>{
                'startedAt': lastRun['started_at'],
                'completedAt': lastRun['completed_at'],
                'recordCount': lastRun['record_count'],
                'syncWindowEnd': lastRun['sync_window_end'],
                'summary': _jsonMap(lastRun['summary']),
              },
        'lastNonEmptyRun': lastNonEmptyRun.isEmpty
            ? null
            : <String, dynamic>{
                'startedAt': lastNonEmptyRun['started_at'],
                'completedAt': lastNonEmptyRun['completed_at'],
                'recordCount': lastNonEmptyRun['record_count'],
                'syncWindowEnd': lastNonEmptyRun['sync_window_end'],
                'summary': _jsonMap(lastNonEmptyRun['summary']),
              },
      },
      'recentLogs': controller.logs
          .map(
            (log) => <String, dynamic>{
              'time': log.timeLabel,
              'type': log.type,
              'source': log.source,
              'message': log.message,
            },
          )
          .toList(),
    };

    return [appStrings.neoagentDebugInfo, _prettyJson(snapshot)].join('\n\n');
  }

  Future<void> _copyLogs() async {
    final logsText = _recentLogsText();
    if (logsText.trim().isEmpty) {
      return;
    }

    await Clipboard.setData(ClipboardData(text: logsText));
    if (!mounted) {
      return;
    }

    ScaffoldMessenger.of(
      context,
    ).showSnackBar(SnackBar(content: Text(appStrings.copiedLogs)));
  }

  Future<void> _copyDebugInfo() async {
    await Clipboard.setData(ClipboardData(text: _buildDebugInfo()));
    if (!mounted) {
      return;
    }

    ScaffoldMessenger.of(
      context,
    ).showSnackBar(SnackBar(content: Text(appStrings.copiedDebugInfo)));
  }

  Future<void> _exportRecentMessages() async {
    if (_isExportingRecentMessages) {
      return;
    }
    setState(() => _isExportingRecentMessages = true);
    try {
      final exportText = await _buildRecentMessagesExport();
      await Clipboard.setData(ClipboardData(text: exportText));
      if (!mounted) {
        return;
      }
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(appStrings.copiedExportForTheLast5)),
      );
    } catch (error) {
      if (!mounted) {
        return;
      }
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            appStrings.exportFailedArg1(
              widget.controller.friendlyErrorMessage(error),
            ),
          ),
        ),
      );
    } finally {
      if (mounted) {
        setState(() => _isExportingRecentMessages = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    return ListView(
      padding: widget.embedded ? EdgeInsets.zero : _pagePadding(context),
      children: <Widget>[
        if (!widget.embedded)
          _PageTitle(
            title: appStrings.logs,
            subtitle: appStrings.mergedServerAndFlutterRuntimeLogs,
            trailing: Wrap(
              spacing: 12,
              runSpacing: 12,
              children: <Widget>[
                OutlinedButton.icon(
                  onPressed: _isExportingRecentMessages
                      ? null
                      : _exportRecentMessages,
                  icon: _isExportingRecentMessages
                      ? const SizedBox.square(
                          dimension: 16,
                          child: CircularProgressIndicator(strokeWidth: 2),
                        )
                      : Icon(Icons.ios_share_outlined),
                  label: Text(appStrings.exportLast5Messages),
                ),
                OutlinedButton.icon(
                  onPressed: _copyDebugInfo,
                  icon: Icon(Icons.bug_report_outlined),
                  label: Text(appStrings.copyDebugInfo),
                ),
                OutlinedButton.icon(
                  onPressed: widget.controller.logs.isEmpty ? null : _copyLogs,
                  icon: Icon(Icons.copy_all_outlined),
                  label: Text(appStrings.copyLogs),
                ),
                OutlinedButton.icon(
                  onPressed: widget.controller.clearLogs,
                  icon: Icon(Icons.clear_all),
                  label: Text(appStrings.clear),
                ),
              ],
            ),
          )
        else
          Align(
            alignment: Alignment.centerRight,
            child: Padding(
              padding: const EdgeInsets.only(bottom: 12),
              child: Wrap(
                spacing: 12,
                runSpacing: 12,
                children: <Widget>[
                  OutlinedButton.icon(
                    onPressed: _isExportingRecentMessages
                        ? null
                        : _exportRecentMessages,
                    icon: _isExportingRecentMessages
                        ? const SizedBox.square(
                            dimension: 16,
                            child: CircularProgressIndicator(strokeWidth: 2),
                          )
                        : Icon(Icons.ios_share_outlined),
                    label: Text(appStrings.exportLast5Messages),
                  ),
                  OutlinedButton.icon(
                    onPressed: _copyDebugInfo,
                    icon: Icon(Icons.bug_report_outlined),
                    label: Text(appStrings.copyDebugInfo),
                  ),
                  OutlinedButton.icon(
                    onPressed: widget.controller.logs.isEmpty
                        ? null
                        : _copyLogs,
                    icon: Icon(Icons.copy_all_outlined),
                    label: Text(appStrings.copyLogs),
                  ),
                  OutlinedButton.icon(
                    onPressed: widget.controller.clearLogs,
                    icon: Icon(Icons.clear_all),
                    label: Text(appStrings.clear),
                  ),
                ],
              ),
            ),
          ),
        Card(
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: widget.controller.logs.isEmpty
                ? Text(
                    appStrings.waitingForServerOrFlutterLog,
                    style: TextStyle(color: _textSecondary),
                  )
                : Column(
                    children: widget.controller.logs.map((log) {
                      return Container(
                        width: double.infinity,
                        padding: const EdgeInsets.symmetric(vertical: 6),
                        decoration: BoxDecoration(
                          border: Border(bottom: BorderSide(color: _border)),
                        ),
                        child: Text.rich(
                          TextSpan(
                            children: <InlineSpan>[
                              TextSpan(
                                text: '[${log.timeLabel}] ',
                                style: TextStyle(color: _textMuted),
                              ),
                              TextSpan(
                                text: '[${log.sourceLabel}] ',
                                style: TextStyle(color: _textSecondary),
                              ),
                              TextSpan(
                                text: log.message,
                                style: TextStyle(color: log.color),
                              ),
                            ],
                          ),
                          style: TextStyle(
                            fontSize: 12,
                            height: 1.5,
                            fontFamily: GoogleFonts.geistMono().fontFamily,
                          ),
                        ),
                      );
                    }).toList(),
                  ),
          ),
        ),
      ],
    );
  }
}

class MemoryPanel extends StatefulWidget {
  const MemoryPanel({super.key, required this.controller});

  final NeoAgentController controller;

  @override
  State<MemoryPanel> createState() => _MemoryPanelState();
}

class _MemoryPanelState extends State<MemoryPanel>
    with SingleTickerProviderStateMixin {
  late final TextEditingController _searchController;
  late final TextEditingController _llmPromptController;
  late final TextEditingController _llmImportController;
  late final TabController _tabController;
  final Set<String> _selectedMemoryIds = <String>{};
  MemoryEntity? _selectedEntity;
  List<MemoryItem>? _entityMemories;
  bool _bulkActionInFlight = false;
  bool _llmPromptLoading = false;
  bool _llmImporting = false;
  bool _llmApplyBehaviorNotes = true;
  bool _llmApplyCoreMemory = true;

  @override
  void initState() {
    super.initState();
    _searchController = TextEditingController();
    _llmPromptController = TextEditingController();
    _llmImportController = TextEditingController();
    _tabController = TabController(length: 3, vsync: this);
  }

  @override
  void dispose() {
    _searchController.dispose();
    _llmPromptController.dispose();
    _llmImportController.dispose();
    _tabController.dispose();
    super.dispose();
  }

  Future<void> _loadLlmPrompt(NeoAgentController controller) async {
    if (_llmPromptLoading) return;
    setState(() => _llmPromptLoading = true);
    try {
      final prompt = await controller.fetchMemoryTransferPrompt();
      if (!mounted) return;
      setState(() => _llmPromptController.text = prompt);
    } catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            appStrings.failedToGeneratePromptArg1(_formatCaughtError(error)),
          ),
        ),
      );
    } finally {
      if (mounted) setState(() => _llmPromptLoading = false);
    }
  }

  Future<void> _copyLlmPrompt() async {
    final prompt = _llmPromptController.text.trim();
    if (prompt.isEmpty) return;
    await Clipboard.setData(ClipboardData(text: prompt));
    if (!mounted) return;
    ScaffoldMessenger.of(
      context,
    ).showSnackBar(SnackBar(content: Text(appStrings.promptCopied)));
  }

  Future<void> _importLlmMemories(NeoAgentController controller) async {
    if (_llmImporting) return;
    final text = _llmImportController.text.trim();
    if (text.isEmpty) return;
    final confirmImport = await showDialog<bool>(
      context: context,
      builder: (context) {
        final applyTargets = <String>[
          if (_llmApplyBehaviorNotes) appStrings.behaviorNotes,
          if (_llmApplyCoreMemory) appStrings.coreMemory,
          'memories',
        ];
        return AlertDialog(
          backgroundColor: _bgCard,
          title: Text(appStrings.importMemoryTransfer),
          content: Text(
            appStrings.thisWillImportTheResponseInto(applyTargets.join(', ')),
          ),
          actions: <Widget>[
            TextButton(
              onPressed: () => Navigator.of(context).pop(false),
              child: Text(appStrings.cancel),
            ),
            FilledButton(
              onPressed: () => Navigator.of(context).pop(true),
              child: Text(appStrings.import),
            ),
          ],
        );
      },
    );
    if (confirmImport != true) return;
    setState(() => _llmImporting = true);
    try {
      final result = await controller.importMemoryTransfer(
        text,
        applyBehaviorNotes: _llmApplyBehaviorNotes,
        applyCoreMemory: _llmApplyCoreMemory,
      );
      if (!mounted) return;
      _llmImportController.clear();
      final warningText = result.warnings.isEmpty
          ? ''
          : ' ${result.warnings.join(' ')}';
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            '${appStrings.importedArg1Memories(result.importedCount)}${appStrings.arg1CoreEntries(result.coreUpdatedCount)}${result.behaviorNotesUpdated ? ' Behavior notes updated.' : ''}$warningText',
          ),
        ),
      );
    } catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(appStrings.importFailedArg1(_formatCaughtError(error))),
        ),
      );
    } finally {
      if (mounted) setState(() => _llmImporting = false);
    }
  }

  List<MemoryItem> get _visibleMemories {
    final controller = widget.controller;
    final base = controller.memoryRecallResults.isNotEmpty
        ? controller.memoryRecallResults
        : controller.memories;
    if (_selectedEntity == null) return base;
    return _entityMemories ?? const <MemoryItem>[];
  }

  List<String> get _selectedVisibleMemoryIds {
    final visibleIds = _visibleMemories.map((m) => m.id).toSet();
    return _selectedMemoryIds
        .where(visibleIds.contains)
        .toList(growable: false);
  }

  void _toggleMemorySelection(String id, bool selected) {
    setState(() {
      if (selected) {
        _selectedMemoryIds.add(id);
      } else {
        _selectedMemoryIds.remove(id);
      }
    });
  }

  void _clearMemorySelection() {
    if (_selectedMemoryIds.isEmpty) return;
    setState(() => _selectedMemoryIds.clear());
  }

  void _selectAllVisibleMemories(List<MemoryItem> memories) {
    if (memories.isEmpty) return;
    setState(() {
      _selectedMemoryIds.addAll(memories.map((m) => m.id));
    });
  }

  Future<void> _runMemorySearch(NeoAgentController controller) async {
    _clearMemorySelection();
    final query = _searchController.text.trim();
    if (query.isEmpty) {
      controller.clearMemorySearch();
    } else {
      await controller.searchMemories(query);
    }
  }

  void _resetMemorySearch(NeoAgentController controller) {
    _searchController.clear();
    _clearMemorySelection();
    _selectEntity(null);
    controller.clearMemorySearch();
  }

  Future<void> _deleteSingleMemory(
    NeoAgentController controller,
    String id,
  ) async {
    await controller.deleteMemory(id);
    if (!mounted) return;
    setState(() {
      _selectedMemoryIds.remove(id);
      _entityMemories = _entityMemories?.where((m) => m.id != id).toList();
    });
  }

  Future<void> _runBulkMemoryAction({
    required String title,
    required String message,
    required String confirmLabel,
    required Future<void> Function(List<String> ids) onConfirm,
  }) async {
    final ids = _selectedVisibleMemoryIds;
    if (ids.isEmpty || _bulkActionInFlight) return;
    await _confirmDelete(
      context,
      title: title,
      message: message,
      confirmLabel: confirmLabel,
      onConfirm: () async {
        setState(() => _bulkActionInFlight = true);
        try {
          await onConfirm(ids);
          if (!mounted) return;
          setState(() {
            _selectedMemoryIds.removeAll(ids);
            _entityMemories = _entityMemories
                ?.where((m) => !ids.contains(m.id))
                .toList();
          });
        } finally {
          if (mounted) setState(() => _bulkActionInFlight = false);
        }
      },
    );
  }

  Future<void> _selectEntity(MemoryEntity? entity) async {
    _clearMemorySelection();
    setState(() {
      _selectedEntity = entity;
      _entityMemories = null;
    });
    if (entity == null) return;
    try {
      final memories = await widget.controller.fetchEntityMemories(entity.id);
      if (!mounted || _selectedEntity?.id != entity.id) return;
      setState(() => _entityMemories = memories);
    } catch (error) {
      if (!mounted || _selectedEntity?.id != entity.id) return;
      setState(() => _entityMemories = const <MemoryItem>[]);
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text(_formatCaughtError(error))));
    }
  }

  /// Hands the memory cleanup to the agent as a normal chat run.
  void _reviewMemories(NeoAgentController controller) {
    controller.setSelectedSection(AppSection.chat);
    unawaited(controller.sendMessage(appStrings.memoryReviewPrompt));
  }

  @override
  Widget build(BuildContext context) {
    final controller = widget.controller;
    final stats = controller.memoryOverview.stats;
    final memoriesToShow = _visibleMemories;
    final selectedIds = _selectedVisibleMemoryIds.toSet();
    final selectedCount = selectedIds.length;
    final allVisibleSelected =
        memoriesToShow.isNotEmpty &&
        memoriesToShow.every((m) => selectedIds.contains(m.id));
    final showingSearchResults = controller.memoryRecallResults.isNotEmpty;
    return ListView(
      padding: _pagePadding(context),
      children: <Widget>[
        _PageTitle(
          title: appStrings.memory,
          subtitle: appStrings.longTermRecallStructuredFactsAnd,
          trailing: Wrap(
            spacing: 10,
            runSpacing: 10,
            children: <Widget>[
              OutlinedButton.icon(
                onPressed: () => _reviewMemories(controller),
                icon: Icon(Icons.auto_fix_high_outlined),
                label: Text(appStrings.memoryReview),
              ),
              FilledButton.icon(
                onPressed: () => _openMemoryCreator(context, controller),
                icon: Icon(Icons.add),
                label: Text(appStrings.addMemory),
              ),
            ],
          ),
        ),

        // --- Stats bar ---
        _EntranceMotion(
          child: Card(
            child: Padding(
              padding: const EdgeInsets.all(18),
              child: Row(
                children: <Widget>[
                  _MemoryConfidenceGauge(confidence: stats.averageConfidence),
                  const SizedBox(width: 18),
                  Expanded(
                    child: Wrap(
                      spacing: 10,
                      runSpacing: 10,
                      children: <Widget>[
                        _MemoryStatChip(
                          label: '${stats.active}',
                          caption: appStrings.active,
                          icon: Icons.memory_outlined,
                        ),
                        _MemoryStatChip(
                          label: '${stats.facts}',
                          caption: appStrings.uxMemoryFacts,
                          icon: Icons.fact_check_outlined,
                        ),
                        _MemoryStatChip(
                          label: '${stats.entities}',
                          caption: appStrings.uxMemoryEntities,
                          icon: Icons.hub_outlined,
                        ),
                        _MemoryStatChip(
                          label: '${stats.knowledgeViews}',
                          caption: appStrings.uxMemoryReflections,
                          icon: Icons.auto_stories_outlined,
                        ),
                        _MemoryStatChip(
                          label: '${stats.ingestionDocuments}',
                          caption: appStrings.uxMemoryDocuments,
                          icon: Icons.source_outlined,
                        ),
                        _MemoryStatChip(
                          label: stats.averageImportance.toStringAsFixed(1),
                          caption: appStrings.avgImp,
                          icon: Icons.priority_high_outlined,
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),

        const SizedBox(height: 16),

        // --- Entity knowledge graph ---
        if (stats.entities > 0) ...<Widget>[
          _EntranceMotion(
            child: Card(
              child: Padding(
                padding: const EdgeInsets.all(18),
                child: _EntityGraphSection(
                  controller: controller,
                  selectedEntity: _selectedEntity,
                  onEntitySelected: (entity) {
                    _selectEntity(entity);
                    if (entity != null) _tabController.animateTo(0);
                  },
                ),
              ),
            ),
          ),
          const SizedBox(height: 16),
        ],

        // --- Tabbed content ---
        _EntranceMotion(
          child: Card(
            child: Column(
              children: <Widget>[
                TabBar(
                  controller: _tabController,
                  labelColor: _accentHover,
                  unselectedLabelColor: _textSecondary,
                  indicatorColor: _accent,
                  indicatorSize: TabBarIndicatorSize.label,
                  dividerColor: _border,
                  labelStyle: const TextStyle(
                    fontWeight: FontWeight.w700,
                    fontSize: 13,
                    letterSpacing: 0.3,
                  ),
                  tabs: <Widget>[
                    Tab(
                      child: Row(
                        mainAxisSize: MainAxisSize.min,
                        children: <Widget>[
                          Icon(Icons.psychology_outlined, size: 16),
                          const SizedBox(width: 6),
                          Text(appStrings.memories),
                        ],
                      ),
                    ),
                    Tab(
                      child: Row(
                        mainAxisSize: MainAxisSize.min,
                        children: <Widget>[
                          Icon(Icons.push_pin_outlined, size: 16),
                          const SizedBox(width: 6),
                          Text(appStrings.core),
                        ],
                      ),
                    ),
                    Tab(
                      child: Row(
                        mainAxisSize: MainAxisSize.min,
                        children: <Widget>[
                          Icon(Icons.swap_horiz_outlined, size: 16),
                          const SizedBox(width: 6),
                          Text(appStrings.transfer),
                        ],
                      ),
                    ),
                  ],
                ),
                AnimatedBuilder(
                  animation: _tabController,
                  builder: (context, _) {
                    return IndexedStack(
                      index: _tabController.index,
                      children: <Widget>[
                        // --- Memories tab ---
                        Padding(
                          padding: const EdgeInsets.all(18),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: <Widget>[
                              Row(
                                children: <Widget>[
                                  Expanded(
                                    child: TextField(
                                      controller: _searchController,
                                      decoration: InputDecoration(
                                        labelText: appStrings.searchMemory,
                                        prefixIcon: Icon(
                                          Icons.search,
                                          size: 18,
                                        ),
                                      ),
                                      onSubmitted: (_) =>
                                          _runMemorySearch(controller),
                                    ),
                                  ),
                                  const SizedBox(width: 10),
                                  FilledButton(
                                    onPressed: () =>
                                        _runMemorySearch(controller),
                                    child: Text(appStrings.search),
                                  ),
                                  if (showingSearchResults ||
                                      _selectedEntity != null) ...<Widget>[
                                    const SizedBox(width: 10),
                                    OutlinedButton(
                                      onPressed: () =>
                                          _resetMemorySearch(controller),
                                      child: Text(appStrings.reset),
                                    ),
                                  ],
                                ],
                              ),
                              if (_selectedEntity != null) ...<Widget>[
                                const SizedBox(height: 10),
                                Wrap(
                                  spacing: 8,
                                  children: <Widget>[
                                    _MetaPill(
                                      label: appStrings.entityArg1(
                                        _selectedEntity!.name,
                                      ),
                                      icon: Icons.filter_alt_outlined,
                                      color: _accent,
                                    ),
                                  ],
                                ),
                              ],
                              if (memoriesToShow.isNotEmpty) ...<Widget>[
                                const SizedBox(height: 12),
                                Wrap(
                                  spacing: 8,
                                  runSpacing: 8,
                                  crossAxisAlignment: WrapCrossAlignment.center,
                                  children: <Widget>[
                                    OutlinedButton.icon(
                                      onPressed:
                                          allVisibleSelected ||
                                              _bulkActionInFlight
                                          ? null
                                          : () => _selectAllVisibleMemories(
                                              memoriesToShow,
                                            ),
                                      icon: Icon(
                                        Icons.done_all_outlined,
                                        size: 16,
                                      ),
                                      label: Text(
                                        allVisibleSelected
                                            ? appStrings.allSelected
                                            : appStrings.selectAll2,
                                      ),
                                    ),
                                    if (selectedCount > 0) ...<Widget>[
                                      OutlinedButton.icon(
                                        onPressed: _bulkActionInFlight
                                            ? null
                                            : _clearMemorySelection,
                                        icon: Icon(
                                          Icons.deselect_outlined,
                                          size: 16,
                                        ),
                                        label: Text(appStrings.clear),
                                      ),
                                      FilledButton.icon(
                                        onPressed: _bulkActionInFlight
                                            ? null
                                            : () => _runBulkMemoryAction(
                                                title: appStrings
                                                    .archiveSelectedMemories,
                                                message: appStrings
                                                    .archiveArg1Arg2(
                                                      selectedCount,
                                                      selectedCount == 1
                                                          ? 'memory'
                                                          : 'memories',
                                                    ),
                                                confirmLabel: 'Archive',
                                                onConfirm:
                                                    controller.archiveMemories,
                                              ),
                                        icon: Icon(
                                          Icons.archive_outlined,
                                          size: 16,
                                        ),
                                        label: Text(
                                          appStrings.archiveArg1(selectedCount),
                                        ),
                                      ),
                                      OutlinedButton.icon(
                                        onPressed: _bulkActionInFlight
                                            ? null
                                            : () => _runBulkMemoryAction(
                                                title: appStrings
                                                    .deleteSelectedMemories,
                                                message: appStrings
                                                    .deleteArg1Arg2Permanently(
                                                      selectedCount,
                                                      selectedCount == 1
                                                          ? 'memory'
                                                          : 'memories',
                                                    ),
                                                confirmLabel: 'Delete',
                                                onConfirm:
                                                    controller.deleteMemories,
                                              ),
                                        icon: Icon(
                                          Icons.delete_sweep_outlined,
                                          size: 16,
                                        ),
                                        label: Text(
                                          appStrings.deleteArg12(selectedCount),
                                        ),
                                      ),
                                    ],
                                  ],
                                ),
                              ],
                              const SizedBox(height: 12),
                              if (_selectedEntity != null &&
                                  _entityMemories == null)
                                const Padding(
                                  padding: EdgeInsets.symmetric(vertical: 12),
                                  child: Center(
                                    child: CircularProgressIndicator(),
                                  ),
                                )
                              else if (memoriesToShow.isEmpty)
                                Text(
                                  _selectedEntity != null
                                      ? appStrings.noMemoriesLinkedToArg1(
                                          _selectedEntity!.name,
                                        )
                                      : _searchController.text.trim().isEmpty
                                      ? appStrings.uxMemoryEmptyHint
                                      : appStrings.noMemoryEntriesFound,
                                  style: TextStyle(color: _textSecondary),
                                )
                              else
                                ...memoriesToShow.map((memory) {
                                  final isSelected = selectedIds.contains(
                                    memory.id,
                                  );
                                  return _MemoryRow(
                                    memory: memory,
                                    isSelected: isSelected,
                                    onTap: () => _toggleMemorySelection(
                                      memory.id,
                                      !isSelected,
                                    ),
                                    onCheck: (value) => _toggleMemorySelection(
                                      memory.id,
                                      value ?? false,
                                    ),
                                    onDelete: _bulkActionInFlight
                                        ? null
                                        : () => _confirmDelete(
                                            context,
                                            title: appStrings.deleteMemory,
                                            message: appStrings
                                                .thisMemoryWillBeRemovedPermanently,
                                            onConfirm: () =>
                                                _deleteSingleMemory(
                                                  controller,
                                                  memory.id,
                                                ),
                                          ),
                                  );
                                }),
                            ],
                          ),
                        ),

                        // --- Core tab ---
                        Padding(
                          padding: const EdgeInsets.all(18),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: <Widget>[
                              Row(
                                children: <Widget>[
                                  Expanded(
                                    child: Text(
                                      appStrings.keyValuePairsThatPersistAcross,
                                      style: TextStyle(color: _textSecondary),
                                    ),
                                  ),
                                  TextButton.icon(
                                    onPressed: () => _openCoreMemoryEditor(
                                      context,
                                      controller,
                                    ),
                                    icon: Icon(Icons.add),
                                    label: Text(appStrings.addEntry),
                                  ),
                                ],
                              ),
                              const SizedBox(height: 10),
                              if (controller.memoryOverview.coreEntries.isEmpty)
                                Text(
                                  appStrings.noCoreMemoryEntriesYet,
                                  style: TextStyle(color: _textSecondary),
                                )
                              else
                                ...controller.memoryOverview.coreEntries.entries
                                    .map((entry) {
                                      return Container(
                                        width: double.infinity,
                                        margin: const EdgeInsets.only(
                                          bottom: 10,
                                        ),
                                        padding: const EdgeInsets.all(12),
                                        decoration: BoxDecoration(
                                          color: _bgSecondary,
                                          borderRadius: BorderRadius.circular(
                                            12,
                                          ),
                                          border: Border.all(color: _border),
                                        ),
                                        child: Row(
                                          crossAxisAlignment:
                                              CrossAxisAlignment.start,
                                          children: <Widget>[
                                            Expanded(
                                              child: Column(
                                                crossAxisAlignment:
                                                    CrossAxisAlignment.start,
                                                children: <Widget>[
                                                  Text(
                                                    entry.key,
                                                    style: TextStyle(
                                                      fontWeight:
                                                          FontWeight.w700,
                                                    ),
                                                  ),
                                                  const SizedBox(height: 6),
                                                  Text(entry.value.toString()),
                                                ],
                                              ),
                                            ),
                                            IconButton(
                                              onPressed: () =>
                                                  _openCoreMemoryEditor(
                                                    context,
                                                    controller,
                                                    keyValue: entry,
                                                  ),
                                              icon: Icon(Icons.edit_outlined),
                                            ),
                                            IconButton(
                                              onPressed: () => _confirmDelete(
                                                context,
                                                title: appStrings
                                                    .deleteCoreMemoryEntry,
                                                message: appStrings
                                                    .removeArg1FromCoreMemory(
                                                      entry.key,
                                                    ),
                                                onConfirm: () =>
                                                    controller.deleteCoreMemory(
                                                      entry.key,
                                                    ),
                                              ),
                                              icon: Icon(Icons.delete_outline),
                                            ),
                                          ],
                                        ),
                                      );
                                    }),
                            ],
                          ),
                        ),

                        // --- Transfer tab ---
                        Padding(
                          padding: const EdgeInsets.all(18),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: <Widget>[
                              Text(
                                appStrings.generateAPromptForAnotherAi,
                                style: TextStyle(color: _textSecondary),
                              ),
                              const SizedBox(height: 12),
                              Wrap(
                                spacing: 10,
                                runSpacing: 10,
                                children: <Widget>[
                                  FilledButton.icon(
                                    onPressed: _llmPromptLoading
                                        ? null
                                        : () => _loadLlmPrompt(controller),
                                    icon: Icon(Icons.auto_awesome_outlined),
                                    label: Text(
                                      _llmPromptLoading
                                          ? 'Generating...'
                                          : appStrings.generatePrompt,
                                    ),
                                  ),
                                  OutlinedButton.icon(
                                    onPressed:
                                        _llmPromptController.text.trim().isEmpty
                                        ? null
                                        : _copyLlmPrompt,
                                    icon: Icon(Icons.copy_all_outlined),
                                    label: Text(appStrings.copyPrompt),
                                  ),
                                ],
                              ),
                              const SizedBox(height: 12),
                              TextField(
                                controller: _llmPromptController,
                                minLines: 4,
                                maxLines: 8,
                                readOnly: true,
                                decoration: InputDecoration(
                                  labelText:
                                      appStrings.promptToPasteIntoAnotherAi,
                                ),
                              ),
                              const SizedBox(height: 16),
                              SwitchListTile.adaptive(
                                contentPadding: EdgeInsets.zero,
                                value: _llmApplyBehaviorNotes,
                                onChanged: _llmImporting
                                    ? null
                                    : (value) => setState(
                                        () => _llmApplyBehaviorNotes = value,
                                      ),
                                title: Text(appStrings.applyBehaviorNotes),
                                subtitle: Text(
                                  appStrings
                                      .overwriteBehaviorNotesFromTheImport,
                                ),
                              ),
                              SwitchListTile.adaptive(
                                contentPadding: EdgeInsets.zero,
                                value: _llmApplyCoreMemory,
                                onChanged: _llmImporting
                                    ? null
                                    : (value) => setState(
                                        () => _llmApplyCoreMemory = value,
                                      ),
                                title: Text(appStrings.applyCoreMemory),
                                subtitle: Text(
                                  appStrings.updateCoreMemoryEntriesFromThe,
                                ),
                              ),
                              const SizedBox(height: 12),
                              TextField(
                                controller: _llmImportController,
                                minLines: 4,
                                maxLines: 10,
                                decoration: InputDecoration(
                                  labelText: appStrings.llmMemoryExportResponse,
                                ),
                              ),
                              const SizedBox(height: 12),
                              FilledButton.icon(
                                onPressed: _llmImporting
                                    ? null
                                    : () => _importLlmMemories(controller),
                                icon: Icon(Icons.file_download_outlined),
                                label: Text(
                                  _llmImporting ? 'Importing...' : 'Import',
                                ),
                              ),
                            ],
                          ),
                        ),
                      ],
                    );
                  },
                ),
              ],
            ),
          ),
        ),
      ],
    );
  }

  Future<void> _openMemoryCreator(
    BuildContext context,
    NeoAgentController controller,
  ) async {
    final contentController = TextEditingController();
    final importanceController = TextEditingController(text: '5');
    String category = 'episodic';

    await showDialog<void>(
      context: context,
      builder: (context) {
        return AlertDialog(
          backgroundColor: _bgCard,
          title: Text(appStrings.addMemory),
          content: SizedBox(
            width: 620,
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: <Widget>[
                DropdownButtonFormField<String>(
                  initialValue: category,
                  items: const <DropdownMenuItem<String>>[
                    DropdownMenuItem(
                      value: 'episodic',
                      child: Text('episodic'),
                    ),
                    DropdownMenuItem(
                      value: 'user_fact',
                      child: Text('user_fact'),
                    ),
                    DropdownMenuItem(
                      value: 'preference',
                      child: Text('preference'),
                    ),
                    DropdownMenuItem(
                      value: 'personality',
                      child: Text('personality'),
                    ),
                  ],
                  decoration: InputDecoration(labelText: appStrings.category),
                  onChanged: (value) {
                    if (value != null) category = value;
                  },
                ),
                const SizedBox(height: 12),
                TextField(
                  controller: importanceController,
                  decoration: InputDecoration(labelText: appStrings.importance),
                ),
                const SizedBox(height: 12),
                TextField(
                  controller: contentController,
                  minLines: 3,
                  maxLines: 5,
                  // Matches the server's memory length limit.
                  maxLength: 150,
                  decoration: InputDecoration(labelText: appStrings.content),
                ),
              ],
            ),
          ),
          actions: <Widget>[
            TextButton(
              onPressed: () => Navigator.of(context).pop(),
              child: Text(appStrings.cancel),
            ),
            FilledButton(
              onPressed: () async {
                final content = contentController.text.trim();
                if (content.isEmpty) {
                  _showFormError(
                    context,
                    appStrings.pleaseEnterTheMemoryContent,
                  );
                  return;
                }
                try {
                  await controller.createMemory(
                    content: content,
                    category: category,
                    importance:
                        int.tryParse(importanceController.text.trim()) ?? 5,
                  );
                } catch (error) {
                  if (!context.mounted) return;
                  _showFormError(
                    context,
                    controller.friendlyErrorMessage(error),
                  );
                  return;
                }
                if (context.mounted) Navigator.of(context).pop();
              },
              child: Text(appStrings.save),
            ),
          ],
        );
      },
    );
  }

  Future<void> _openCoreMemoryEditor(
    BuildContext context,
    NeoAgentController controller, {
    MapEntry<String, dynamic>? keyValue,
  }) async {
    final keyController = TextEditingController(text: keyValue?.key ?? '');
    final valueController = TextEditingController(
      text: keyValue?.value?.toString() ?? '',
    );
    await showDialog<void>(
      context: context,
      builder: (context) {
        return AlertDialog(
          backgroundColor: _bgCard,
          title: Text(
            keyValue == null
                ? appStrings.addCoreMemoryEntry
                : appStrings.editCoreMemoryEntry,
          ),
          content: SizedBox(
            width: 620,
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: <Widget>[
                TextField(
                  controller: keyController,
                  decoration: InputDecoration(labelText: appStrings.key),
                ),
                const SizedBox(height: 12),
                TextField(
                  controller: valueController,
                  minLines: 3,
                  maxLines: 8,
                  decoration: InputDecoration(labelText: appStrings.value),
                ),
              ],
            ),
          ),
          actions: <Widget>[
            TextButton(
              onPressed: () => Navigator.of(context).pop(),
              child: Text(appStrings.cancel),
            ),
            FilledButton(
              onPressed: () async {
                final key = keyController.text.trim();
                if (key.isEmpty) {
                  _showFormError(context, appStrings.pleaseEnterAKey);
                  return;
                }
                try {
                  await controller.updateCoreMemory(
                    key,
                    valueController.text.trim(),
                  );
                } catch (error) {
                  if (!context.mounted) return;
                  _showFormError(
                    context,
                    controller.friendlyErrorMessage(error),
                  );
                  return;
                }
                if (context.mounted) Navigator.of(context).pop();
              },
              child: Text(appStrings.save),
            ),
          ],
        );
      },
    );
  }
}

class _MemoryStatChip extends StatelessWidget {
  const _MemoryStatChip({
    required this.label,
    required this.caption,
    required this.icon,
  });

  final String label;
  final String caption;
  final IconData icon;

  @override
  Widget build(BuildContext context) {
    return _PanelSurface(
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
      borderRadius: BorderRadius.circular(14),
      fillColor: _bgSecondary.withValues(alpha: 0.7),
      borderColor: _borderLight,
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          Icon(icon, size: 15, color: _accentAlt),
          const SizedBox(width: 8),
          Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: <Widget>[
              Text(
                label,
                style: TextStyle(
                  fontWeight: FontWeight.w800,
                  fontSize: 15,
                  letterSpacing: -0.3,
                  color: _textPrimary,
                ),
              ),
              Text(
                caption,
                style: TextStyle(
                  fontSize: 10,
                  fontWeight: FontWeight.w600,
                  color: _textSecondary,
                  letterSpacing: 0.2,
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _MemoryConfidenceGauge extends StatefulWidget {
  const _MemoryConfidenceGauge({required this.confidence});

  final double confidence;

  @override
  State<_MemoryConfidenceGauge> createState() => _MemoryConfidenceGaugeState();
}

class _MemoryConfidenceGaugeState extends State<_MemoryConfidenceGauge>
    with SingleTickerProviderStateMixin {
  late final AnimationController _controller;
  late Animation<double> _progress;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 1200),
    );
    _progress = Tween<double>(
      begin: 0,
      end: widget.confidence,
    ).animate(CurvedAnimation(parent: _controller, curve: Curves.easeOutCubic));
    _controller.forward();
  }

  @override
  void didUpdateWidget(_MemoryConfidenceGauge oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.confidence != widget.confidence) {
      _progress = Tween<double>(begin: _progress.value, end: widget.confidence)
          .animate(
            CurvedAnimation(parent: _controller, curve: Curves.easeOutCubic),
          );
      _controller
        ..reset()
        ..forward();
    }
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return AnimatedBuilder(
      animation: _progress,
      builder: (context, child) {
        final value = _progress.value;
        final percent = (value * 100).round();
        return SizedBox(
          width: 64,
          height: 64,
          child: CustomPaint(
            painter: _RadialGaugePainter(
              progress: value,
              trackColor: _border,
              fillColor: _accent,
              glowColor: _accentHover,
            ),
            child: Center(
              child: Text(
                '$percent%',
                style: TextStyle(
                  fontSize: 13,
                  fontWeight: FontWeight.w800,
                  color: _textPrimary,
                  letterSpacing: -0.5,
                ),
              ),
            ),
          ),
        );
      },
    );
  }
}

class _RadialGaugePainter extends CustomPainter {
  const _RadialGaugePainter({
    required this.progress,
    required this.trackColor,
    required this.fillColor,
    required this.glowColor,
  });

  final double progress;
  final Color trackColor;
  final Color fillColor;
  final Color glowColor;

  @override
  void paint(Canvas canvas, Size size) {
    final center = Offset(size.width / 2, size.height / 2);
    final radius = size.width / 2 - 5;
    const startAngle = -math.pi / 2;
    const totalAngle = 2 * math.pi;
    final sweepAngle = totalAngle * progress.clamp(0.0, 1.0);

    final trackPaint = Paint()
      ..color = trackColor
      ..style = PaintingStyle.stroke
      ..strokeWidth = 5
      ..strokeCap = StrokeCap.round;
    canvas.drawArc(
      Rect.fromCircle(center: center, radius: radius),
      startAngle,
      totalAngle,
      false,
      trackPaint,
    );

    if (sweepAngle > 0) {
      final glowPaint = Paint()
        ..color = glowColor.withValues(alpha: 0.25)
        ..style = PaintingStyle.stroke
        ..strokeWidth = 10
        ..strokeCap = StrokeCap.round
        ..maskFilter = const MaskFilter.blur(BlurStyle.normal, 6);
      canvas.drawArc(
        Rect.fromCircle(center: center, radius: radius),
        startAngle,
        sweepAngle,
        false,
        glowPaint,
      );

      final fillPaint = Paint()
        ..shader = SweepGradient(
          startAngle: startAngle,
          endAngle: startAngle + sweepAngle,
          colors: <Color>[fillColor, glowColor],
        ).createShader(Rect.fromCircle(center: center, radius: radius))
        ..style = PaintingStyle.stroke
        ..strokeWidth = 5
        ..strokeCap = StrokeCap.round;
      canvas.drawArc(
        Rect.fromCircle(center: center, radius: radius),
        startAngle,
        sweepAngle,
        false,
        fillPaint,
      );
    }
  }

  @override
  bool shouldRepaint(_RadialGaugePainter oldDelegate) =>
      progress != oldDelegate.progress ||
      trackColor != oldDelegate.trackColor ||
      fillColor != oldDelegate.fillColor;
}

class _MemoryRow extends StatelessWidget {
  const _MemoryRow({
    required this.memory,
    required this.isSelected,
    required this.onTap,
    required this.onCheck,
    this.onDelete,
  });

  final MemoryItem memory;
  final bool isSelected;
  final VoidCallback onTap;
  final ValueChanged<bool?> onCheck;
  final VoidCallback? onDelete;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      margin: const EdgeInsets.only(bottom: 8),
      decoration: BoxDecoration(
        color: isSelected ? _accentMuted : _bgSecondary,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: isSelected ? _accent : _border),
      ),
      child: Material(
        color: Colors.transparent,
        child: InkWell(
          borderRadius: BorderRadius.circular(12),
          // The checkbox is the single keyboard and screen-reader control.
          canRequestFocus: false,
          excludeFromSemantics: true,
          onTap: onTap,
          child: Padding(
            padding: const EdgeInsets.all(12),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Checkbox(
                  value: isSelected,
                  onChanged: onCheck,
                  semanticLabel: memory.content,
                ),
                const SizedBox(width: 6),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: <Widget>[
                          Expanded(
                            child: Wrap(
                              spacing: 8,
                              runSpacing: 8,
                              children: <Widget>[
                                _MetaPill(
                                  label: memory.category,
                                  icon: Icons.label_outline,
                                ),
                                _MetaPill(
                                  label: appStrings.impArg1(memory.importance),
                                  icon: Icons.priority_high_outlined,
                                ),
                                _MetaPill(
                                  label: '${memory.confidencePercent}%',
                                  icon: Icons.verified_outlined,
                                ),
                              ],
                            ),
                          ),
                          if (onDelete != null)
                            IconButton(
                              onPressed: onDelete,
                              tooltip: appStrings.delete,
                              icon: Icon(Icons.delete_outline, size: 18),
                            ),
                        ],
                      ),
                      const SizedBox(height: 8),
                      Text(memory.content),
                      if (memory.entities.isNotEmpty) ...<Widget>[
                        const SizedBox(height: 6),
                        Wrap(
                          spacing: 6,
                          runSpacing: 6,
                          children: memory.entities
                              .take(5)
                              .map(
                                (e) => _MetaPill(
                                  label: e.name,
                                  icon: Icons.hub_outlined,
                                ),
                              )
                              .toList(),
                        ),
                      ],
                      const SizedBox(height: 6),
                      Text(
                        memory.createdAtLabel,
                        style: TextStyle(fontSize: 11, color: _textMuted),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

String _manualRunButtonLabel(String label, int remainingSeconds) {
  if (remainingSeconds <= 0) {
    return label;
  }
  return appStrings.arg1Arg2S(label, remainingSeconds);
}

String _formatTaskDuration(int seconds) {
  if (seconds < 60) return appStrings.arg1Sec(seconds);
  final minutes = seconds ~/ 60;
  final remainder = seconds % 60;
  if (minutes < 60 && remainder != 0) {
    return appStrings.arg1MinArg2Sec(minutes, remainder);
  }
  if (minutes < 60) return appStrings.arg1Min(minutes);
  final hours = minutes ~/ 60;
  final leftoverMinutes = minutes % 60;
  return leftoverMinutes == 0
      ? '$hours h'
      : appStrings.arg1HArg2Min(hours, leftoverMinutes);
}

IconData _taskDeliveryPlatformIcon(String platform) {
  for (final descriptor in messagingPlatforms) {
    if (descriptor.id == platform) return descriptor.icon;
  }
  return Icons.forum_rounded;
}

Color _taskDeliveryPlatformColor(String platform) {
  for (final descriptor in messagingPlatforms) {
    if (descriptor.id == platform) return descriptor.accent;
  }
  return _accent;
}

String _taskDeliveryPlatformLabel(String platform) {
  for (final descriptor in messagingPlatforms) {
    if (descriptor.id == platform) return descriptor.label;
  }
  return platform.replaceAll('_', ' ').toUpperCase();
}

TaskDeliveryTarget? _taskDeliveryTargetFromTask(TaskItem? task) {
  final platform = task?.taskConfig['notifyPlatform']?.toString().trim() ?? '';
  final to = task?.taskConfig['notifyTo']?.toString().trim() ?? '';
  if (platform.isEmpty || to.isEmpty) return null;
  return TaskDeliveryTarget(
    platform: platform,
    platformLabel: _taskDeliveryPlatformLabel(platform),
    to: to,
    label: to,
    subtitle: appStrings.savedDeliveryDestination,
    source: 'manual',
    connected: true,
    supportsDelivery: true,
  );
}

// Same picker as the Settings routing cards; a saved override that is no
// longer available stays visible so the stored value is never hidden.
// 'default' means no override at all: the task follows the chat model
// configured in Settings.
List<_ModelPickerOption> _taskModelOverrideOptions({
  required String selectedModel,
  required List<ModelMeta> models,
}) {
  final availableModels = models.where((model) => model.available).toList();
  final options = <_ModelPickerOption>[
    _ModelPickerOption(
      value: 'default',
      label: appStrings.settingsTaskModelDefault,
      subtitle: appStrings.usesTheChatModelConfiguredIn,
      icon: Icons.tune_rounded,
    ),
    ..._modelPickerOptions(
      availableModels.isEmpty ? models : availableModels,
      allowAuto: true,
    ),
  ];
  if (selectedModel != 'default' &&
      !options.any((option) => option.value == selectedModel)) {
    final saved = _modelForValue(selectedModel, models);
    options.add(
      _ModelPickerOption(
        value: selectedModel,
        label: appStrings.arg1UnavailableSavedOverride(
          saved?.label ?? selectedModel,
        ),
        icon: Icons.history_rounded,
      ),
    );
  }
  return options;
}

Future<TaskDeliveryTarget?> _pickTaskDeliveryTarget(
  BuildContext context, {
  required NeoAgentController controller,
  required String? agentId,
  required TaskDeliveryTarget? selected,
}) {
  return showModalBottomSheet<TaskDeliveryTarget?>(
    context: context,
    isScrollControlled: true,
    backgroundColor: _bgCard,
    builder: (context) => _TaskDeliveryTargetPickerSheet(
      controller: controller,
      agentId: agentId,
      selected: selected,
    ),
  );
}

class _TaskDeliveryTargetPickerSheet extends StatefulWidget {
  const _TaskDeliveryTargetPickerSheet({
    required this.controller,
    required this.agentId,
    required this.selected,
  });

  final NeoAgentController controller;
  final String? agentId;
  final TaskDeliveryTarget? selected;

  @override
  State<_TaskDeliveryTargetPickerSheet> createState() =>
      _TaskDeliveryTargetPickerSheetState();
}

class _TaskDeliveryTargetPickerSheetState
    extends State<_TaskDeliveryTargetPickerSheet> {
  late final TextEditingController _queryController;
  late final TextEditingController _manualController;
  Timer? _debounce;
  Future<List<TaskDeliveryTarget>>? _targetsFuture;
  String? _platformFilter;
  String? _manualPlatform;

  @override
  void initState() {
    super.initState();
    _queryController = TextEditingController();
    _manualController = TextEditingController();
    _manualPlatform = widget.selected?.platform;
    _loadTargets();
    _dropSharedManualPlatform();
    // An admin can set one up, or this person link to one, while the app is open.
    unawaited(
      widget.controller.refreshSharedMessagingOptions().then((_) {
        if (!mounted) return;
        setState(_dropSharedManualPlatform);
      }),
    );
  }

  /// Platforms this agent reaches through a shared account, which only delivers
  /// to the person's own chat, so there is nothing to type a destination for.
  Set<String> get _sharedPlatforms {
    final agentId = widget.agentId ?? widget.controller._scopedAgentId;
    return <String>{
      for (final option in widget.controller.sharedMessagingOptions.values)
        if (option.linkedAgentId == agentId) option.platform,
    };
  }

  void _dropSharedManualPlatform() {
    if (_sharedPlatforms.contains(_manualPlatform)) _manualPlatform = null;
  }

  @override
  void dispose() {
    _debounce?.cancel();
    _queryController.dispose();
    _manualController.dispose();
    super.dispose();
  }

  void _loadTargets() {
    setState(() {
      _targetsFuture = widget.controller.fetchTaskDeliveryTargets(
        query: _queryController.text,
        platform: _platformFilter,
        agentId: widget.agentId,
      );
    });
  }

  void _scheduleSearch() {
    _debounce?.cancel();
    _debounce = Timer(const Duration(milliseconds: 220), _loadTargets);
  }

  List<String> _platformIds(List<TaskDeliveryTarget> targets) {
    final ids = <String>{
      if (widget.selected?.platform.isNotEmpty == true)
        widget.selected!.platform,
      ...targets.map((target) => target.platform),
      ...messagingPlatforms
          .where(
            (platform) =>
                platform.id == 'whatsapp' ||
                platform.id == 'discord' ||
                platform.id == 'telegram' ||
                platform.id == 'slack' ||
                platform.id == 'email',
          )
          .map((platform) => platform.id),
    }.toList();
    ids.sort(
      (left, right) => _taskDeliveryPlatformLabel(
        left,
      ).compareTo(_taskDeliveryPlatformLabel(right)),
    );
    return ids;
  }

  void _submitManual() {
    final to = _manualController.text.trim();
    final platform = _manualPlatform ?? '';
    if (to.isEmpty || platform.isEmpty) return;
    Navigator.of(context).pop(
      TaskDeliveryTarget(
        platform: platform,
        platformLabel: _taskDeliveryPlatformLabel(platform),
        to: to,
        label: to,
        subtitle: appStrings.manualDestination,
        source: 'manual',
        connected: true,
        supportsDelivery: true,
      ),
    );
  }

  Widget _buildTargetTile(TaskDeliveryTarget target) {
    final color = _taskDeliveryPlatformColor(target.platform);
    final selected = widget.selected?.id == target.id;
    return ListTile(
      contentPadding: const EdgeInsets.symmetric(horizontal: 2, vertical: 2),
      leading: Container(
        width: 42,
        height: 42,
        decoration: BoxDecoration(
          color: color.withValues(alpha: 0.12),
          borderRadius: BorderRadius.circular(12),
        ),
        child: Icon(_taskDeliveryPlatformIcon(target.platform), color: color),
      ),
      title: Text(
        target.label,
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
        style: const TextStyle(fontWeight: FontWeight.w700),
      ),
      subtitle: Text(
        appStrings.arg1Arg22(
          target.platformLabel,
          target.subtitle.ifEmpty(target.to),
        ),
        maxLines: 2,
        overflow: TextOverflow.ellipsis,
      ),
      trailing: Wrap(
        spacing: 8,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: <Widget>[
          _StatusPill(label: target.sourceLabel, color: color),
          Icon(
            selected ? Icons.check_circle_rounded : Icons.arrow_forward_rounded,
            color: selected ? color : _textSecondary,
          ),
        ],
      ),
      enabled: target.selectable,
      onTap: target.selectable ? () => Navigator.of(context).pop(target) : null,
    );
  }

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: EdgeInsets.only(
        left: 20,
        right: 20,
        top: 18,
        bottom: MediaQuery.of(context).viewInsets.bottom + 20,
      ),
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 760, maxHeight: 720),
        child: FutureBuilder<List<TaskDeliveryTarget>>(
          future: _targetsFuture,
          builder: (context, snapshot) {
            final targets = snapshot.data ?? const <TaskDeliveryTarget>[];
            final platformIds = _platformIds(targets);
            final shared = _sharedPlatforms;
            final manualPlatformIds = platformIds
                .where((platform) => !shared.contains(platform))
                .toList(growable: false);
            return SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Row(
                    children: <Widget>[
                      Expanded(
                        child: Text(
                          appStrings.resultDelivery,
                          style: TextStyle(
                            fontSize: 18,
                            fontWeight: FontWeight.w800,
                          ),
                        ),
                      ),
                      TextButton.icon(
                        onPressed: () => Navigator.of(context).pop(
                          const TaskDeliveryTarget(
                            platform: '',
                            platformLabel: '',
                            to: '',
                            label: '',
                            subtitle: '',
                            source: 'default',
                            connected: true,
                            supportsDelivery: true,
                          ),
                        ),
                        icon: Icon(Icons.auto_mode_rounded),
                        label: Text(appStrings.useDefault),
                      ),
                    ],
                  ),
                  const SizedBox(height: 6),
                  Text(
                    appStrings.searchDiscoveredMessagingChannelsContactsGroups,
                    style: TextStyle(color: _textSecondary),
                  ),
                  const SizedBox(height: 14),
                  TextField(
                    controller: _queryController,
                    onChanged: (_) => _scheduleSearch(),
                    decoration: InputDecoration(
                      prefixIcon: Icon(Icons.search_rounded),
                      labelText: appStrings.searchChannels,
                    ),
                  ),
                  const SizedBox(height: 12),
                  SingleChildScrollView(
                    scrollDirection: Axis.horizontal,
                    child: Row(
                      children: <Widget>[
                        Padding(
                          padding: const EdgeInsets.only(right: 8),
                          child: ChoiceChip(
                            label: Text(appStrings.all),
                            selected: _platformFilter == null,
                            onSelected: (_) {
                              _platformFilter = null;
                              _loadTargets();
                            },
                          ),
                        ),
                        ...platformIds.map((platform) {
                          return Padding(
                            padding: const EdgeInsets.only(right: 8),
                            child: ChoiceChip(
                              avatar: Icon(
                                _taskDeliveryPlatformIcon(platform),
                                size: 16,
                              ),
                              label: Text(_taskDeliveryPlatformLabel(platform)),
                              selected: _platformFilter == platform,
                              onSelected: (_) {
                                _platformFilter = platform;
                                _loadTargets();
                              },
                            ),
                          );
                        }),
                      ],
                    ),
                  ),
                  const SizedBox(height: 16),
                  if (snapshot.connectionState == ConnectionState.waiting)
                    const Center(
                      child: Padding(
                        padding: EdgeInsets.all(24),
                        child: CircularProgressIndicator(),
                      ),
                    )
                  else if (snapshot.hasError)
                    _TaskDeliveryNotice(
                      icon: Icons.warning_amber_rounded,
                      title: appStrings.discoveryFailed,
                      detail: _formatCaughtError(snapshot.error!),
                    )
                  else if (targets.isEmpty)
                    _TaskDeliveryNotice(
                      icon: Icons.search_off_rounded,
                      title: appStrings.noChannelsFound,
                      detail: appStrings.tryAnotherSearchConnectAMessaging,
                    )
                  else
                    ...targets.take(40).map(_buildTargetTile),
                  const Divider(height: 28),
                  if (shared.isNotEmpty) ...<Widget>[
                    _TaskDeliveryNotice(
                      icon: Icons.dns_outlined,
                      title: appStrings.taskDeliverySharedTitle,
                      detail: appStrings.taskDeliverySharedDetail(
                        shared.map(_taskDeliveryPlatformLabel).join(', '),
                      ),
                    ),
                    const SizedBox(height: 14),
                  ],
                  Text(
                    appStrings.manualDestination,
                    style: TextStyle(fontWeight: FontWeight.w700),
                  ),
                  const SizedBox(height: 8),
                  Row(
                    children: <Widget>[
                      Expanded(
                        flex: 2,
                        child: DropdownButtonFormField<String>(
                          // Its value must stay in the list as that changes.
                          key: ValueKey<String>(shared.join(',')),
                          initialValue: _manualPlatform,
                          decoration: InputDecoration(
                            labelText: appStrings.platform,
                          ),
                          items: manualPlatformIds
                              .map(
                                (platform) => DropdownMenuItem<String>(
                                  value: platform,
                                  child: Text(
                                    _taskDeliveryPlatformLabel(platform),
                                  ),
                                ),
                              )
                              .toList(growable: false),
                          onChanged: (value) =>
                              setState(() => _manualPlatform = value),
                        ),
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        flex: 3,
                        child: TextField(
                          controller: _manualController,
                          decoration: InputDecoration(
                            labelText: appStrings.destinationId,
                          ),
                          onSubmitted: (_) => _submitManual(),
                        ),
                      ),
                      const SizedBox(width: 8),
                      IconButton(
                        tooltip: appStrings.useManualDestination,
                        onPressed: _submitManual,
                        icon: Icon(Icons.check_rounded),
                      ),
                    ],
                  ),
                ],
              ),
            );
          },
        ),
      ),
    );
  }
}

class _TaskDeliveryNotice extends StatelessWidget {
  const _TaskDeliveryNotice({
    required this.icon,
    required this.title,
    required this.detail,
  });

  final IconData icon;
  final String title;
  final String detail;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        border: Border.all(color: _border),
        borderRadius: BorderRadius.circular(12),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Icon(icon, color: _textSecondary),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text(
                  title,
                  style: const TextStyle(fontWeight: FontWeight.w700),
                ),
                const SizedBox(height: 4),
                Text(detail, style: TextStyle(color: _textSecondary)),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _TaskRecommendationsGallery extends StatelessWidget {
  const _TaskRecommendationsGallery({
    required this.controller,
    required this.onCreateCustom,
  });

  final NeoAgentController controller;
  final VoidCallback onCreateCustom;

  Future<void> _add(
    BuildContext context,
    TaskRecommendation recommendation,
  ) async {
    final messenger = ScaffoldMessenger.of(context);
    try {
      await controller.addRecommendedTask(recommendation);
      messenger.showSnackBar(
        SnackBar(
          content: Text(
            appStrings.arg1AddedEditItAnyTime(recommendation.title) +
                appStrings.promptOrSchedule,
          ),
        ),
      );
    } catch (error) {
      messenger.showSnackBar(
        SnackBar(content: Text(controller.friendlyErrorMessage(error))),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    return _EntranceMotion(
      child: Card(
        child: Padding(
          padding: const EdgeInsets.all(22),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Row(
                children: <Widget>[
                  Container(
                    width: 44,
                    height: 44,
                    decoration: BoxDecoration(
                      color: _accent.withValues(alpha: 0.14),
                      borderRadius: BorderRadius.circular(14),
                    ),
                    child: Icon(Icons.auto_awesome_rounded, color: _accent),
                  ),
                  const SizedBox(width: 14),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: <Widget>[
                        Text(
                          appStrings.startWithARecommendedTask,
                          style: TextStyle(
                            fontSize: 17,
                            fontWeight: FontWeight.w700,
                          ),
                        ),
                        const SizedBox(height: 3),
                        Text(
                          appStrings.tasksRunOnTheirOwnAnd +
                              appStrings.resultOneClickAddsOneYou,
                          style: TextStyle(color: _textSecondary, height: 1.4),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 20),
              LayoutBuilder(
                builder: (context, constraints) {
                  const spacing = 12.0;
                  final columns = (constraints.maxWidth / 300).floor().clamp(
                    1,
                    3,
                  );
                  final cardWidth =
                      (constraints.maxWidth - spacing * (columns - 1)) /
                      columns;
                  return Wrap(
                    spacing: spacing,
                    runSpacing: spacing,
                    children: taskRecommendations
                        .where((recommendation) => recommendation.oneClick)
                        .map((recommendation) {
                      return SizedBox(
                        width: cardWidth,
                        child: TaskRecommendationCard(
                          recommendation: recommendation,
                          status: controller.taskRecommendationStatus(
                            recommendation,
                          ),
                          onAdd: () => _add(context, recommendation),
                        ),
                      );
                    }).toList(),
                  );
                },
              ),
              const SizedBox(height: 16),
              Align(
                alignment: Alignment.centerLeft,
                child: TextButton.icon(
                  onPressed: onCreateCustom,
                  icon: Icon(Icons.edit_note_rounded, size: 18),
                  label: Text(appStrings.orBuildYourOwnTask),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class TasksPanel extends StatefulWidget {
  const TasksPanel({super.key, required this.controller});

  final NeoAgentController controller;

  @override
  State<TasksPanel> createState() => _TasksPanelState();
}

class _TasksPanelState extends State<TasksPanel> {
  NeoAgentController get controller => widget.controller;

  Color _taskRunStatusColor(String status) {
    switch (status) {
      case 'completed':
        return _success;
      case 'failed':
      case 'error':
        return _danger;
      case 'running':
      case 'retrying':
        return _warning;
      default:
        return _textSecondary;
    }
  }

  Future<void> _showLastRun(TaskItem task) async {
    final runId = task.lastRunId.trim();
    if (runId.isEmpty) return;

    try {
      final detail = await controller.fetchRunDetail(runId, force: true);
      if (!mounted) return;
      await showDialog<void>(
        context: context,
        builder: (dialogContext) => AlertDialog(
          title: Text(detail.run.title),
          content: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 620),
            child: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Wrap(
                    spacing: 8,
                    runSpacing: 8,
                    children: <Widget>[
                      _StatusPill(
                        label: detail.run.statusLabel,
                        color: detail.run.statusColor,
                      ),
                      _StatusPill(
                        label: appStrings.arg1Steps(detail.steps.length),
                        color: _textSecondary,
                      ),
                    ],
                  ),
                  if (detail.run.error.trim().isNotEmpty) ...<Widget>[
                    const SizedBox(height: 16),
                    Text(detail.run.error, style: TextStyle(color: _danger)),
                  ],
                  if (detail.response.trim().isNotEmpty) ...<Widget>[
                    const SizedBox(height: 16),
                    SelectableText(detail.response),
                  ],
                  if (detail.response.trim().isEmpty &&
                      detail.run.error.trim().isEmpty) ...<Widget>[
                    const SizedBox(height: 16),
                    Text(
                      appStrings.thisRunDidNotProduceA,
                      style: TextStyle(color: _textSecondary),
                    ),
                  ],
                ],
              ),
            ),
          ),
          actions: <Widget>[
            TextButton(
              onPressed: () => Navigator.of(dialogContext).pop(),
              child: Text(appStrings.close),
            ),
          ],
        ),
      );
    } catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(controller.friendlyErrorMessage(error))),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    controller.ensureTaskBlocks();
    return ListView(
      padding: _pagePadding(context),
      children: <Widget>[
        _PageTitle(
          title: appStrings.tasks,
          subtitle: appStrings.premiumAutomationWithScheduleAndIntegration,
          trailing: FilledButton.icon(
            onPressed: () => _openTaskEditor(
              context,
              defaultAgentId: controller.selectedAgentId,
            ),
            icon: Icon(Icons.add),
            label: Text(appStrings.addTask),
          ),
        ),
        if (controller.taskItems.isEmpty)
          _TaskRecommendationsGallery(
            controller: controller,
            onCreateCustom: () => _openTaskEditor(
              context,
              defaultAgentId: controller.selectedAgentId,
            ),
          )
        else
          ...controller.taskItems.map(_buildTaskCard),
      ],
    );
  }

  Future<void> _openTaskEditor(
    BuildContext context, {
    TaskItem? task,
    String? defaultAgentId,
  }) => showDialog<void>(
    context: context,
    builder: (context) => _TaskEditor(
      controller: controller,
      task: task,
      agentId: task?.agentId ?? defaultAgentId,
    ),
  );

  Widget _buildTaskCard(TaskItem task) => _TaskCard(
    key: ValueKey<int>(task.id),
    task: task,
    controller: controller,
    statusColor: _taskRunStatusColor(task.lastRunStatus),
    onEdit: () => _openTaskEditor(context, task: task),
    onShowLastRun: () => _showLastRun(task),
  );
}
