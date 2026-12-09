part of 'main.dart';

// ─── Remote agents (A2A) ───────────────────────────────────────────────────
//
// The Tools page's Agent2Agent tab: whether agents built elsewhere may give
// one of yours a task, and the remote agents yours can hand work to.

/// A remote agent the account connected.
class RemoteAgentItem {
  const RemoteAgentItem({
    required this.id,
    required this.name,
    required this.description,
    required this.cardUrl,
    required this.skills,
    required this.hasKey,
    required this.enabled,
  });

  factory RemoteAgentItem.fromJson(Map<dynamic, dynamic> json) =>
      RemoteAgentItem(
        id: json['id']?.toString() ?? '',
        name: json['name']?.toString() ?? '',
        description: json['description']?.toString() ?? '',
        cardUrl: json['cardUrl']?.toString() ?? '',
        skills: <String>[
          for (final skill in (json['skills'] as List? ?? const <dynamic>[]))
            if (skill is Map) skill['name']?.toString() ?? '',
        ].where((name) => name.isNotEmpty).toList(growable: false),
        hasKey: json['hasKey'] == true,
        enabled: json['enabled'] == true,
      );

  final String id;
  final String name;
  final String description;
  final String cardUrl;
  final List<String> skills;
  final bool hasKey;
  final bool enabled;
}

/// Who may reach this account over A2A, and its connected remote agents.
class A2AOverview {
  const A2AOverview({
    required this.enabled,
    required this.agentId,
    required this.keyHint,
    required this.lastUsedAt,
    required this.cardUrl,
    required this.agents,
  });

  static const A2AOverview empty = A2AOverview(
    enabled: false,
    agentId: '',
    keyHint: '',
    lastUsedAt: null,
    cardUrl: '',
    agents: <RemoteAgentItem>[],
  );

  factory A2AOverview.fromJson(Map<dynamic, dynamic> json) {
    final access = json['access'] is Map
        ? json['access'] as Map
        : const <dynamic, dynamic>{};
    return A2AOverview(
      enabled: access['enabled'] == true,
      agentId: access['agentId']?.toString() ?? '',
      keyHint: access['keyHint']?.toString() ?? '',
      lastUsedAt: _parseOptionalTimestamp(access['lastUsedAt']?.toString()),
      cardUrl: json['cardUrl']?.toString() ?? '',
      agents: <RemoteAgentItem>[
        for (final agent in (json['agents'] as List? ?? const <dynamic>[]))
          if (agent is Map) RemoteAgentItem.fromJson(agent),
      ],
    );
  }

  final bool enabled;
  final String agentId;
  final String keyHint;
  final DateTime? lastUsedAt;
  final String cardUrl;
  final List<RemoteAgentItem> agents;
}

class _RemoteAgentsTab extends StatelessWidget {
  const _RemoteAgentsTab({
    required this.controller,
    required this.load,
    required this.onRetry,
    required this.query,
  });

  final NeoAgentController controller;

  /// The Tools page's load of the A2A overview.
  final Future<void> load;
  final VoidCallback onRetry;
  final String query;

  bool _matches(RemoteAgentItem agent) {
    final query = this.query.toLowerCase();
    if (query.isEmpty) return true;
    return <String>[
      agent.name,
      agent.description,
      ...agent.skills,
    ].any((field) => field.toLowerCase().contains(query));
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<void>(
      future: load,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done) {
          return const Center(child: CircularProgressIndicator());
        }
        if (snapshot.hasError) {
          return ListView(
            children: <Widget>[
              InlineNotice(
                tone: NoticeTone.danger,
                message: controller.friendlyErrorMessage(snapshot.error!),
                actionLabel: appStrings.retry,
                onAction: onRetry,
              ),
            ],
          );
        }
        return ListenableBuilder(
          listenable: controller,
          builder: (context, _) => _buildList(context),
        );
      },
    );
  }

  Widget _buildList(BuildContext context) {
    final a2a = controller.a2a;
    final agents = a2a.agents.where(_matches).toList();
    return ListView(
      padding: const EdgeInsets.only(bottom: 24),
      children: <Widget>[
        _ToolsSectionBar(
          title: appStrings.remoteAgents,
          count: a2a.agents.length,
          trailing: <Widget>[
            _ToolCardButton(
              label: appStrings.a2aConnectAgent,
              primary: false,
              onPressed: () => _openConnectRemoteAgent(context, controller),
            ),
          ],
        ),
        if (agents.isEmpty)
          _ToolsQuietNote(
            icon: Icons.hub_outlined,
            text: query.isEmpty
                ? appStrings.a2aNoRemoteAgents
                : appStrings.nothingFound,
          )
        else
          for (final (index, agent) in agents.indexed) ...<Widget>[
            if (index > 0) const SizedBox(height: 10),
            _RemoteAgentTile(controller: controller, agent: agent),
          ],
        const SizedBox(height: 32),
        _ToolsSectionBar(title: appStrings.a2aReachable),
        _A2AAccessCard(controller: controller, overview: a2a),
      ],
    );
  }
}

