part of 'main.dart';

/// Password managers the agent can use through the credential broker. The
/// agent never sees their secrets: a binding names one item and where it may
/// be used, and the server fills it in.
const Set<String> _vaultProviderIds = <String>{
  'bitwarden',
  'onepassword',
  'keepass',
  'hashicorp_vault',
};

String _vaultSetupHint(String providerId) => switch (providerId) {
  'onepassword' => appStrings.onePasswordSetupHint,
  'keepass' => appStrings.keepassSetupHint,
  _ => appStrings.hashicorpVaultSetupHint,
};

String _vaultFieldLabel(Map<dynamic, dynamic> field) => switch (field['key']) {
  'token' => appStrings.accessToken,
  'connectUrl' => appStrings.onePasswordConnectUrl,
  'database' => appStrings.keepassDatabaseFile,
  'password' => appStrings.masterPassword,
  'keyFile' => appStrings.keepassKeyFile,
  'serverUrl' => appStrings.serverUrl,
  'mount' => appStrings.vaultKvMount,
  'namespace' => appStrings.vaultNamespace,
  _ => field['label']?.toString() ?? '',
};

IconData _usageIcon(Object? usageType) => switch (usageType) {
  'http' => Icons.api_rounded,
  'env' => Icons.terminal_rounded,
  'android' => Icons.android_rounded,
  _ => Icons.language_rounded,
};

String _usageLabel(Object? usageType) => switch (usageType) {
  'http' => appStrings.apiRequest,
  'env' => appStrings.commandsOnComputer,
  'android' => appStrings.androidAppLogin,
  _ => appStrings.browserLogin,
};

String _usageHint(Object? usageType) => switch (usageType) {
  'http' => appStrings.useForApiHint,
  'env' => appStrings.useForCommandsHint,
  'android' => appStrings.useForAndroidHint,
  _ => appStrings.useForBrowserHint,
};

String _computerLabel(String computer) => switch (computer) {
  'cloud' => appStrings.cloudComputer,
  'daytona' => appStrings.daytonaSandbox,
  _ when computer.startsWith('local') => appStrings.pairedDevices,
  _ => computer,
};

List<String> _stringList(Object? value) => value is List
    ? value.map((entry) => entry.toString()).toList()
    : const <String>[];

/// Where a binding may be used, in a few words for its row.
String _bindingTargetSummary(Map<String, dynamic> binding) {
  final target = binding['target'];
  if (target is! Map) return '';
  switch (binding['usageType']) {
    case 'http':
      final origin = target['origin']?.toString() ?? '';
      final path = target['pathPrefix']?.toString() ?? '';
      return '${origin.replaceFirst('https://', '')}$path';
    case 'env':
      final names = _stringList(target['variables']).join(', ');
      final computers = _stringList(target['computers']);
      final where = computers.isEmpty
          ? appStrings.anyComputer
          : computers.map(_computerLabel).toSet().join(', ');
      return '$names · $where';
    case 'android':
      return _stringList(target['packages']).join(', ');
    default:
      return _stringList(
        target['origins'],
      ).map((origin) => origin.replaceFirst('https://', '')).join(', ');
  }
}

/// Setup of a password manager that connects with saved settings (1Password,
/// KeePass, HashiCorp Vault). Bitwarden signs in with its own dialog.
Future<void> _showVaultSetupDialog(
  BuildContext context,
  NeoAgentController controller,
  String providerId,
) {
  final label =
      controller.officialIntegrations
          .where((item) => item.id == providerId)
          .firstOrNull
          ?.label ??
      providerId;
  return showDialog<void>(
    context: context,
    barrierDismissible: false,
    builder: (_) => _VaultSetupDialog(
      controller: controller,
      providerId: providerId,
      label: label,
    ),
  );
}

class _VaultSetupDialog extends StatefulWidget {
  const _VaultSetupDialog({
    required this.controller,
    required this.providerId,
    required this.label,
  });

  final NeoAgentController controller;
  final String providerId;
  final String label;

