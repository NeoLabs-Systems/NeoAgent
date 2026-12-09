part of 'main.dart';

/// The MCP tab: the agent's servers, then the registry's remote apps to
/// connect in one tap. Apps an official integration already covers stay
/// hidden while that integration is on offer, so there is one way to add each.
class _McpTab extends StatefulWidget {
  const _McpTab({
    required this.controller,
    required this.servers,
    required this.query,
  });

  final NeoAgentController controller;

  /// The agent's servers, already narrowed by the search.
  final List<McpServerItem> servers;
  final String query;

  @override
  State<_McpTab> createState() => _McpTabState();
}

class _McpTabState extends State<_McpTab> {
  List<McpCatalogApp> _apps = const <McpCatalogApp>[];
  bool _loading = true;
  String? _error;
  String _category = '';
  String _status = 'all';
  final Set<String> _connecting = <String>{};

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final apps = await widget.controller.fetchMcpCatalog();
      if (!mounted) return;
      setState(() {
        _apps = apps;
        _loading = false;
        _error = null;
      });
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _loading = false;
        _error = formatCaughtError(error);
      });
    }
  }

  /// The server an app is connected to, if it still exists.
  McpServerItem? _serverOf(McpCatalogApp app) => widget.controller.mcpServers
      .where((server) => server.id == app.serverId)
      .firstOrNull;

  bool _coveredByIntegration(McpCatalogApp app) =>
      app.integration.isNotEmpty &&
      widget.controller.officialIntegrations.any(
        (item) => item.id == app.integration && _integrationOffered(item),
      );

  bool _matches(McpCatalogApp app) {
    final query = widget.query.toLowerCase();
    return query.isEmpty ||
        <String>[
          app.name,
          app.description,
          app.category,
          app.url,
        ].any((field) => field.toLowerCase().contains(query));
  }

  Future<void> _connect(McpCatalogApp app) async {
    var draft = app.draft;
    if (app.auth == 'bearer') {
      final token = await _askMcpToken(context, app);
      if (token == null || !mounted) return;
      draft = draft.withToken(token);
    }
    setState(() => _connecting.add(app.id));
    try {
      await widget.controller.connectMcpServers(<McpServerDraft>[draft]);
      await _load();
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(appStrings.mcpAppConnected(app.name))),
      );
    } catch (error) {
      if (mounted) {
        _showFormError(context, widget.controller.friendlyErrorMessage(error));
      }
    } finally {
      if (mounted) setState(() => _connecting.remove(app.id));
    }
  }

  @override
  Widget build(BuildContext context) {
    final controller = widget.controller;
    final offered = _apps
        .where((app) => !_coveredByIntegration(app) && _matches(app))
        .toList();
    final suggested = widget.query.isEmpty
        ? offered
              .where((app) => app.suggested && _serverOf(app) == null)
              .toList()
        : const <McpCatalogApp>[];
    final categories = _catalogCategories(offered.map((app) => app.category));
    final category = categories.contains(_category) ? _category : '';
    final browse = offered.where((app) {
      if (category.isNotEmpty && app.category != category) return false;
      final connected = _serverOf(app) != null;
      return switch (_status) {
        'connected' => connected,
        'available' => !connected,
        _ => true,
      };
    }).toList();

    return ListView(
      padding: const EdgeInsets.only(bottom: 24),
      children: <Widget>[
        _ToolsSectionBar(
          title: appStrings.mcpServers,
          count: widget.servers.length,
          trailing: <Widget>[
            _ToolCardButton(
              label: appStrings.mcpConnectCustom,
              primary: false,
              onPressed: () => _openMcpPaste(context, controller),
            ),
          ],
        ),
        if (widget.servers.isEmpty)
          _ToolsQuietNote(
            icon: Icons.dns_outlined,
            text: widget.query.isEmpty
                ? appStrings.mcpNoServersYet
                : appStrings.noMcpServersMatchThisSearch,
          )
        else
          for (final (index, server) in widget.servers.indexed) ...<Widget>[
            if (index > 0) const SizedBox(height: 10),
            _McpServerTile(controller: controller, server: server),
          ],
        if (suggested.isNotEmpty) ...<Widget>[
          const SizedBox(height: 32),
          _ToolsSectionBar(
            title: appStrings.mcpSuggested,
            count: suggested.length,
          ),
          _ToolCardGrid(
            children: <Widget>[
              for (final app in suggested) _appCard(app),
            ],
          ),
        ],
        const SizedBox(height: 32),
        _ToolsSectionBar(
          title: appStrings.mcpApps,
          count: _loading ? null : browse.length,
          trailing: <Widget>[
            _ToolsFilterMenu(
              icon: Icons.tune_rounded,
              label: appStrings.status,
              value: _status,
              options: const <String>['all', 'connected', 'available'],
              optionLabel: (option) => switch (option) {
                'connected' => appStrings.connected,
                'available' => appStrings.mcpNotConnected,
                _ => appStrings.all,
              },
              onSelected: (value) => setState(() => _status = value),
            ),
          ],
        ),
        if (categories.length > 2) ...<Widget>[
          _ToolsChipBar<String>(
            options: categories,
            selected: category,
            label: _catalogCategoryLabel,
            onSelected: (value) => setState(() => _category = value),
          ),
          const SizedBox(height: 14),
        ],
        if (_loading)
          const Padding(
            padding: EdgeInsets.symmetric(vertical: 12),
            child: LinearProgressIndicator(minHeight: 2),
          )
        else if (browse.isEmpty)
          _ToolsQuietNote(
            icon: _error == null
                ? Icons.travel_explore_rounded
                : Icons.cloud_off_rounded,
            text: _error ?? appStrings.mcpNoAppsMatch,
          )
        else
          _ToolCardGrid(
            children: <Widget>[for (final app in browse) _appCard(app)],
          ),
      ],
    );
  }

  Widget _appCard(McpCatalogApp app) {
    final server = _serverOf(app);
    void open() => server == null
        ? _connect(app)
        : _openMcpServerDetail(context, widget.controller, server);
    return _ToolCard(
      key: ValueKey<String>('mcp-app:${app.id}'),
      name: app.name,
      onTap: open,
      meta: Text(
        '${_catalogCategoryLabel(app.category)} · ${_mcpAuthLabel(app.auth)}',
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
        style: TextStyle(color: _textMuted, fontSize: 12),
      ),
      trailing: server == null
          ? _ToolCardButton(
              label: appStrings.connect,
              busy: _connecting.contains(app.id),
              onPressed: () => _connect(app),
            )
          : _ToolCardButton(
              label: appStrings.open,
              primary: false,
              onPressed: open,
            ),
      body: Text(
        app.description.ifEmpty(appStrings.noDescription),
        maxLines: 2,
        overflow: TextOverflow.ellipsis,
        style: TextStyle(color: _textSecondary, fontSize: 12.5, height: 1.35),
      ),
    );
  }
}

