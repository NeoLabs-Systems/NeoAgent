part of 'main.dart';

// ─── The list of chats ─────────────────────────────────────────────────────
//
// It sits over the menu in the sidebar, and in a drawer where there is none.
// Rooms are in it, too: for the user a room is a chat with several agents. The
// agent's chats on messengers are folded away at its end.

/// An entry of the list: a chat or a room.
sealed class _ChatListEntry {
  const _ChatListEntry(this.updatedAt);
  final DateTime updatedAt;
}

class _ChatEntryOf extends _ChatListEntry {
  _ChatEntryOf(this.chat) : super(chat.updatedAt);
  final ChatSummary chat;
}

class _RoomEntryOf extends _ChatListEntry {
  _RoomEntryOf(this.room) : super(room.updatedAt);
  final RoomItem room;
}

class _ChatListView extends StatelessWidget {
  const _ChatListView({
    required this.controller,
    this.touch = false,
    this.onOpened,
  });

  final NeoAgentController controller;

  /// Rows tall enough for a finger, with their menus always shown.
  final bool touch;

  /// Called as soon as the user picked something.
  final VoidCallback? onOpened;

  void _open(Future<void> Function() open) {
    onOpened?.call();
    unawaited(open());
  }

  Future<void> _newRoom(BuildContext context) async {
    final room = await _openRoomEditor(context, controller);
    if (room == null) return;
    onOpened?.call();
    await controller.openRoom(room.id);
  }

  @override
  Widget build(BuildContext context) {
    final agentId = controller.selectedAgentId ?? '';
    final waiting = controller.chatsWaitingElsewhere;
    bool listed(ChatSummary chat) =>
        !waiting.any((other) => other.id == chat.id);
    final messengers = controller.chats
        .onMessengers(agentId)
        .where(listed)
        .toList();
    final entries = <_ChatListEntry>[
      for (final chat in controller.chats.of(agentId))
        if (listed(chat)) _ChatEntryOf(chat),
      for (final room in controller.rooms) _RoomEntryOf(room),
    ]..sort((a, b) => b.updatedAt.compareTo(a.updatedAt));
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        _ChatRow(
          label: appStrings.newChat,
          leading: Icon(
            Icons.add_comment_outlined,
            size: 18,
            color: controller.chatOnScreen && controller.openChat.isNew
                ? _accent
                : _textMuted,
          ),
          active: controller.chatOnScreen && controller.openChat.isNew,
          touch: touch,
          onTap: () => _open(controller.openNewChat),
        ),
        if (waiting.isNotEmpty) ...<Widget>[
          _ChatListHeading(appStrings.chatsWaitingForYou),
          for (final chat in waiting)
            _chatRow(chat, title: controller.chatTitleWithAgent(chat)),
        ],
        _ChatListHeading(
          appStrings.chats,
          action: controller.agentProfiles.length < 2
              ? null
              : IconButton(
                  tooltip: appStrings.newRoom,
                  iconSize: 17,
                  visualDensity: touch
                      ? VisualDensity.standard
                      : VisualDensity.compact,
                  color: _textMuted,
                  onPressed: () => _newRoom(context),
                  icon: const Icon(Icons.group_add_outlined),
                ),
        ),
        for (final entry in entries)
          switch (entry) {
            _ChatEntryOf(:final chat) => _chatRow(chat),
            _RoomEntryOf(:final room) => _roomRow(context, room),
          },
        if (messengers.isNotEmpty)
          _FoldedChats(
            label: appStrings.messaging,
            holdsOpenChat: messengers.any(
              (chat) => _isOpen(_ChatEntryOf(chat)),
            ),
            children: messengers.map(_chatRow).toList(),
          ),
      ],
    );
  }

  bool _isOpen(_ChatListEntry entry) => switch (entry) {
    _ChatEntryOf(:final chat) =>
      controller.chatOnScreen &&
          controller.openChatSummary?.id == chat.id,
    _RoomEntryOf(:final room) => controller.activeRoomId == room.id,
  };

  Widget _chatRow(ChatSummary chat, {String? title}) {
    final active = _isOpen(_ChatEntryOf(chat));
    final unread = !active && controller.isChatUnread(chat);
    return _ChatRow(
      key: ValueKey<String>('chat-row-${chat.id}'),
      label: title ?? controller.chatTitle(chat),
      status: _chatStateLabel(chat.state, unread),
      leading: _ChatStateIcon(
        state: chat.state,
        unread: unread,
        idle: chat.inApp
            ? Icons.chat_bubble_outline
            : _taskDeliveryPlatformIcon(chat.platform),
        active: active,
      ),
      emphasized: unread || chat.state.waitsForUser,
      active: active,
      touch: touch,
      menu: chat.inApp
          ? _ChatMenuButton(
              controller: controller,
              chat: chat,
              size: touch ? 44 : 28,
              onOpened: onOpened,
            )
          : null,
      onTap: () => _open(() => controller.openChatById(chat.id)),
    );
  }

  Widget _roomRow(BuildContext context, RoomItem room) {
    final active = _isOpen(_RoomEntryOf(room));
    final unread = !active && controller.isRoomUnread(room.id);
    final state = controller.isRoomWorking(room.id)
        ? ChatState.running
        : ChatState.idle;
    return _ChatRow(
      key: ValueKey<String>('room-row-${room.id}'),
      label: room.title,
      status: _chatStateLabel(state, unread),
      leading: _ChatStateIcon(
        state: state,
        unread: unread,
        idle: Icons.forum_outlined,
        active: active,
      ),
      emphasized: unread,
      active: active,
      touch: touch,
      menu: _ChatRowMenuButton(
        tooltip: appStrings.editRoom,
        icon: Icons.tune_rounded,
        size: touch ? 44 : 28,
        onPressed: () => _openRoomEditor(context, controller, room: room),
      ),
      onTap: () => _open(() => controller.openRoom(room.id)),
    );
  }
}