  @override
  State<_VaultSetupDialog> createState() => _VaultSetupDialogState();
}

class _VaultSetupDialogState extends State<_VaultSetupDialog> {
  Map<String, dynamic>? _config;
  final Map<String, TextEditingController> _text =
      <String, TextEditingController>{};

  /// Files picked for file settings: key → (name, base64 content).
  final Map<String, (String, String)> _files = <String, (String, String)>{};
  final Set<String> _revealed = <String>{};
  bool _busy = false;
  String _error = '';

  NeoAgentController get _controller => widget.controller;

  List<Map<String, dynamic>> get _fields => _jsonMaps(_config?['fields']);

  bool get _connected => _config?['hasConnectedAccount'] == true;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    for (final controller in _text.values) {
      controller.dispose();
    }
    super.dispose();
  }

  static List<Map<String, dynamic>> _jsonMaps(Object? value) => value is List
      ? value
            .whereType<Map>()
            .map((entry) => Map<String, dynamic>.from(entry))
            .toList()
      : const <Map<String, dynamic>>[];

  Future<void> _load() async {
    try {
      final config = await _controller.getOfficialIntegrationConfig(
        widget.providerId,
      );
      if (!mounted) return;
      setState(() {
        _config = config;
        for (final field in _fields) {
          final key = field['key'].toString();
          if (field['kind'] == 'file') continue;
          final controller = _text.putIfAbsent(
            key,
            () => TextEditingController(),
          );
          final secret = field['kind'] == 'secret';
          controller.text = secret
              ? ''
              : (field['value']?.toString() ?? '').ifEmpty(
                  field['default']?.toString() ?? '',
                );
        }
      });
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _config = <String, dynamic>{};
        _error = _controller.friendlyErrorMessage(error);
      });
    }
  }

  bool get _ready {
    if (_busy || _config == null) return false;
    for (final field in _fields) {
      if (field['required'] != true || field['set'] == true) continue;
      final key = field['key'].toString();
      final filled = field['kind'] == 'file'
          ? _files.containsKey(key)
          : (_text[key]?.text.trim().isNotEmpty ?? false);
      if (!filled) return false;
    }
    return true;
  }

  Future<void> _pick(String key) async {
    final picked = await FilePicker.platform.pickFiles(withData: true);
    final file = picked?.files.firstOrNull;
    final bytes = file?.bytes;
    if (file == null || bytes == null || !mounted) return;
    setState(() => _files[key] = (file.name, base64Encode(bytes)));
  }

  Future<void> _connect() async {
    setState(() {
      _busy = true;
      _error = '';
    });
    try {
      await _controller.saveVaultSettings(widget.providerId, <String, dynamic>{
        for (final entry in _text.entries) entry.key: entry.value.text.trim(),
        for (final entry in _files.entries) entry.key: entry.value.$2,
      });
      _files.clear();
      await _load();
    } catch (error) {
      if (mounted) {
        setState(() => _error = _controller.friendlyErrorMessage(error));
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _disconnect() async {
    setState(() {
      _busy = true;
      _error = '';
    });
    try {
      await _controller.clearOfficialIntegrationConfig(widget.providerId);
      if (mounted) Navigator.of(context).pop();
    } catch (error) {
      if (mounted) {
        setState(() {
          _error = _controller.friendlyErrorMessage(error);
          _busy = false;
        });
      }
    }
  }

  Widget _fieldInput(Map<String, dynamic> field) {
    final key = field['key'].toString();
    final label = _vaultFieldLabel(field);
    final saved = field['set'] == true;
    if (field['kind'] == 'file') {
      final picked = _files[key];
      return Row(
        children: <Widget>[
          OutlinedButton.icon(
            onPressed: _busy ? null : () => _pick(key),
            icon: const Icon(Icons.upload_file_rounded, size: 18),
            label: Text(label),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Text(
              picked?.$1 ?? (saved ? appStrings.fileSavedHint : ''),
              overflow: TextOverflow.ellipsis,
              style: TextStyle(color: _textSecondary, fontSize: 12.5),
            ),
          ),
        ],
      );
    }
    final secret = field['kind'] == 'secret';
    final hidden = secret && !_revealed.contains(key);
    return TextField(
      controller: _text[key],
      enabled: !_busy,
      obscureText: hidden,
      autocorrect: false,
      enableSuggestions: !secret,
      keyboardType: field['kind'] == 'url'
          ? TextInputType.url
          : TextInputType.visiblePassword,
      onChanged: (_) => setState(() {}),
      onSubmitted: (_) {
        if (_ready) _connect();
      },
      decoration: InputDecoration(
        labelText: label,
        helperText: secret && saved ? appStrings.secretSavedHint : null,
        prefixIcon: Icon(switch (field['kind']) {
          'url' => Icons.dns_outlined,
          'secret' => Icons.key_rounded,
          _ => Icons.folder_outlined,
        }),
        suffixIcon: secret
            ? IconButton(
                icon: Icon(
                  hidden
                      ? Icons.visibility_outlined
                      : Icons.visibility_off_outlined,
                ),
                onPressed: () => setState(
                  () => hidden ? _revealed.add(key) : _revealed.remove(key),
                ),
              )
            : null,
        border: const OutlineInputBorder(),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final config = _config;
    final account = config?['account']?.toString() ?? '';
    final connectionId = (config?['connectionId'] as num?)?.toInt();
    return _IntegrationDialog(
      icon: 'password',
      title: widget.label,
      subtitle: _vaultSetupHint(widget.providerId),
      width: 600,
      status: <_IntegrationSetupStatusItem>[
        _IntegrationSetupStatusItem(
          label: widget.label,
          status: _connected
              ? appStrings.connectedAs(account)
              : appStrings.notConnected,
          isConnected: _connected,
        ),
      ],
      error: _error,
      onClose: _busy ? null : () => Navigator.of(context).pop(),
      body: config == null
          ? const <Widget>[
              Padding(
                padding: EdgeInsets.all(24),
                child: Center(child: CircularProgressIndicator()),
              ),
            ]
          : <Widget>[
              _OAuthAppStep(
                number: 1,
                first: true,
                title: appStrings.connect,
                children: <Widget>[
                  for (final field in _fields) ...<Widget>[
                    _fieldInput(field),
                    const SizedBox(height: 12),
                  ],
                  Align(
                    alignment: Alignment.centerLeft,
                    child: FilledButton.icon(
                      onPressed: _ready ? _connect : null,
                      icon: const Icon(Icons.link_rounded, size: 18),
                      label: _IntegrationBusyLabel(
                        busy: _busy,
                        label: _connected
                            ? appStrings.save
                            : appStrings.connect,
                      ),
                    ),
                  ),
                ],
              ),
              if (_connected && connectionId != null)
                _OAuthAppStep(
                  number: 2,
                  title: appStrings.credentialBindings,
                  children: <Widget>[
                    _CredentialBindingsPanel(
                      controller: _controller,
                      source: widget.providerId,
                      connectionId: connectionId,
                    ),
                  ],
                ),
            ],
      leading: config?['configured'] == true
          ? _IntegrationDangerButton(
              label: appStrings.disconnect,
              onPressed: _busy ? null : _disconnect,
            )
          : null,
    );
  }
}

/// A password manager's bindings: what the agent may use, by name only, and
/// where. [connectionId] is null while the vault is locked or not connected.
class _CredentialBindingsPanel extends StatefulWidget {
  const _CredentialBindingsPanel({
    super.key,
    required this.controller,
    required this.source,
    required this.connectionId,
  });

  final NeoAgentController controller;
  final String source;
  final int? connectionId;

  @override
  State<_CredentialBindingsPanel> createState() =>
      _CredentialBindingsPanelState();
}

class _CredentialBindingsPanelState extends State<_CredentialBindingsPanel> {
  List<Map<String, dynamic>>? _bindings;
  String _error = '';
  final Set<String> _deleting = <String>{};

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final bindings = await widget.controller.fetchCredentialBindings(
        widget.source,
      );
      if (mounted) {
        setState(() {
          _bindings = bindings;
          _error = '';
        });
      }
    } catch (error) {
      if (mounted) {
        setState(() {
          _bindings ??= const <Map<String, dynamic>>[];
          _error = widget.controller.friendlyErrorMessage(error);
        });
      }
    }
  }

  Future<void> _delete(String id) async {
    setState(() => _deleting.add(id));
    try {
      await widget.controller.deleteCredentialBinding(id);
      await _load();
    } catch (error) {
      if (mounted) {
        setState(() => _error = widget.controller.friendlyErrorMessage(error));
      }
    } finally {
      if (mounted) setState(() => _deleting.remove(id));
    }
  }

  Future<void> _add() async {
    final connectionId = widget.connectionId;
    if (connectionId == null) return;
    final created = await showDialog<bool>(
      context: context,
      barrierDismissible: false,
      builder: (_) => _CredentialBindingDialog(
        controller: widget.controller,
        source: widget.source,
        connectionId: connectionId,
      ),
    );
    if (created == true) await _load();
  }

  @override
  Widget build(BuildContext context) {
    final bindings = _bindings;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        Text(
          appStrings.bindingsExplainer,
          style: TextStyle(color: _textSecondary, fontSize: 12.5),
        ),
        const SizedBox(height: 10),
        if (_error.isNotEmpty) ...<Widget>[
          InlineNotice(tone: NoticeTone.danger, message: _error),
          const SizedBox(height: 8),
        ],
        if (bindings == null)
          const Padding(
            padding: EdgeInsets.all(12),
            child: Center(child: CircularProgressIndicator()),
          )
        else if (bindings.isEmpty)
          _RowSurface(
            child: Text(
              appStrings.noBindingsYet,
              style: TextStyle(color: _textSecondary),
            ),
          )
        else
          for (final binding in bindings)
            Padding(
              padding: const EdgeInsets.only(bottom: 8),
              child: _RowSurface(
                child: Row(
                  children: <Widget>[
                    Icon(
                      _usageIcon(binding['usageType']),
                      size: 20,
                      color: _textSecondary,
                    ),
                    const SizedBox(width: 12),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: <Widget>[
                          Text(
                            binding['alias']?.toString() ?? '',
                            style: const TextStyle(fontWeight: FontWeight.w600),
                          ),
                          Text(
                            <String>[
                              _usageLabel(binding['usageType']),
                              _bindingTargetSummary(binding),
                            ].where((part) => part.isNotEmpty).join(' · '),
                            maxLines: 2,
                            overflow: TextOverflow.ellipsis,
                            style: TextStyle(
                              color: _textSecondary,
                              fontSize: 12.5,
                            ),
                          ),
                        ],
                      ),
                    ),
                    IconButton(
                      tooltip: appStrings.deleteBinding,
                      icon: Icon(Icons.delete_outline_rounded, color: _danger),
                      onPressed: _deleting.contains(binding['id'].toString())
                          ? null
                          : () => _delete(binding['id'].toString()),
                    ),
                  ],
                ),
              ),
            ),
        const SizedBox(height: 4),
        Align(
          alignment: Alignment.centerLeft,
          child: OutlinedButton.icon(
            onPressed: widget.connectionId == null ? null : _add,
            icon: const Icon(Icons.add_rounded, size: 18),
            label: Text(appStrings.addBinding),
          ),
        ),
      ],
    );
  }
}