/// How an app signs in, in the words a card shows.
String _mcpAuthLabel(String auth) => switch (auth) {
  'oauth' => appStrings.mcpAuthSignIn,
  'bearer' => appStrings.mcpAuthToken,
  _ => appStrings.mcpAuthOpen,
};

void _openMcpServerDetail(
  BuildContext context,
  NeoAgentController controller,
  McpServerItem server,
) {
  _showToolDetail(
    context,
    icon: _McpServerIcon(server: server),
    title: server.name,
    subtitle: appStrings.mcpServer,
    child: McpServerDetailView(controller: controller, serverId: server.id),
  );
}

class _McpServerIcon extends StatelessWidget {
  const _McpServerIcon({required this.server});

  final McpServerItem server;

  @override
  Widget build(BuildContext context) {
    final color = server.hasError ? _danger : _accentAlt;
    return _ToolIconTile(
      color: color,
      child: Icon(Icons.dns_rounded, size: 22, color: color),
    );
  }
}

/// Asks for the token an app signs in with. Null when the person cancels.
Future<String?> _askMcpToken(BuildContext context, McpCatalogApp app) {
  return showDialog<String>(
    context: context,
    builder: (_) => _McpTokenDialog(app: app),
  );
}

class _McpTokenDialog extends StatefulWidget {
  const _McpTokenDialog({required this.app});

  final McpCatalogApp app;

  @override
  State<_McpTokenDialog> createState() => _McpTokenDialogState();
}