/// What a row's icon says, for screen readers and tooltips.
String? _chatStateLabel(ChatState state, bool unread) => switch (state) {
  ChatState.approval => appStrings.chatNeedsApproval,
  ChatState.question => appStrings.chatHasQuestion,
  ChatState.running => appStrings.chatRunning,
  ChatState.background => appStrings.backgroundWorking,
  ChatState.idle => unread ? appStrings.chatHasNews : null,
};

/// The one place a row shows what its chat is doing. Every state has a shape
/// of its own, so none depends on telling colours apart.
class _ChatStateIcon extends StatelessWidget {
  const _ChatStateIcon({
    this.state = ChatState.idle,
    this.unread = false,
    required this.idle,
    required this.active,
  });

  final ChatState state;
  final bool unread;

  /// Shown while there is nothing to say: what kind of chat it is.
  final IconData idle;
  final bool active;

  @override
  Widget build(BuildContext context) {
    final (icon, color) = switch (state) {
      ChatState.approval => (Icons.lock_outline_rounded, _warning),
      ChatState.question => (Icons.help_outline_rounded, _warning),
      ChatState.running => (null, _accent),
      ChatState.background => (Icons.autorenew_rounded, _accent),
      ChatState.idle when unread => (Icons.mark_chat_unread_rounded, _accent),
      ChatState.idle => (idle, active ? _accent : _textMuted),
    };
    if (icon != null) return Icon(icon, size: 18, color: color);
    if (MediaQuery.disableAnimationsOf(context)) {
      return Icon(Icons.pending_outlined, size: 18, color: color);
    }
    return SizedBox.square(
      dimension: 18,
      child: Padding(
        padding: const EdgeInsets.all(2),
        child: CircularProgressIndicator(
          strokeWidth: 2,
          color: color,
          backgroundColor: color.withValues(alpha: 0.25),
        ),
      ),
    );
  }
}

class _ChatListHeading extends StatelessWidget {
  const _ChatListHeading(this.label, {this.action});

  final String label;
  final Widget? action;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(11, 8, 0, 2),
      child: ConstrainedBox(
        constraints: const BoxConstraints(minHeight: 28),
        child: Row(
          children: <Widget>[
            Expanded(
              child: Semantics(
                header: true,
                child: Text(
                  label,
                  style: TextStyle(
                    color: _textMuted,
                    fontSize: 12,
                    fontWeight: FontWeight.w700,
                    letterSpacing: 0.4,
                  ),
                ),
              ),
            ),
            ?action,
          ],
        ),
      ),
    );
  }
}