/// Adds a binding: pick a vault item, how the agent may use it, and where.
class _CredentialBindingDialog extends StatefulWidget {
  const _CredentialBindingDialog({
    required this.controller,
    required this.source,
    required this.connectionId,
  });

  final NeoAgentController controller;
  final String source;
  final int connectionId;

  @override
  State<_CredentialBindingDialog> createState() =>
      _CredentialBindingDialogState();
}

class _CredentialBindingDialogState extends State<_CredentialBindingDialog> {
  static const List<String> _usages = <String>[
    'browser',
    'http',
    'env',
    'android',
  ];

  List<Map<String, dynamic>>? _items;
  Map<String, dynamic>? _item;
  bool _loadingItem = false;
  String _usage = 'browser';
  String _authType = 'bearer';
  String _secretField = 'login.password';
  String _computer = '';
  bool _saving = false;
  String _error = '';
  final TextEditingController _alias = TextEditingController();
  final TextEditingController _origin = TextEditingController();
  final TextEditingController _path = TextEditingController(text: '/');
  final TextEditingController _header = TextEditingController(
    text: 'X-API-Key',
  );
  final TextEditingController _variable = TextEditingController(
    text: 'API_TOKEN',
  );
  final TextEditingController _packages = TextEditingController();

  NeoAgentController get _controller => widget.controller;

