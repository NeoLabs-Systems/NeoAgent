part of 'main.dart';

/// A website login kept in NeoAgent. The password never comes back to the
/// app; the agent fills it into the site's login form in protected mode.
class _SavedLogin {
  const _SavedLogin({
    required this.id,
    required this.label,
    required this.origin,
    required this.username,
    required this.lastUsedAt,
  });

  factory _SavedLogin.fromJson(Map<dynamic, dynamic> json) => _SavedLogin(
    id: json['id']?.toString() ?? '',
    label: json['label']?.toString() ?? '',
    origin: json['origin']?.toString() ?? '',
    username: json['username']?.toString() ?? '',
    lastUsedAt: DateTime.tryParse(json['lastUsedAt']?.toString() ?? ''),
  );

  final String id;
  final String label;
  final String origin;
  final String username;
  final DateTime? lastUsedAt;

  String get host => origin.replaceFirst('https://', '');
}

Future<List<_SavedLogin>> _fetchSavedLogins(
  NeoAgentController controller,
) async {
  final result = await controller.backendClient.fetchSavedLogins(
    controller.backendUrl,
  );
  final raw = result['logins'];
  return raw is List
      ? raw.whereType<Map>().map(_SavedLogin.fromJson).toList()
      : const <_SavedLogin>[];
}

/// The Logins tab: website logins kept in NeoAgent, and the password
/// managers (Bitwarden, 1Password, KeePass, HashiCorp Vault) the agent can
/// use without seeing their secrets.
class _LoginsTab extends StatelessWidget {
  const _LoginsTab({
    required this.controller,
    required this.logins,
    required this.onChanged,
    required this.query,
  });

  final NeoAgentController controller;

  /// The Tools page's load of the saved logins.
  final Future<List<_SavedLogin>> logins;
  final VoidCallback onChanged;
  final String query;

  bool _matches(List<String> fields) {
    final q = query.toLowerCase();
    return q.isEmpty || fields.any((f) => f.toLowerCase().contains(q));
  }

  Future<void> _edit(BuildContext context, [_SavedLogin? login]) async {
    final saved = await showDialog<bool>(
      context: context,
      builder: (_) => _SavedLoginDialog(controller: controller, login: login),
    );
    if (saved == true) onChanged();
  }

  Future<void> _delete(BuildContext context, _SavedLogin login) async {
    final authCycle = controller._authCycle;
    final backendUrl = controller.backendUrl;
    final label = login.label.trim();
    final item = label.isEmpty || label == login.host
        ? login.host
        : '$label (${login.host})';

    bool stillCurrent() =>
        context.mounted &&
        controller._isCurrentAuthCycle(authCycle) &&
        controller.backendUrl == backendUrl;

    await _confirmDelete(
      context,
      title: appStrings.delete,
      message: '$item\n\n${appStrings.itCanTBeUndone}',
      confirmLabel: appStrings.delete,
      onConfirm: () async {
        if (!stillCurrent()) return;
        try {
          await controller.backendClient.deleteSavedLogin(backendUrl, login.id);
          if (stillCurrent()) onChanged();
        } catch (error) {
          if (!context.mounted || !stillCurrent()) return;
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(content: Text(controller.friendlyErrorMessage(error))),
          );
        }
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    final vaults = controller.officialIntegrations
        .where(_isVaultIntegration)
        .where(_integrationOffered)
        .where((item) => _matches(<String>[item.label, item.description]))
        .toList();
    return FutureBuilder<List<_SavedLogin>>(
      future: logins,
      builder: (context, snapshot) {
        final all = snapshot.data ?? const <_SavedLogin>[];
        final visible = all
            .where((l) => _matches(<String>[l.label, l.origin, l.username]))
            .toList();
        return ListView(
          padding: const EdgeInsets.only(bottom: 24),
          children: <Widget>[
            _ToolsSectionBar(
              title: appStrings.savedLogins,
              count: all.length,
              trailing: <Widget>[
                _ToolCardButton(
                  label: appStrings.savedLoginAdd,
                  primary: false,
                  onPressed: () => _edit(context),
                ),
              ],
            ),
            if (snapshot.hasError)
              InlineNotice(
                tone: NoticeTone.danger,
                message: controller.friendlyErrorMessage(snapshot.error!),
                actionLabel: appStrings.retry,
                onAction: onChanged,
              )
            else if (snapshot.connectionState != ConnectionState.done)
              const Padding(
                padding: EdgeInsets.all(24),
                child: Center(child: CircularProgressIndicator()),
              )
            else if (visible.isEmpty)
              _ToolsQuietNote(
                icon: Icons.key_outlined,
                text: query.isEmpty
                    ? appStrings.savedLoginsEmpty
                    : appStrings.nothingFound,
              )
            else
              for (final (index, login) in visible.indexed) ...<Widget>[
                if (index > 0) const SizedBox(height: 10),
                _ToolTile(
                  icon: _ToolLetterBadge(name: login.host, size: 48),
                  title: login.label,
                  subtitle: login.username.ifEmpty(login.host),
                  meta: <String>[login.host],
                  trailing: IconButton(
                    tooltip: appStrings.delete,
                    onPressed: () => _delete(context, login),
                    icon: const Icon(Icons.delete_outline_rounded, size: 20),
                  ),
                  onTap: () => _edit(context, login),
                ),
              ],
            if (vaults.isNotEmpty) ...<Widget>[
              const SizedBox(height: 32),
              _ToolsSectionBar(title: appStrings.passwordManagers),
              _IntegrationGrid(controller: controller, items: vaults),
            ],
          ],
        );
      },
    );
  }
}

/// Password managers are reached from the Logins tab, not Integrations.
bool _isVaultIntegration(OfficialIntegrationItem item) =>
    _vaultProviderIds.contains(item.id);

class _SavedLoginDialog extends StatefulWidget {
  const _SavedLoginDialog({required this.controller, this.login});