/// Chats under a heading that opens and closes. It opens by itself for the chat
/// on screen.
class _FoldedChats extends StatefulWidget {
  const _FoldedChats({
    required this.label,
    required this.holdsOpenChat,
    required this.children,
  });

  final String label;
  final bool holdsOpenChat;
  final List<Widget> children;

  @override
  State<_FoldedChats> createState() => _FoldedChatsState();
}

class _FoldedChatsState extends State<_FoldedChats> {
  late bool _open = widget.holdsOpenChat;

  @override
  void didUpdateWidget(covariant _FoldedChats oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.holdsOpenChat && !oldWidget.holdsOpenChat) _open = true;
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        Semantics(
          button: true,
          expanded: _open,
          child: InkWell(
            borderRadius: BorderRadius.circular(14),
            onTap: () => setState(() => _open = !_open),
            child: _ChatListHeading(
              widget.label,
              action: Padding(
                padding: const EdgeInsets.only(right: 9),
                child: Icon(
                  _open ? Icons.expand_less_rounded : Icons.expand_more_rounded,
                  size: 18,
                  color: _textMuted,
                ),
              ),
            ),
          ),
        ),
        if (_open) ...widget.children,
      ],
    );
  }
}

/// A row in the finish of the menu's buttons below it, with a state and a menu
/// of its own.
class _ChatRow extends StatefulWidget {
  const _ChatRow({
    super.key,
    required this.label,
    required this.leading,
    required this.onTap,
    this.status,
    this.menu,
    this.active = false,
    this.emphasized = false,
    this.touch = false,
  });

  final String label;
  final Widget leading;
  final VoidCallback onTap;

  /// The state in words.
  final String? status;
  final Widget? menu;
  final bool active;
  final bool emphasized;
  final bool touch;

  @override
  State<_ChatRow> createState() => _ChatRowState();
}

class _ChatRowState extends State<_ChatRow> {
  bool _hovering = false;
  bool _focused = false;