  @override
  void initState() {
    super.initState();
    for (final field in <TextEditingController>[
      _origin,
      _variable,
      _packages,
    ]) {
      field.addListener(() => setState(() {}));
    }
    _loadItems();
  }

  @override
  void dispose() {
    for (final field in <TextEditingController>[
      _alias,
      _origin,
      _path,
      _header,
      _variable,
      _packages,
    ]) {
      field.dispose();
    }
    super.dispose();
  }

  Future<void> _loadItems() async {
    try {
      final items = await _controller.fetchVaultItems(widget.source);
      items.sort(
        (a, b) => (a['name']?.toString() ?? '').toLowerCase().compareTo(
          (b['name']?.toString() ?? '').toLowerCase(),
        ),
      );
      if (mounted) setState(() => _items = items);
    } catch (error) {
      if (mounted) {
        setState(() {
          _items = const <Map<String, dynamic>>[];
          _error = _controller.friendlyErrorMessage(error);
        });
      }
    }
  }

  Future<void> _select(String? id) async {
    final item = _items?.where((entry) => entry['id'] == id).firstOrNull;
    if (item == null) return;
    setState(() {
      _item = item;
      _error = '';
      final origins = _stringList(item['origins']);
      if (origins.isNotEmpty) _origin.text = origins.first;
    });
    if (item['partial'] != true) return;
    setState(() => _loadingItem = true);
    try {
      final full = await _controller.fetchVaultItem(
        widget.source,
        item['id'].toString(),
      );
      if (!mounted || _item?['id'] != item['id']) return;
      setState(() {
        _item = <String, dynamic>{...item, ...full};
        final origins = _stringList(full['origins']);
        if (origins.isNotEmpty && _origin.text.trim().isEmpty) {
          _origin.text = origins.first;
        }
      });
    } catch (error) {
      if (mounted) {
        setState(() => _error = _controller.friendlyErrorMessage(error));
      }
    } finally {
      if (mounted) setState(() => _loadingItem = false);
    }
  }