class _McpTokenDialogState extends State<_McpTokenDialog> {
  final TextEditingController _token = TextEditingController();

  @override
  void initState() {
    super.initState();
    _token.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _token.dispose();
    super.dispose();
  }

  void _submit() {
    final token = _token.text.trim();
    if (token.isNotEmpty) Navigator.of(context).pop(token);
  }

  @override
  Widget build(BuildContext context) {
    final app = widget.app;
    return _IntegrationDialog(
      title: appStrings.mcpConnectApp(app.name),
      subtitle: app.url,
      badge: _ToolLetterBadge(name: app.name, size: 38),
      onClose: () => Navigator.of(context).pop(),
      actions: <Widget>[
        if (app.docs.isNotEmpty)
          TextButton(
            onPressed: () => _openExternalLink(app.docs),
            child: Text(appStrings.mcpWhereToGetToken),
          ),
        FilledButton(
          onPressed: _token.text.trim().isEmpty ? null : _submit,
          child: Text(appStrings.connect),
        ),
      ],
      body: <Widget>[
        _IntegrationHint(app.authHint.ifEmpty(appStrings.mcpTokenHint)),
        TextField(
          controller: _token,
          autofocus: true,
          obscureText: true,
          onSubmitted: (_) => _submit(),
          decoration: InputDecoration(labelText: appStrings.bearerToken2),
        ),
      ],
    );
  }
}

/// "Connect custom MCP": paste a URL, an mcp.json or a `claude mcp add` line,
/// see what NeoAgent can connect, and connect it. The manual form stays one
/// tap away for anything a paste can't say.
Future<void> _openMcpPaste(
  BuildContext context,
  NeoAgentController controller,
) {
  return showDialog<void>(
    context: context,
    builder: (_) => _McpPasteDialog(controller: controller),
  );
}

class _McpPasteDialog extends StatefulWidget {
  const _McpPasteDialog({required this.controller});

  final NeoAgentController controller;

  @override
  State<_McpPasteDialog> createState() => _McpPasteDialogState();
}

class _McpPasteDialogState extends State<_McpPasteDialog> {
  final TextEditingController _text = TextEditingController();
  final List<TextEditingController> _tokens = <TextEditingController>[];
  Timer? _debounce;
  int _request = 0;
  McpPasteResult _result = McpPasteResult.empty;
  bool _parsing = false;
  bool _connecting = false;
  String _error = '';

  @override
  void initState() {
    super.initState();
    _text.addListener(_scheduleParse);
  }

  @override
  void dispose() {
    _debounce?.cancel();
    _text.dispose();
    for (final token in _tokens) {
      token.dispose();
    }
    super.dispose();
  }

  void _scheduleParse() {
    _debounce?.cancel();
    final text = _text.text.trim();
    if (text.isEmpty) {
      _request++;
      _setResult(McpPasteResult.empty);
      return;
    }
    setState(() => _parsing = true);
    _debounce = Timer(const Duration(milliseconds: 350), () => _parse(text));
  }

  Future<void> _parse(String text) async {
    final request = ++_request;
    try {
      final result = await widget.controller.parseMcpPaste(text);
      if (mounted && request == _request) _setResult(result);
    } catch (error) {
      if (!mounted || request != _request) return;
      setState(() {
        _parsing = false;
        _error = widget.controller.friendlyErrorMessage(error);
      });
    }
  }

  void _setResult(McpPasteResult result) {
    for (final token in _tokens) {
      token.dispose();
    }
    _tokens
      ..clear()
      ..addAll(
        result.servers.map((_) {
          final token = TextEditingController();
          token.addListener(() => setState(() {}));
          return token;
        }),
      );
    setState(() {
      _result = result;
      _parsing = false;
      _error = '';
    });
  }

  bool get _ready =>
      _result.servers.isNotEmpty &&
      !_parsing &&
      _result.servers.indexed.every(
        (entry) => !entry.$2.needsToken || _tokens[entry.$1].text.trim().isNotEmpty,
      );