  @override
  Widget build(BuildContext context) {
    final radius = BorderRadius.circular(14);
    final status = widget.status;
    final row = Row(
      children: <Widget>[
        Expanded(
          child: Semantics(
            button: true,
            selected: widget.active,
            label: status == null ? widget.label : '${widget.label}, $status',
            excludeSemantics: true,
            onTap: widget.onTap,
            child: InkWell(
              borderRadius: radius,
              onTap: widget.onTap,
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: 11,
                  vertical: 9,
                ),
                child: Row(
                  children: <Widget>[
                    widget.leading,
                    const SizedBox(width: 11),
                    Expanded(
                      child: Text(
                        widget.label,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: GoogleFonts.geist(
                          fontSize: 13,
                          fontWeight: widget.emphasized
                              ? FontWeight.w800
                              : FontWeight.w600,
                          letterSpacing: -0.1,
                          color: widget.active || widget.emphasized
                              ? _textPrimary
                              : _textSecondary,
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
        if (widget.menu case final menu?)
          AnimatedOpacity(
            duration: const Duration(milliseconds: 180),
            curve: Curves.easeOutCubic,
            opacity: widget.touch || _hovering || _focused ? 1 : 0,
            alwaysIncludeSemantics: true,
            child: menu,
          ),
      ],
    );
    return Padding(
      padding: const EdgeInsets.only(bottom: 2),
      child: MouseRegion(
        onEnter: (_) => setState(() => _hovering = true),
        onExit: (_) => setState(() => _hovering = false),
        child: Focus(
          canRequestFocus: false,
          skipTraversal: true,
          onFocusChange: (focused) => setState(() => _focused = focused),
          child: Material(
            color: Colors.transparent,
            child: AnimatedContainer(
              duration: const Duration(milliseconds: 180),
              curve: Curves.easeOutCubic,
              constraints: BoxConstraints(minHeight: widget.touch ? 48 : 36),
              alignment: Alignment.center,
              decoration: BoxDecoration(
                color: widget.active
                    ? _accentMuted
                    : _hovering
                    ? _bgTertiary.withValues(alpha: 0.66)
                    : Colors.transparent,
                borderRadius: radius,
              ),
              child: status == null
                  ? row
                  : Tooltip(
                      message: status,
                      excludeFromSemantics: true,
                      waitDuration: const Duration(milliseconds: 500),
                      child: row,
                    ),
            ),
          ),
        ),
      ),
    );
  }
}

class _ChatRowMenuButton extends StatelessWidget {
  const _ChatRowMenuButton({
    required this.tooltip,
    required this.icon,
    required this.size,
    required this.onPressed,
  });

  final String tooltip;
  final IconData icon;
  final double size;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    return IconButton(
      tooltip: tooltip,
      style: IconButton.styleFrom(
        tapTargetSize: MaterialTapTargetSize.shrinkWrap,
        minimumSize: Size.square(size),
        padding: EdgeInsets.zero,
      ),
      iconSize: 18,
      color: _textSecondary,
      onPressed: onPressed,
      icon: Icon(icon),
    );
  }
}

/// What can be done with a chat: name it, see what came up in it, or delete it.
class _ChatMenuButton extends StatelessWidget {
  const _ChatMenuButton({
    required this.controller,
    required this.chat,
    required this.size,
    this.onOpened,
  });

  final NeoAgentController controller;
  final ChatSummary chat;
  final double size;

  /// Called as soon as the user picked something that opens another page.
  final VoidCallback? onOpened;

  @override
  Widget build(BuildContext context) {
    return MenuAnchor(
      menuChildren: <Widget>[
        MenuItemButton(
          leadingIcon: const Icon(Icons.edit_outlined, size: 18),
          onPressed: () => _renameChat(context, controller, chat),
          child: Text(appStrings.rename),
        ),
        MenuItemButton(
          leadingIcon: const Icon(Icons.photo_library_outlined, size: 18),
          onPressed: () {
            onOpened?.call();
            controller.openLibraryOf(chat);
          },
          child: Text(appStrings.libraryOfChat),
        ),
        MenuItemButton(
          leadingIcon: Icon(
            Icons.delete_outline_rounded,
            size: 18,
            color: _danger,
          ),
          onPressed: () => _deleteChat(context, controller, chat),
          child: Text(appStrings.delete, style: TextStyle(color: _danger)),
        ),
      ],
      builder: (context, menu, _) => _ChatRowMenuButton(
        tooltip: appStrings.chatOptions,
        icon: Icons.more_horiz_rounded,
        size: size,
        onPressed: () => menu.isOpen ? menu.close() : menu.open(),
      ),
    );
  }
}

Future<void> _renameChat(
  BuildContext context,
  NeoAgentController controller,
  ChatSummary chat,
) => showDialog<void>(
  context: context,
  builder: (_) => _RenameChatDialog(controller: controller, chat: chat),
);

Future<void> _deleteChat(
  BuildContext context,
  NeoAgentController controller,
  ChatSummary chat,
) async {
  final confirmed = await _confirmIntegrationAction(
    context,
    icon: Icons.delete_outline_rounded,
    title: appStrings.deleteChatTitle(controller.chatTitle(chat)),
    body: appStrings.deleteChatBody,
    confirmLabel: appStrings.delete,
  );
  if (!confirmed) return;
  try {
    await controller.deleteChat(chat.id);
  } catch (error) {
    controller.showInlineError(controller.friendlyErrorMessage(error));
  }
}

class _RenameChatDialog extends StatefulWidget {
  const _RenameChatDialog({required this.controller, required this.chat});

  final NeoAgentController controller;
  final ChatSummary chat;

  @override
  State<_RenameChatDialog> createState() => _RenameChatDialogState();
}

class _RenameChatDialogState extends State<_RenameChatDialog> {
  late final TextEditingController _title = TextEditingController(
    text: widget.chat.title,
  )..selection = TextSelection(
      baseOffset: 0,
      extentOffset: widget.chat.title.length,
    );
  bool _saving = false;
  String? _error;

  @override
  void dispose() {
    _title.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final title = _title.text.trim();
    if (title.isEmpty || _saving) return;
    setState(() => _saving = true);
    try {
      await widget.controller.renameChat(widget.chat.id, title);
      if (mounted) Navigator.of(context).pop();
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _saving = false;
        _error = widget.controller.friendlyErrorMessage(error);
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      backgroundColor: _bgCard,
      title: Text(appStrings.renameChat),
      content: SizedBox(
        width: 360,
        child: TextField(
          controller: _title,
          autofocus: true,
          enabled: !_saving,
          maxLength: 120,
          textInputAction: TextInputAction.done,
          onSubmitted: (_) => _save(),
          decoration: InputDecoration(
            labelText: appStrings.chatName,
            errorText: _error,
            counterText: '',
          ),
        ),
      ),
      actions: <Widget>[
        TextButton(
          onPressed: _saving ? null : () => Navigator.of(context).pop(),
          child: Text(appStrings.cancel),
        ),
        ValueListenableBuilder<TextEditingValue>(
          valueListenable: _title,
          builder: (context, value, _) => FilledButton(
            onPressed: _saving || value.text.trim().isEmpty ? null : _save,
            child: Text(appStrings.save),
          ),
        ),
      ],
    );
  }
}

// ─── Without a sidebar ─────────────────────────────────────────────────────

/// The chats in a drawer, where the window has no room for the sidebar.
class _ChatDrawer extends StatelessWidget {
  const _ChatDrawer({required this.controller});

  final NeoAgentController controller;

  @override
  Widget build(BuildContext context) {
    return Drawer(
      width: 304,
      backgroundColor: _bgSecondary,
      child: SafeArea(
        child: ListenableBuilder(
          listenable: controller,
          builder: (context, _) => ListView(
            padding: const EdgeInsets.fromLTRB(12, 12, 12, 16),
            children: <Widget>[
              _ChatListView(
                controller: controller,
                touch: true,
                onOpened: () => Scaffold.of(context).closeDrawer(),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// Opens the drawer, and says how many chats in it wait for the user.
class _ChatDrawerButton extends StatelessWidget {
  const _ChatDrawerButton({required this.controller});

  final NeoAgentController controller;

  @override
  Widget build(BuildContext context) {
    final waiting = controller.chatsWaitingElsewhere.length;
    final news =
        waiting == 0 &&
        controller.chats
            .of(controller.selectedAgentId ?? '')
            .any(
              (chat) =>
                  chat.id != controller.openChatSummary?.id &&
                  controller.isChatUnread(chat),
            );
    return IconButton(
      tooltip: waiting == 0
          ? appStrings.chats
          : '${appStrings.chats}, ${appStrings.chatsWaiting(waiting)}',
      onPressed: () => Scaffold.of(context).openDrawer(),
      icon: Badge(
        isLabelVisible: waiting > 0 || news,
        label: waiting > 0 ? Text('$waiting') : null,
        backgroundColor: _accent,
        textColor: _bgPrimary,
        child: Icon(Icons.forum_outlined, size: 22, color: _textSecondary),
      ),
    );
  }
}

/// Over the composer when there is no sidebar to show it: another chat asked
/// something. Approvals have a banner of their own.
class _WaitingChatStrip extends StatelessWidget {
  const _WaitingChatStrip({required this.controller});

  final NeoAgentController controller;

  @override
  Widget build(BuildContext context) {
    final asking = controller.chatsWaitingElsewhere
        .where((chat) => chat.state == ChatState.question)
        .toList();
    if (asking.isEmpty) return const SizedBox.shrink();
    final chat = asking.first;
    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Semantics(
        liveRegion: true,
        child: Material(
          color: _accent.withValues(alpha: 0.10),
          borderRadius: BorderRadius.circular(12),
          child: InkWell(
            borderRadius: BorderRadius.circular(12),
            onTap: () => unawaited(controller.openChatById(chat.id)),
            child: Container(
              constraints: const BoxConstraints(minHeight: 44),
              padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 8),
              decoration: BoxDecoration(
                borderRadius: BorderRadius.circular(12),
                border: Border.all(color: _accent.withValues(alpha: 0.32)),
              ),
              child: Row(
                children: <Widget>[
                  Icon(Icons.help_outline_rounded, size: 18, color: _warning),
                  const SizedBox(width: 10),
                  Expanded(
                    child: Text(
                      asking.length == 1
                          ? appStrings.chatAsksYou(
                              controller.chatTitleWithAgent(chat),
                            )
                          : appStrings.chatsWaiting(asking.length),
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        color: _textPrimary,
                        fontSize: 13,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ),
                  Icon(
                    Icons.chevron_right_rounded,
                    size: 18,
                    color: _textSecondary,
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
