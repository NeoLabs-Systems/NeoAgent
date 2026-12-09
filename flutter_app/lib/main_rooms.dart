part of 'main.dart';

// ─── Group rooms ───────────────────────────────────────────────────────────
//
// A room is a chat with several of your agents. It opens in the normal chat:
// the controller swaps the room in, and these are the few pieces a room adds
// (who is in it, @mentions, making and changing one).

/// An agent in a room; mentions use its handle.
class RoomMember {
  const RoomMember({
    required this.agentId,
    required this.handle,
    required this.name,
  });

  factory RoomMember.fromJson(Map<dynamic, dynamic> json) => RoomMember(
    agentId: json['agentId']?.toString() ?? '',
    handle: json['handle']?.toString() ?? '',
    name: json['name']?.toString() ?? '',
  );

  final String agentId;
  final String handle;
  final String name;
}

class RoomItem {
  const RoomItem({
    required this.id,
    required this.title,
    required this.members,
  });

  factory RoomItem.fromJson(Map<dynamic, dynamic> json) => RoomItem(
    id: json['id']?.toString() ?? '',
    title: json['title']?.toString() ?? '',
    members: <RoomMember>[
      for (final member in (json['members'] as List? ?? const <dynamic>[]))
        if (member is Map) RoomMember.fromJson(member),
    ],
  );

  final String id;
  final String title;
  final List<RoomMember> members;

  RoomMember? member(String agentId) =>
      members.where((member) => member.agentId == agentId).firstOrNull;
}

/// The members' letter badges, overlapping.
class _RoomBadges extends StatelessWidget {
  const _RoomBadges({required this.members, this.size = 26});

  final List<RoomMember> members;
  final double size;

  @override
  Widget build(BuildContext context) {
    final shown = members.take(3).toList();
    final step = size * 0.62;
    return SizedBox(
      width: size + step * (shown.length - 1).clamp(0, 2),
      height: size,
      child: Stack(
        children: <Widget>[
          for (final (index, member) in shown.indexed)
            Positioned(
              left: step * index,
              child: DecoratedBox(
                decoration: BoxDecoration(
                  borderRadius: BorderRadius.circular(size * 0.32),
                  border: Border.all(color: _bgCard, width: 1.5),
                ),
                child: _ToolLetterBadge(name: member.name, size: size),
              ),
            ),
        ],
      ),
    );
  }
}

/// The rooms part of the agent switcher's menu.
class _RoomMenuSection extends StatelessWidget {
  const _RoomMenuSection({
    required this.controller,
    required this.onOpen,
    required this.onNew,
  });

  final NeoAgentController controller;
  final ValueChanged<String> onOpen;
  final VoidCallback onNew;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: <Widget>[
        Padding(
          padding: const EdgeInsets.fromLTRB(10, 12, 6, 4),
          child: Row(
            children: <Widget>[
              Expanded(
                child: Text(
                  appStrings.rooms,
                  style: TextStyle(
                    color: _textMuted,
                    fontSize: 11.5,
                    fontWeight: FontWeight.w700,
                    letterSpacing: 0.4,
                  ),
                ),
              ),
              if (controller.agentProfiles.length >= 2)
                TextButton.icon(
                  style: TextButton.styleFrom(
                    visualDensity: VisualDensity.compact,
                  ),
                  onPressed: onNew,
                  icon: const Icon(Icons.add_rounded, size: 16),
                  label: Text(appStrings.newRoom),
                ),
            ],
          ),
        ),
        if (controller.rooms.isEmpty)
          Padding(
            padding: const EdgeInsets.fromLTRB(10, 2, 10, 8),
            child: Text(
              controller.agentProfiles.length >= 2
                  ? appStrings.roomsEmpty
                  : appStrings.roomsNeedTwoAgents,
              style: TextStyle(
                color: _textSecondary,
                fontSize: 12.5,
                height: 1.4,
              ),
            ),
          ),
        for (final room in controller.rooms)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 3),
            child: _RoomMenuItem(
              room: room,
              selected: room.id == controller.activeRoomId,
              onTap: () => onOpen(room.id),
            ),
          ),
      ],
    );
  }
}

class _RoomMenuItem extends StatelessWidget {
  const _RoomMenuItem({
    required this.room,
    required this.selected,
    required this.onTap,
  });