  final NeoAgentController controller;

  /// The login to change; null adds one.
  final _SavedLogin? login;

  @override
  State<_SavedLoginDialog> createState() => _SavedLoginDialogState();
}

class _SavedLoginDialogState extends State<_SavedLoginDialog> {
  late final TextEditingController _url = TextEditingController(
    text: widget.login?.origin ?? '',
  );
  late final TextEditingController _username = TextEditingController(
    text: widget.login?.username ?? '',
  );
  final TextEditingController _password = TextEditingController();
  late final TextEditingController _label = TextEditingController(
    text: widget.login?.label ?? '',
  );
  bool _saving = false;
  String _error = '';

  bool get _editing => widget.login != null;

  @override
  void initState() {
    super.initState();
    _url.addListener(() => setState(() {}));
    _password.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _url.dispose();
    _username.dispose();
    _password.dispose();
    _label.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    setState(() {
      _saving = true;
      _error = '';
    });
    var url = _url.text.trim();
    if (!url.contains('://')) url = 'https://$url';
    try {
      await widget.controller.backendClient.saveSavedLogin(
        widget.controller.backendUrl,
        id: widget.login?.id ?? '',
        url: url,
        username: _username.text.trim(),
        password: _password.text,
        label: _label.text.trim(),
      );
      if (mounted) Navigator.of(context).pop(true);
    } catch (error) {
      if (mounted) {
        setState(() => _error = widget.controller.friendlyErrorMessage(error));
      }
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final ready =
        !_saving &&
        _url.text.trim().isNotEmpty &&
        (_editing || _password.text.isNotEmpty);
    return _IntegrationDialog(
      title: _editing ? widget.login!.label : appStrings.savedLoginAdd,
      subtitle: appStrings.savedLoginSubtitle,
      badge: _ToolIconTile(
        color: _accentAlt,
        child: Icon(Icons.key_rounded, size: 22, color: _accentAlt),
      ),
      error: _error,
      onClose: _saving ? null : () => Navigator.of(context).pop(),
      actions: <Widget>[
        FilledButton(
          onPressed: ready ? _save : null,
          child: _IntegrationBusyLabel(busy: _saving, label: appStrings.save),
        ),
      ],
      body: <Widget>[
        TextField(
          controller: _url,
          autofocus: !_editing,
          enabled: !_saving,
          keyboardType: TextInputType.url,
          decoration: InputDecoration(
            labelText: appStrings.savedLoginSite,
            hintText: 'https://example.com',
          ),
        ),
        const SizedBox(height: 12),
        TextField(
          controller: _username,
          enabled: !_saving,
          autofillHints: const <String>[AutofillHints.username],
          decoration: InputDecoration(labelText: appStrings.username),
        ),
        const SizedBox(height: 12),
        TextField(
          controller: _password,
          enabled: !_saving,
          obscureText: true,
          autofillHints: const <String>[AutofillHints.password],
          decoration: InputDecoration(
            labelText: appStrings.password,
            helperText: _editing ? appStrings.savedLoginKeepPassword : null,
          ),
        ),
        const SizedBox(height: 12),
        TextField(
          controller: _label,
          enabled: !_saving,
          decoration: InputDecoration(labelText: appStrings.savedLoginName),
          onSubmitted: (_) => ready ? _save() : null,
        ),
      ],
    );
  }
}
