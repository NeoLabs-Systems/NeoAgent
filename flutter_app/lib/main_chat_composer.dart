part of 'main.dart';

/// A slash command as the server lists it (GET /api/commands).
class _ChatCommand {
  const _ChatCommand({
    required this.name,
    required this.aliases,
    required this.description,
  });

  factory _ChatCommand.fromJson(Map<dynamic, dynamic> json) => _ChatCommand(
    name: json['name']?.toString() ?? '',
    aliases: (json['aliases'] is List)
        ? (json['aliases'] as List).map((a) => a.toString()).toList()
        : const <String>[],
    description: json['description']?.toString() ?? '',
  );

  final String name;
  final List<String> aliases;
  final String description;

  bool startsWith(String query) =>
      name.startsWith(query) || aliases.any((a) => a.startsWith(query));
}

Future<List<_ChatCommand>> _fetchChatCommands(
  NeoAgentController controller,
) async {
  final result = await controller.backendClient.getMap(
    controller.backendUrl,
    '/api/commands',
  );
  final raw = result['commands'];
  return raw is List
      ? raw.whereType<Map>().map(_ChatCommand.fromJson).toList()
      : const <_ChatCommand>[];
}

/// One suggestion above the composer.
class _ComposerSuggestion {
  const _ComposerSuggestion({
    required this.leading,
    required this.title,
    required this.subtitle,
    required this.insert,
  });

  final Widget leading;
  final String title;
  final String subtitle;

  /// What replaces the word being typed.
  final String insert;
}

/// Suggests while the composer's current word is a trigger: `/` commands at
/// the start of a chat message, `@` members in a room. Picking one completes
/// the word.
class _ComposerSuggestions extends StatelessWidget {
  const _ComposerSuggestions({
    required this.composer,
    required this.commands,
    this.room,
  });

  final TextEditingController composer;

  /// The command list; a room takes no commands.
  final Future<List<_ChatCommand>> commands;
  final RoomItem? room;

  static final RegExp _command = RegExp(r'^/([\w-]*)$');
  static final RegExp _mention = RegExp(r'(?:^|\s)@([\w-]*)$');

  /// The trigger word before the cursor: its start, the trigger and the
  /// lowercased text typed after it.
  ({int start, String trigger, String query})? _typing(TextEditingValue value) {
    final cursor = value.selection.baseOffset;
    if (cursor < 0 || cursor > value.text.length) return null;
    final before = value.text.substring(0, cursor);
    if (room == null) {
      final match = _command.firstMatch(before);
      if (match == null) return null;
      return (start: 0, trigger: '/', query: match.group(1)!.toLowerCase());
    }
    final match = _mention.firstMatch(before);
    if (match == null) return null;
    final query = match.group(1)!;
    return (
      start: cursor - query.length - 1,
      trigger: '@',
      query: query.toLowerCase(),
    );
  }

  List<_ComposerSuggestion> _suggestions(
    String trigger,
    String query,
    List<_ChatCommand> commands,
  ) {
    if (trigger == '/') {
      return <_ComposerSuggestion>[
        for (final command in commands.where((c) => c.startsWith(query)))
          _ComposerSuggestion(
            leading: Icon(Icons.terminal_rounded, size: 16, color: _accent),
            title: '/${command.name}',
            subtitle: command.description,
            insert: '/${command.name} ',
          ),
      ];
    }
    return <_ComposerSuggestion>[
      for (final member in room!.members.where(
        (m) =>
            m.handle.toLowerCase().startsWith(query) ||
            m.name.toLowerCase().startsWith(query),
      ))
        _ComposerSuggestion(
          leading: _ToolLetterBadge(name: member.name, size: 22),
          title: member.name,
          subtitle: '@${member.handle}',
          insert: '@${member.handle} ',
        ),
    ];
  }