  final RoomItem room;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Material(
      color: selected ? _accent.withValues(alpha: 0.10) : Colors.transparent,
      borderRadius: BorderRadius.circular(14),
      child: InkWell(
        borderRadius: BorderRadius.circular(14),
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 9),
          child: Row(
            children: <Widget>[
              _RoomBadges(members: room.members),
              const SizedBox(width: 10),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Text(
                      room.title,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: const TextStyle(
                        fontSize: 13,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                    Text(
                      room.members.map((member) => member.name).join(', '),
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(color: _textSecondary, fontSize: 11.5),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// Makes a room, or changes [room]; returns the saved room.
Future<RoomItem?> _openRoomEditor(
  BuildContext context,
  NeoAgentController controller, {
  RoomItem? room,
}) {
  return showDialog<RoomItem>(
    context: context,
    builder: (_) => _RoomEditorDialog(controller: controller, room: room),
  );
}

class _RoomEditorDialog extends StatefulWidget {
  const _RoomEditorDialog({required this.controller, this.room});

  final NeoAgentController controller;
  final RoomItem? room;

  @override
  State<_RoomEditorDialog> createState() => _RoomEditorDialogState();
}

class _RoomEditorDialogState extends State<_RoomEditorDialog> {
  late final TextEditingController _title = TextEditingController(
    text: widget.room?.title ?? '',
  );
  late final List<String> _agentIds = <String>[
    for (final member in widget.room?.members ?? const <RoomMember>[])
      member.agentId,
  ];
  bool _saving = false;
  String _error = '';

  @override
  void dispose() {
    _title.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    setState(() {
      _saving = true;
      _error = '';
    });
    try {
      final room = await widget.controller.saveRoom(
        id: widget.room?.id,
        title: _title.text.trim(),
        agentIds: _agentIds,
      );
      if (mounted) Navigator.of(context).pop(room);
    } catch (error) {
      if (mounted) {
        setState(() => _error = widget.controller.friendlyErrorMessage(error));
      }
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  Future<void> _delete() async {
    final room = widget.room!;
    final confirmed = await _confirmIntegrationAction(
      context,
      title: appStrings.deleteRoomTitle(room.title),
      body: appStrings.deleteRoomBody,
      confirmLabel: appStrings.delete,
    );
    if (!confirmed || !mounted) return;
    final navigator = Navigator.of(context);
    setState(() => _saving = true);
    try {
      await widget.controller.deleteRoom(room.id);
      navigator.pop();
    } catch (error) {
      if (mounted) {
        setState(() {
          _error = widget.controller.friendlyErrorMessage(error);
          _saving = false;
        });
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final editing = widget.room != null;
    return _IntegrationDialog(
      width: 520,
      title: editing ? appStrings.editRoom : appStrings.newRoom,
      subtitle: appStrings.roomEditorSubtitle,
      badge: _ToolIconTile(
        color: _accentAlt,
        child: Icon(Icons.forum_rounded, size: 22, color: _accentAlt),
      ),
      error: _error,
      onClose: _saving ? null : () => Navigator.of(context).pop(),
      leading: editing
          ? TextButton(
              style: TextButton.styleFrom(foregroundColor: _danger),
              onPressed: _saving ? null : _delete,
              child: Text(appStrings.delete),
            )
          : null,
      actions: <Widget>[
        FilledButton(
          onPressed: _saving || _agentIds.length < 2 ? null : _save,
          child: _IntegrationBusyLabel(
            busy: _saving,
            label: editing ? appStrings.save : appStrings.createRoom,
          ),
        ),
      ],
      body: <Widget>[
        TextField(
          controller: _title,
          enabled: !_saving,
          decoration: InputDecoration(
            labelText: appStrings.roomName,
            hintText: appStrings.roomNameHint,
          ),
        ),
        const SizedBox(height: 18),
        Text(
          appStrings.roomAgents,
          style: TextStyle(
            color: _textSecondary,
            fontSize: 12.5,
            fontWeight: FontWeight.w700,
          ),
        ),
        const SizedBox(height: 8),
        Wrap(
          spacing: 8,
          runSpacing: 8,
          children: <Widget>[
            for (final agent in widget.controller.agentProfiles)
              FilterChip(
                avatar: _ToolLetterBadge(name: agent.displayName, size: 22),
                label: Text(agent.displayName),
                selected: _agentIds.contains(agent.id),
                onSelected: _saving
                    ? null
                    : (selected) => setState(() {
                        if (selected) {
                          _agentIds.add(agent.id);
                        } else {
                          _agentIds.remove(agent.id);
                        }
                      }),
              ),
          ],
        ),
      ],
    );
  }
}

/// The open room's name and members, with Stop while one is replying, in
/// place of the agent and model in the chat's top bar.
class _RoomTopBarDetails extends StatelessWidget {
  const _RoomTopBarDetails({required this.controller, required this.room});

  final NeoAgentController controller;
  final RoomItem room;

  @override
  Widget build(BuildContext context) {
    return Row(
      children: <Widget>[
        _RoomBadges(members: room.members, size: 22),
        const SizedBox(width: 10),
        Expanded(
          child: Text(
            room.title,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: GoogleFonts.geist(
              fontSize: 13,
              fontWeight: FontWeight.w600,
              color: _textSecondary,
            ),
          ),
        ),
        if (controller.roomSpeakerId.isNotEmpty)
          TextButton.icon(
            onPressed: () => unawaited(controller.stopRoom()),
            icon: const Icon(Icons.stop_circle_outlined, size: 18),
            label: Text(appStrings.stop),
          ),
        IconButton(
          tooltip: appStrings.editRoom,
          iconSize: 18,
          onPressed: () => _openRoomEditor(context, controller, room: room),
          icon: const Icon(Icons.tune_rounded),
        ),
      ],
    );
  }
}

/// Suggests the room's members while an @mention is typed, and completes
/// the one picked.
class _RoomMentionBar extends StatelessWidget {
  const _RoomMentionBar({required this.room, required this.composer});

  final RoomItem room;
  final TextEditingController composer;

  static final RegExp _typing = RegExp(r'(?:^|\s)@([\w-]*)$');

  /// The @word being typed before the cursor, if any.
  static ({int start, String query})? _mention(TextEditingValue value) {
    final cursor = value.selection.baseOffset;
    if (cursor < 0 || cursor > value.text.length) return null;
    final match = _typing.firstMatch(value.text.substring(0, cursor));
    if (match == null) return null;
    final query = match.group(1)!;
    return (start: cursor - query.length - 1, query: query.toLowerCase());
  }

  void _complete(RoomMember member, int start) {
    final value = composer.value;
    final end = value.selection.baseOffset;
    final inserted = '@${member.handle} ';
    composer.value = TextEditingValue(
      text: value.text.replaceRange(start, end, inserted),
      selection: TextSelection.collapsed(offset: start + inserted.length),
    );
  }

  @override
  Widget build(BuildContext context) {
    return ValueListenableBuilder<TextEditingValue>(
      valueListenable: composer,
      builder: (context, value, _) {
        final mention = _mention(value);
        final matches = mention == null
            ? const <RoomMember>[]
            : room.members
                  .where(
                    (member) =>
                        member.handle.toLowerCase().startsWith(mention.query) ||
                        member.name.toLowerCase().startsWith(mention.query),
                  )
                  .toList();
        return AnimatedSize(
          duration: const Duration(milliseconds: 160),
          curve: Curves.easeOutCubic,
          alignment: Alignment.bottomCenter,
          child: matches.isEmpty
              ? const SizedBox(width: double.infinity)
              : Padding(
                  padding: const EdgeInsets.only(bottom: 8),
                  child: SingleChildScrollView(
                    scrollDirection: Axis.horizontal,
                    child: Row(
                      children: <Widget>[
                        for (final member in matches)
                          Padding(
                            padding: const EdgeInsets.only(right: 6),
                            child: ActionChip(
                              avatar: _ToolLetterBadge(
                                name: member.name,
                                size: 22,
                              ),
                              label: Text('${member.name}  @${member.handle}'),
                              onPressed: () =>
                                  _complete(member, mention!.start),
                            ),
                          ),
                      ],
                    ),
                  ),
                ),
        );
      },
    );
  }
}

/// A room member's name over its message, in its badge colour.
class _RoomSpeakerName extends StatelessWidget {
  const _RoomSpeakerName(this.name);

  final String name;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 6),
      child: Text(
        name,
        style: TextStyle(
          color: _toolAccentFor(name),
          fontSize: 12.5,
          fontWeight: FontWeight.w800,
        ),
      ),
    );
  }
}