  List<(String, String)> get _secretOptions {
    final item = _item;
    final options = <(String, String)>[
      if (item == null || item['hasPassword'] == true)
        ('login.password', appStrings.loginPassword),
      if (_usage == 'env' &&
          (item?['usernameMasked']?.toString() ?? '').isNotEmpty)
        ('login.username', appStrings.username),
    ];
    for (final field in _jsonMapsOf(item?['fields'])) {
      final id = field['id']?.toString() ?? '';
      final name = field['name']?.toString() ?? '';
      options.add((
        id.isNotEmpty ? id : name,
        name.ifEmpty(appStrings.customField),
      ));
    }
    if (options.isEmpty) {
      options.add(('login.password', appStrings.loginPassword));
    }
    return options;
  }

  static List<Map<String, dynamic>> _jsonMapsOf(Object? value) => value is List
      ? value
            .whereType<Map>()
            .map((entry) => Map<String, dynamic>.from(entry))
            .toList()
      : const <Map<String, dynamic>>[];

  List<String> get _packageList => _packages.text
      .split(',')
      .map((name) => name.trim())
      .where((name) => name.isNotEmpty)
      .toList();

  bool get _ready {
    if (_saving || _loadingItem || _item == null) return false;
    return switch (_usage) {
      'env' => _variable.text.trim().isNotEmpty,
      'android' => _packageList.isNotEmpty,
      _ => _origin.text.trim().isNotEmpty,
    };
  }