  Future<void> _connect() async {
    final drafts = <McpServerDraft>[
      for (final (index, server) in _result.servers.indexed)
        server.needsToken
            ? server.withToken(_tokens[index].text.trim())
            : server,
    ];
    setState(() {
      _connecting = true;
      _error = '';
    });
    try {
      await widget.controller.connectMcpServers(drafts);
      if (!mounted) return;
      Navigator.of(context).pop();
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            drafts.length == 1
                ? appStrings.mcpAppConnected(drafts.first.name)
                : appStrings.mcpServersConnected(drafts.length),
          ),
        ),
      );
    } catch (error) {
      if (mounted) {
        setState(() => _error = widget.controller.friendlyErrorMessage(error));
      }
    } finally {
      if (mounted) setState(() => _connecting = false);
    }
  }

  void _setUpManually() {
    final controller = widget.controller;
    Navigator.of(context).pop();
    _openMcpEditor(context, controller);
  }

  @override
  Widget build(BuildContext context) {
    final count = _result.servers.length;
    return _IntegrationDialog(
      width: 640,
      title: appStrings.mcpConnectCustom,
      subtitle: appStrings.mcpPasteSubtitle,
      badge: _ToolIconTile(
        color: _accentAlt,
        child: Icon(Icons.dns_rounded, size: 22, color: _accentAlt),
      ),
      error: _error,
      onClose: _connecting ? null : () => Navigator.of(context).pop(),
      actions: <Widget>[
        TextButton(
          onPressed: _connecting ? null : _setUpManually,
          child: Text(appStrings.mcpSetUpManually),
        ),
        FilledButton(
          onPressed: _ready && !_connecting ? _connect : null,
          child: _IntegrationBusyLabel(
            busy: _connecting,
            label: count > 1
                ? appStrings.mcpConnectCount(count)
                : appStrings.connect,
          ),
        ),
      ],
      body: <Widget>[
        TextField(
          controller: _text,
          autofocus: true,
          enabled: !_connecting,
          minLines: 4,
          maxLines: 10,
          style: _monoStyle(size: 12.5, color: _textPrimary),
          decoration: InputDecoration(
            hintText: appStrings.mcpPasteHint,
            hintStyle: _monoStyle(size: 12.5, color: _textMuted),
            alignLabelWithHint: true,
          ),
        ),
        const SizedBox(height: 14),
        if (_parsing)
          const LinearProgressIndicator(minHeight: 2)
        else if (_text.text.trim().isNotEmpty && _result.isEmpty)
          _ToolsQuietNote(
            icon: Icons.help_outline_rounded,
            text: appStrings.mcpPasteNothingFound,
          ),
        for (final (index, server) in _result.servers.indexed) ...<Widget>[
          _McpPastedRow(
            server: server,
            token: server.needsToken ? _tokens[index] : null,
          ),
          const SizedBox(height: 8),
        ],
        for (final skipped in _result.skipped) ...<Widget>[
          _McpSkippedRow(skipped: skipped),
          const SizedBox(height: 8),
        ],
      ],
    );
  }
}

/// A server the paste named: what will be added, and a token field when the
/// snippet left a placeholder for it.
class _McpPastedRow extends StatelessWidget {
  const _McpPastedRow({required this.server, this.token});

  final McpServerDraft server;
  final TextEditingController? token;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: _bgSecondary,
        borderRadius: BorderRadius.circular(AppRadius.card),
        border: Border.all(color: _border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Row(
            children: <Widget>[
              _ToolLetterBadge(name: server.name, size: 30),
              const SizedBox(width: 10),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Text(
                      server.name,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        color: _textPrimary,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                    Text(
                      server.url,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: _monoStyle(size: 11.5, color: _textMuted),
                    ),
                  ],
                ),
              ),
              const SizedBox(width: 8),
              _ToolTag(label: _mcpAuthLabel(server.auth), color: _accentAlt),
            ],
          ),
          if (token != null) ...<Widget>[
            const SizedBox(height: 10),
            TextField(
              controller: token,
              obscureText: true,
              decoration: InputDecoration(
                isDense: true,
                labelText: appStrings.bearerToken2,
                helperText: appStrings.mcpPasteTokenMissing,
              ),
            ),
          ],
        ],
      ),
    );
  }
}

/// A server the paste named that NeoAgent will not add, and why.
class _McpSkippedRow extends StatelessWidget {
  const _McpSkippedRow({required this.skipped});