class _RemoteAgentTile extends StatelessWidget {
  const _RemoteAgentTile({required this.controller, required this.agent});

  final NeoAgentController controller;
  final RemoteAgentItem agent;

  @override
  Widget build(BuildContext context) {
    return _ToolTile(
      icon: _ToolLetterBadge(name: agent.name, size: 48),
      title: agent.name,
      subtitle: agent.description.ifEmpty(agent.cardUrl),
      statusColor: agent.enabled ? _success : _textMuted,
      meta: <String>[
        agent.enabled ? appStrings.enabled : appStrings.disabled,
        if (agent.skills.isNotEmpty) agent.skills.take(3).join(', '),
        if (agent.hasKey) appStrings.a2aWithKey,
      ],
      trailing: _ToolActionButton(
        label: agent.enabled ? appStrings.a2aTurnOff : appStrings.a2aTurnOn,
        primary: !agent.enabled,
        onPressed: () => _run(
          context,
          controller,
          () => controller.setRemoteAgentEnabled(agent.id, !agent.enabled),
        ),
      ),
      onTap: () => _showRemoteAgentDetail(context, controller, agent),
    );
  }
}

/// Runs an A2A change and shows a failure as a snack bar.
Future<void> _run(
  BuildContext context,
  NeoAgentController controller,
  Future<void> Function() change,
) async {
  final messenger = ScaffoldMessenger.of(context);
  try {
    await change();
  } catch (error) {
    messenger.showSnackBar(
      SnackBar(content: Text(controller.friendlyErrorMessage(error))),
    );
  }
}

Future<void> _showRemoteAgentDetail(
  BuildContext context,
  NeoAgentController controller,
  RemoteAgentItem agent,
) {
  return _showToolDetail(
    context,
    icon: _ToolLetterBadge(name: agent.name, size: 48),
    title: agent.name,
    subtitle: agent.cardUrl,
    child: Builder(
      builder: (sheetContext) => Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          if (agent.description.isNotEmpty) ...<Widget>[
            Text(
              agent.description,
              style: TextStyle(color: _textSecondary, height: 1.45),
            ),
            const SizedBox(height: 18),
          ],
          if (agent.skills.isNotEmpty) ...<Widget>[
            Text(
              appStrings.skills,
              style: const TextStyle(fontWeight: FontWeight.w700),
            ),
            const SizedBox(height: 8),
            Wrap(
              spacing: 6,
              runSpacing: 6,
              children: <Widget>[
                for (final skill in agent.skills)
                  _ToolTag(label: skill, color: _toolAccentFor(agent.name)),
              ],
            ),
            const SizedBox(height: 22),
          ],
          Align(
            alignment: Alignment.centerRight,
            child: TextButton.icon(
              style: TextButton.styleFrom(foregroundColor: _danger),
              icon: const Icon(Icons.link_off_rounded, size: 18),
              label: Text(appStrings.disconnect),
              onPressed: () async {
                final confirmed = await _confirmIntegrationAction(
                  sheetContext,
                  title: appStrings.a2aDisconnectTitle(agent.name),
                  body: appStrings.a2aDisconnectBody,
                  confirmLabel: appStrings.disconnect,
                );
                if (!confirmed || !sheetContext.mounted) return;
                Navigator.of(sheetContext).pop();
                await _run(
                  context,
                  controller,
                  () => controller.disconnectRemoteAgent(agent.id),
                );
              },
            ),
          ),
        ],
      ),
    ),
  );
}