  Future<void> _save() async {
    final item = _item!;
    final secretField = _secretOptions.any((entry) => entry.$1 == _secretField)
        ? _secretField
        : _secretOptions.first.$1;
    setState(() {
      _saving = true;
      _error = '';
    });
    try {
      await _controller.createCredentialBinding(
        widget.source,
        <String, dynamic>{
          'connectionId': widget.connectionId,
          'alias': _alias.text.trim().ifEmpty(item['name']?.toString() ?? ''),
          'usageType': _usage,
          'itemId': item['id'],
          if (_usage == 'browser') 'origins': <String>[_origin.text.trim()],
          if (_usage == 'http') ...<String, dynamic>{
            'origin': _origin.text.trim(),
            'pathPrefix': _path.text.trim().ifEmpty('/'),
            'methods': const <String>['GET', 'POST', 'PUT', 'PATCH', 'DELETE'],
            'authType': _authType,
            'secretField': secretField,
            if (_authType == 'basic') 'usernameField': 'login.username',
            if (_authType == 'header') 'headerName': _header.text.trim(),
          },
          if (_usage == 'env') ...<String, dynamic>{
            'variables': <String, String>{_variable.text.trim(): secretField},
            'computers': <String>[if (_computer.isNotEmpty) _computer],
          },
          if (_usage == 'android') 'packages': _packageList,
        },
      );
      if (mounted) Navigator.of(context).pop(true);
    } catch (error) {
      if (mounted) {
        setState(() {
          _error = _controller.errorMessage ?? appStrings.couldNotCreateBinding;
          _saving = false;
        });
      }
    }
  }

  Widget _gap() => const SizedBox(height: 12);

  InputDecoration _decoration(String label, {String? hint, String? helper}) =>
      InputDecoration(
        labelText: label,
        hintText: hint,
        helperText: helper,
        border: const OutlineInputBorder(),
      );

  Widget _secretPicker() {
    final options = _secretOptions;
    final value = options.any((entry) => entry.$1 == _secretField)
        ? _secretField
        : options.first.$1;
    return DropdownButtonFormField<String>(
      key: ValueKey<String>('secret:${_item?['id']}:$_usage'),
      initialValue: value,
      decoration: _decoration(appStrings.secretField),
      items: <DropdownMenuItem<String>>[
        for (final entry in options)
          DropdownMenuItem<String>(value: entry.$1, child: Text(entry.$2)),
      ],
      onChanged: _saving
          ? null
          : (next) => setState(() => _secretField = next ?? _secretField),
    );
  }

  List<Widget> _targetFields() => switch (_usage) {
    'env' => <Widget>[
      TextField(
        controller: _variable,
        style: const TextStyle(fontFamily: 'monospace'),
        decoration: _decoration(appStrings.environmentVariableName),
      ),
      _gap(),
      _secretPicker(),
      _gap(),
      DropdownButtonFormField<String>(
        initialValue: _computer,
        decoration: _decoration(appStrings.allowedComputer),
        items: <DropdownMenuItem<String>>[
          DropdownMenuItem(value: '', child: Text(appStrings.anyComputer)),
          DropdownMenuItem(
            value: 'cloud',
            child: Text(appStrings.cloudComputer),
          ),
          DropdownMenuItem(
            value: 'daytona',
            child: Text(appStrings.daytonaSandbox),
          ),
          DropdownMenuItem(
            value: 'local',
            child: Text(appStrings.pairedDevices),
          ),
        ],
        onChanged: _saving
            ? null
            : (next) => setState(() => _computer = next ?? ''),
      ),
    ],
    'android' => <Widget>[
      TextField(
        controller: _packages,
        autocorrect: false,
        decoration: _decoration(
          appStrings.packageName,
          hint: 'com.example.app',
          helper: appStrings.separateWithCommas,
        ),
      ),
    ],
    _ => <Widget>[
      TextField(
        controller: _origin,
        keyboardType: TextInputType.url,
        autocorrect: false,
        decoration: _decoration(
          _usage == 'browser'
              ? appStrings.allowedHttpsOrigin
              : appStrings.apiHttpsOrigin,
          hint: 'https://example.com',
        ),
      ),
      if (_usage == 'http') ...<Widget>[
        _gap(),
        TextField(
          controller: _path,
          decoration: _decoration(appStrings.allowedPathPrefix),
        ),
        _gap(),
        DropdownButtonFormField<String>(
          initialValue: _authType,
          decoration: _decoration(appStrings.authentication),
          items: <DropdownMenuItem<String>>[
            DropdownMenuItem(
              value: 'bearer',
              child: Text(appStrings.bearerToken),
            ),
            DropdownMenuItem(
              value: 'basic',
              child: Text(appStrings.basicAuthentication),
            ),
            DropdownMenuItem(
              value: 'header',
              child: Text(appStrings.customHeader),
            ),
          ],
          onChanged: _saving
              ? null
              : (next) => setState(() => _authType = next ?? _authType),
        ),
        _gap(),
        _secretPicker(),
        if (_authType == 'header') ...<Widget>[
          _gap(),
          TextField(
            controller: _header,
            decoration: _decoration(appStrings.headerName),
          ),
        ],
      ],
    ],
  };