  final McpSkippedServer skipped;

  @override
  Widget build(BuildContext context) {
    final reason = switch (skipped.reason) {
      'local_process' => appStrings.mcpSkippedLocalProcess,
      _ => appStrings.mcpSkippedInvalidUrl,
    };
    return Container(
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        borderRadius: BorderRadius.circular(AppRadius.card),
        border: Border.all(color: _warning.withValues(alpha: 0.4)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Icon(Icons.block_rounded, size: 18, color: _warning),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text(
                  skipped.name.ifEmpty(appStrings.mcpServer),
                  style: TextStyle(
                    color: _textPrimary,
                    fontWeight: FontWeight.w700,
                  ),
                ),
                const SizedBox(height: 2),
                Text(
                  reason,
                  style: TextStyle(color: _textSecondary, fontSize: 12.5),
                ),
                if (skipped.detail.isNotEmpty) ...<Widget>[
                  const SizedBox(height: 4),
                  Text(
                    skipped.detail,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: _monoStyle(size: 11.5, color: _textMuted),
                  ),
                ],
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// The tools a running server offers, each with a switch. A tool switched
/// off disappears from the agent's next turn; the server stays connected.
class _McpToolSwitches extends StatefulWidget {
  const _McpToolSwitches({required this.controller, required this.server});

  final NeoAgentController controller;
  final McpServerItem server;

  @override
  State<_McpToolSwitches> createState() => _McpToolSwitchesState();
}

class _McpToolSwitchesState extends State<_McpToolSwitches> {
  List<McpToolItem>? _tools;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(covariant _McpToolSwitches oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.server.status != widget.server.status ||
        oldWidget.server.toolCount != widget.server.toolCount) {
      _load();
    }
  }

  Future<void> _load() async {
    if (widget.server.status != 'running') return;
    try {
      final tools = await widget.controller.fetchMcpTools(widget.server.id);
      if (mounted) setState(() => _tools = tools);
    } catch (error) {
      if (mounted) setState(() => _error = formatCaughtError(error));
    }
  }

  Future<void> _set(List<McpToolItem> next) async {
    final previous = _tools;
    setState(() => _tools = next);
    try {
      await widget.controller.setMcpDisabledTools(widget.server.id, <String>[
        for (final tool in next)
          if (!tool.enabled) tool.name,
      ]);
    } catch (error) {
      if (!mounted) return;
      setState(() => _tools = previous);
      _showFormError(context, widget.controller.friendlyErrorMessage(error));
    }
  }

  @override
  Widget build(BuildContext context) {
    final tools = _tools;
    if (widget.server.status != 'running') {
      return Text(
        appStrings.mcpToolsWhenRunning,
        style: TextStyle(color: _textSecondary, fontSize: 13),
      );
    }
    if (tools == null) {
      return _error == null
          ? const LinearProgressIndicator(minHeight: 2)
          : _InlineError(message: _error!);
    }
    final on = tools.where((tool) => tool.enabled).length;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        Row(
          children: <Widget>[
            Expanded(
              child: Text(
                appStrings.mcpToolsOnCount(on, tools.length),
                style: TextStyle(color: _textSecondary, fontSize: 13),
              ),
            ),
            if (tools.length > 1)
              TextButton(
                onPressed: () => _set(<McpToolItem>[
                  for (final tool in tools) tool.withEnabled(on == 0),
                ]),
                child: Text(
                  on == 0 ? appStrings.mcpToolsAllOn : appStrings.mcpToolsAllOff,
                ),
              ),
          ],
        ),
        const SizedBox(height: 4),
        for (final (index, tool) in tools.indexed)
          SwitchListTile(
            dense: true,
            contentPadding: EdgeInsets.zero,
            value: tool.enabled,
            title: Text(
              tool.name,
              style: _monoStyle(size: 12.5, color: _textPrimary),
            ),
            subtitle: tool.description.isEmpty
                ? null
                : Text(
                    tool.description,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(color: _textMuted, fontSize: 12),
                  ),
            onChanged: (value) => _set(<McpToolItem>[
              for (final (i, item) in tools.indexed)
                i == index ? item.withEnabled(value) : item,
            ]),
          ),
      ],
    );
  }
}