/// Inbound access: off, or the agent tasks go to, the card to give out, and
/// the key (shown in full only right after it is made).
class _A2AAccessCard extends StatefulWidget {
  const _A2AAccessCard({required this.controller, required this.overview});

  final NeoAgentController controller;
  final A2AOverview overview;

  @override
  State<_A2AAccessCard> createState() => _A2AAccessCardState();
}

class _A2AAccessCardState extends State<_A2AAccessCard> {
  bool _busy = false;

  NeoAgentController get _controller => widget.controller;

  List<AgentProfile> get _agents => _controller.agentProfiles;

  String _agentName(String id) =>
      _agents.where((agent) => agent.id == id).firstOrNull?.displayName ??
      appStrings.agent;

  Future<void> _change(Future<void> Function() change) async {
    setState(() => _busy = true);
    await _run(context, _controller, change);
    if (mounted) setState(() => _busy = false);
  }

  void _turnOn() {
    final agent =
        _agents.where((agent) => agent.isDefault).firstOrNull ??
        _agents.firstOrNull;
    if (agent == null) return;
    _change(() async => _showKey(await _controller.setA2AAccess(agent.id)));
  }

  /// A new key can be read only now, so it waits in a dialog until the
  /// user closes it.
  Future<void> _showKey(String key) async {
    if (key.isEmpty || !mounted) return;
    await showDialog<void>(
      context: context,
      barrierDismissible: false,
      builder: (context) => _IntegrationDialog(
        title: appStrings.apiKey,
        onClose: () => Navigator.of(context).pop(),
        body: <Widget>[
          _CopyableValue(value: key, copiedMessage: appStrings.a2aCopied),
          const SizedBox(height: 10),
          Text(
            appStrings.a2aKeyOnce,
            style: TextStyle(color: _warning, fontSize: 12.5, height: 1.4),
          ),
        ],
        actions: <Widget>[
          FilledButton(
            onPressed: () => Navigator.of(context).pop(),
            child: Text(appStrings.done),
          ),
        ],
      ),
    );
  }

  Future<void> _turnOff() async {
    final confirmed = await _confirmIntegrationAction(
      context,
      title: appStrings.a2aTurnOffTitle,
      body: appStrings.a2aTurnOffBody,
      confirmLabel: appStrings.a2aTurnOff,
    );
    if (!confirmed) return;
    await _change(_controller.revokeA2AAccess);
  }

  Future<void> _newKey() async {
    final confirmed = await _confirmIntegrationAction(
      context,
      title: appStrings.a2aReplaceKeyTitle,
      body: appStrings.a2aReplaceKeyBody,
      confirmLabel: appStrings.a2aNewKey,
    );
    if (!confirmed) return;
    await _change(
      () async => _showKey(
        await _controller.setA2AAccess(widget.overview.agentId, rotate: true),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final overview = widget.overview;
    final on = overview.enabled;
    final lastUsed = overview.lastUsedAt;
    return Container(
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: _bgSecondary,
        borderRadius: BorderRadius.circular(18),
        border: Border.all(color: _border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Row(
            children: <Widget>[
              _ToolIconTile(
                color: on ? _success : _textMuted,
                child: Icon(
                  Icons.hub_rounded,
                  size: 22,
                  color: on ? _success : _textMuted,
                ),
              ),
              const SizedBox(width: 14),
              Expanded(
                child: Text(
                  on
                      ? <String>[
                          appStrings.a2aTasksGoTo(_agentName(overview.agentId)),
                          lastUsed == null
                              ? appStrings.neverUsed
                              : appStrings.lastUsedArg1(
                                  _relativeTime(lastUsed),
                                ),
                        ].join('  ·  ')
                      : appStrings.a2aReachableOff,
                  style: TextStyle(color: _textSecondary, height: 1.4),
                ),
              ),
              const SizedBox(width: 12),
              _ToolActionButton(
                label: on ? appStrings.a2aTurnOff : appStrings.a2aTurnOn,
                primary: !on,
                onPressed: _busy || _agents.isEmpty
                    ? null
                    : (on ? _turnOff : _turnOn),
              ),
            ],
          ),
          if (on) ...<Widget>[
            const SizedBox(height: 16),
            if (_agents.length > 1) ...<Widget>[
              DropdownButtonFormField<String>(
                // Rebuilt from the server's choice, so a failed change
                // does not stay on screen.
                key: ValueKey(overview.agentId),
                initialValue: _agents.any((a) => a.id == overview.agentId)
                    ? overview.agentId
                    : null,
                decoration: InputDecoration(
                  labelText: appStrings.agent,
                  isDense: true,
                ),
                items: <DropdownMenuItem<String>>[
                  for (final agent in _agents)
                    DropdownMenuItem<String>(
                      value: agent.id,
                      child: Text(agent.displayName),
                    ),
                ],
                onChanged: _busy
                    ? null
                    : (id) {
                        if (id != null && id != overview.agentId) {
                          _change(() => _controller.setA2AAccess(id));
                        }
                      },
              ),
              const SizedBox(height: 12),
            ],
            _CopyableValue(
              label: appStrings.a2aCardUrl,
              value: overview.cardUrl,
              copiedMessage: appStrings.a2aCopied,
            ),
            const SizedBox(height: 8),
            Row(
              children: <Widget>[
                Expanded(
                  child: Text(
                    appStrings.a2aKeyEndingIn(overview.keyHint),
                    style: _monoStyle(size: 12, color: _textMuted),
                  ),
                ),
                TextButton(
                  onPressed: _busy ? null : _newKey,
                  child: Text(appStrings.a2aNewKey),
                ),
              ],
            ),
          ],
        ],
      ),
    );
  }
}

Future<void> _openConnectRemoteAgent(
  BuildContext context,
  NeoAgentController controller,
) {
  return showDialog<void>(
    context: context,
    builder: (_) => _ConnectRemoteAgentDialog(controller: controller),
  );
}

class _ConnectRemoteAgentDialog extends StatefulWidget {
  const _ConnectRemoteAgentDialog({required this.controller});