  void _complete(_ComposerSuggestion suggestion, int start) {
    final value = composer.value;
    final end = value.selection.baseOffset;
    composer.value = TextEditingValue(
      text: value.text.replaceRange(start, end, suggestion.insert),
      selection: TextSelection.collapsed(
        offset: start + suggestion.insert.length,
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<List<_ChatCommand>>(
      future: commands,
      builder: (context, snapshot) => ValueListenableBuilder<TextEditingValue>(
        valueListenable: composer,
        builder: (context, value, _) {
          final typing = _typing(value);
          final suggestions = typing == null
              ? const <_ComposerSuggestion>[]
              : _suggestions(
                  typing.trigger,
                  typing.query,
                  snapshot.data ?? const <_ChatCommand>[],
                );
          return AnimatedSize(
            duration: const Duration(milliseconds: 160),
            curve: Curves.easeOutCubic,
            alignment: Alignment.bottomCenter,
            child: suggestions.isEmpty
                ? const SizedBox(width: double.infinity)
                : Container(
                    width: double.infinity,
                    margin: const EdgeInsets.only(bottom: 8),
                    constraints: const BoxConstraints(maxHeight: 232),
                    decoration: BoxDecoration(
                      color: _bgCard,
                      borderRadius: BorderRadius.circular(16),
                      border: Border.all(color: _borderLight),
                    ),
                    child: ListView(
                      shrinkWrap: true,
                      padding: const EdgeInsets.symmetric(vertical: 6),
                      children: <Widget>[
                        for (final suggestion in suggestions)
                          InkWell(
                            onTap: () => _complete(suggestion, typing!.start),
                            child: Padding(
                              padding: const EdgeInsets.symmetric(
                                horizontal: 14,
                                vertical: 8,
                              ),
                              child: Row(
                                children: <Widget>[
                                  suggestion.leading,
                                  const SizedBox(width: 12),
                                  Text(
                                    suggestion.title,
                                    style: GoogleFonts.geistMono(
                                      fontSize: 13,
                                      fontWeight: FontWeight.w600,
                                      color: _textPrimary,
                                    ),
                                  ),
                                  const SizedBox(width: 12),
                                  Expanded(
                                    child: Text(
                                      suggestion.subtitle,
                                      maxLines: 1,
                                      overflow: TextOverflow.ellipsis,
                                      style: TextStyle(
                                        fontSize: 12.5,
                                        color: _textMuted,
                                      ),
                                    ),
                                  ),
                                ],
                              ),
                            ),
                          ),
                      ],
                    ),
                  ),
          );
        },
      ),
    );
  }
}

/// How hard the agent thinks before answering: the agent setting
/// `reasoning_effort`. Models that do not reason ignore it.
class _ReasoningEffortChip extends StatelessWidget {
  const _ReasoningEffortChip({required this.controller});

  final NeoAgentController controller;

  static String _label(String effort) => switch (effort) {
    'medium' => appStrings.effortMedium,
    'high' => appStrings.effortHigh,
    _ => appStrings.effortLow,
  };

  @override
  Widget build(BuildContext context) {
    final current =
        controller.settings['reasoning_effort']?.toString() ?? 'low';
    final enabled = !controller.hasLiveRun;
    return PopupMenuButton<String>(
      enabled: enabled,
      tooltip: appStrings.reasoningEffort,
      initialValue: current,
      onSelected: (effort) => controller.saveSettingsPayload(<String, dynamic>{
        'reasoning_effort': effort,
      }),
      itemBuilder: (context) => <PopupMenuEntry<String>>[
        for (final effort in const <String>['low', 'medium', 'high'])
          PopupMenuItem<String>(value: effort, child: Text(_label(effort))),
      ],
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 4),
        decoration: BoxDecoration(
          color: _bgCard,
          borderRadius: BorderRadius.circular(8),
          border: Border.all(color: _border),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: <Widget>[
            Icon(
              Icons.psychology_outlined,
              size: 13,
              color: enabled ? _textSecondary : _textMuted,
            ),
            const SizedBox(width: 5),
            Text(
              _label(current),
              style: GoogleFonts.geistMono(
                fontSize: 11.5,
                color: enabled ? _textSecondary : _textMuted,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// Under the message field: what the agent does, and the model it uses.
class _ComposerFooter extends StatelessWidget {
  const _ComposerFooter({required this.controller, required this.onPickModel});

  final NeoAgentController controller;
  final VoidCallback onPickModel;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (context, constraints) {
      final room = controller.activeRoom;
      // Speed and shortcut only where they fit beside the model and the
      // effort; the chat can be much narrower than the window.
      final roomy = constraints.maxWidth >= 720;
      final hint = roomy ? _composerSendHint(controller.composerSendKey) : null;
      final narrow = constraints.maxWidth < 480;
      final background =
          room == null && controller.backgroundTasks.isNotEmpty;
      final status = !background || (controller.hasLiveRun && !narrow);
      return Row(
        children: <Widget>[
          Expanded(
            child: Row(
              children: <Widget>[
                if (background)
                  Flexible(
                    child: _BackgroundTasksButton(
                      controller: controller,
                      compact: narrow,
                    ),
                  ),
                if (background && status) const SizedBox(width: 10),
                if (status) ...<Widget>[
                  Container(
                    width: 6,
                    height: 6,
                    decoration: BoxDecoration(
                      shape: BoxShape.circle,
                      color: controller.isAgentWorking ? _success : _textMuted,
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
              ],
            ),
          ),
          if (controller.chatGeneration case final stats?
              when room == null && roomy) ...<Widget>[
            const SizedBox(width: 12),
            Tooltip(
              message: appStrings.chatGenerationStatsTooltip,
              child: Text(
                '${appStrings.chatTokensPerSecondArg1(stats.tokensPerSecondText)} · ${appStrings.chatCacheHitArg1(stats.cacheHitPercentText)}',
                style: GoogleFonts.geistMono(fontSize: 12, color: _textMuted),
              ),
            ),
          ],
          if (hint != null) ...<Widget>[
            const SizedBox(width: 12),
            Text(
              hint,
              style: GoogleFonts.geistMono(fontSize: 12, color: _textMuted),
            ),
          ],
          if (room == null) ...<Widget>[
            const SizedBox(width: 12),
            GestureDetector(
              onTap: controller.hasLiveRun ? null : onPickModel,
              child: Container(
                padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 4),
                constraints: BoxConstraints(
                  maxWidth: math.min(200, constraints.maxWidth * 0.42),
                ),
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
      );
    },
  );
}