  @override
  Widget build(BuildContext context) {
    final items = _items;
    return _IntegrationDialog(
      icon: 'password',
      title: appStrings.addCredentialBinding,
      subtitle: appStrings.bindingsExplainer,
      error: _error,
      onClose: _saving ? null : () => Navigator.of(context).pop(false),
      body: items == null
          ? const <Widget>[
              Padding(
                padding: EdgeInsets.all(24),
                child: Center(child: CircularProgressIndicator()),
              ),
            ]
          : items.isEmpty
          ? <Widget>[
              _RowSurface(
                child: Text(
                  appStrings.vaultIsEmpty,
                  style: TextStyle(color: _textSecondary),
                ),
              ),
            ]
          : <Widget>[
              DropdownMenu<String>(
                expandedInsets: EdgeInsets.zero,
                enableFilter: true,
                requestFocusOnTap: true,
                enabled: !_saving,
                label: Text(appStrings.searchVaultItems),
                leadingIcon: const Icon(Icons.search_rounded),
                menuHeight: 320,
                onSelected: _select,
                dropdownMenuEntries: <DropdownMenuEntry<String>>[
                  for (final item in items)
                    DropdownMenuEntry<String>(
                      value: item['id'].toString(),
                      label: (item['name']?.toString() ?? '').ifEmpty(
                        item['id'].toString(),
                      ),
                    ),
                ],
              ),
              if (_loadingItem) const LinearProgressIndicator(minHeight: 2),
              _gap(),
              TextField(
                controller: _alias,
                decoration: _decoration(
                  appStrings.agentVisibleName,
                  hint: _item?['name']?.toString() ?? appStrings.workAccount,
                ),
              ),
              const SizedBox(height: 16),
              Text(
                appStrings.useFor,
                style: const TextStyle(fontWeight: FontWeight.w600),
              ),
              const SizedBox(height: 8),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: <Widget>[
                  for (final usage in _usages)
                    ChoiceChip(
                      avatar: Icon(_usageIcon(usage), size: 18),
                      label: Text(_usageLabel(usage)),
                      selected: _usage == usage,
                      onSelected: _saving
                          ? null
                          : (_) => setState(() => _usage = usage),
                    ),
                ],
              ),
              const SizedBox(height: 6),
              Text(
                _usageHint(_usage),
                style: TextStyle(color: _textSecondary, fontSize: 12.5),
              ),
              const SizedBox(height: 16),
              ..._targetFields(),
            ],
      actions: <Widget>[
        FilledButton(
          onPressed: _ready ? _save : null,
          child: _IntegrationBusyLabel(
            busy: _saving,
            label: appStrings.addBinding,
          ),
        ),
      ],
    );
  }
}