  final NeoAgentController controller;

  @override
  State<_ConnectRemoteAgentDialog> createState() =>
      _ConnectRemoteAgentDialogState();
}

class _ConnectRemoteAgentDialogState extends State<_ConnectRemoteAgentDialog> {
  final TextEditingController _url = TextEditingController();
  final TextEditingController _key = TextEditingController();
  bool _connecting = false;
  String _error = '';

  @override
  void initState() {
    super.initState();
    _url.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _url.dispose();
    _key.dispose();
    super.dispose();
  }

  Future<void> _connect() async {
    setState(() {
      _connecting = true;
      _error = '';
    });
    try {
      final agent = await widget.controller.connectRemoteAgent(
        _url.text.trim(),
        _key.text.trim(),
      );
      if (!mounted) return;
      final messenger = ScaffoldMessenger.of(context);
      Navigator.of(context).pop();
      messenger.showSnackBar(
        SnackBar(content: Text(appStrings.a2aAgentConnected(agent.name))),
      );
    } catch (error) {
      if (mounted) {
        setState(() => _error = widget.controller.friendlyErrorMessage(error));
      }
    } finally {
      if (mounted) setState(() => _connecting = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final ready = _url.text.trim().isNotEmpty && !_connecting;
    return _IntegrationDialog(
      title: appStrings.a2aConnectAgent,
      subtitle: appStrings.a2aConnectSubtitle,
      badge: _ToolIconTile(
        color: _accentAlt,
        child: Icon(Icons.hub_rounded, size: 22, color: _accentAlt),
      ),
      error: _error,
      onClose: _connecting ? null : () => Navigator.of(context).pop(),
      actions: <Widget>[
        FilledButton(
          onPressed: ready ? _connect : null,
          child: _IntegrationBusyLabel(
            busy: _connecting,
            label: appStrings.connect,
          ),
        ),
      ],
      body: <Widget>[
        TextField(
          controller: _url,
          autofocus: true,
          enabled: !_connecting,
          keyboardType: TextInputType.url,
          decoration: InputDecoration(
            labelText: appStrings.a2aAddress,
            hintText: 'https://agent.example.com',
          ),
        ),
        const SizedBox(height: 12),
        TextField(
          controller: _key,
          enabled: !_connecting,
          obscureText: true,
          decoration: InputDecoration(labelText: appStrings.a2aApiKeyOptional),
          onSubmitted: (_) => ready ? _connect() : null,
        ),
      ],
    );
  }
}
