part of 'main.dart';

/// Self-service "bring your own key" settings: lets a user store their own
/// per-provider API keys, or a custom OpenAI-compatible endpoint, instead of
/// relying on the shared server keys. Keys are encrypted server-side and are
/// never shown again once saved -- only a "configured" state is displayed.
/// Runs one provider sign-in through to the end and reports how it went. A
/// cancelled attempt ([isActive] false) ends quietly.
Future<void> _runProviderSignIn(
  BuildContext context,
  NeoAgentController controller, {
  required String providerId,
  required String providerLabel,
  required bool Function() isActive,
}) async {
  try {
    final signIn = await controller.startProviderSignIn(providerId);
    if (!context.mounted || !isActive()) return;
    if (signIn.needsCode) {
      final completed = await showDialog<bool>(
        context: context,
        builder: (_) => _ProviderSignInCodeDialog(
          controller: controller,
          signIn: signIn,
          providerLabel: providerLabel,
        ),
      );
      if (completed != true) return;
    } else {
      await controller.waitForProviderSignIn(signIn, isActive: isActive);
    }
    if (!context.mounted || !isActive()) return;
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(content: Text(appStrings.signedInWithArg1(providerLabel))),
    );
  } catch (error) {
    if (!context.mounted || !isActive()) return;
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content: Text(
          appStrings.signInFailedArg1(controller.friendlyErrorMessage(error)),
        ),
      ),
    );
  }
}

/// The quickest way to a working model, on its own: one button for the first
/// provider that signs in without a key. Empty when none does.
class ProviderSignInCard extends StatefulWidget {
  const ProviderSignInCard({super.key, required this.controller});

  final NeoAgentController controller;

  @override
  State<ProviderSignInCard> createState() => _ProviderSignInCardState();
}

class _ProviderSignInCardState extends State<ProviderSignInCard> {
  bool _waiting = false;
  int _attempt = 0;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) widget.controller.refreshByokProviders();
    });
  }

  Future<void> _signIn(String id, String label) async {
    final attempt = ++_attempt;
    setState(() => _waiting = true);
    await _runProviderSignIn(
      context,
      widget.controller,
      providerId: id,
      providerLabel: label,
      isActive: () => mounted && attempt == _attempt,
    );
    if (mounted && attempt == _attempt) setState(() => _waiting = false);
  }

  void _cancel() {
    setState(() {
      _attempt++;
      _waiting = false;
    });
  }

  @override
  Widget build(BuildContext context) {
    Map<String, dynamic>? provider;
    for (final candidate in widget.controller.byokProviders) {
      if (candidate['signInAvailable'] == true &&
          candidate['configured'] != true) {
        provider = candidate;
        break;
      }
    }
    if (provider == null) return const SizedBox.shrink();
    final id = provider['id']?.toString() ?? '';
    final label = provider['label']?.toString() ?? '';
    return Container(
      padding: const EdgeInsets.all(20),
      decoration: BoxDecoration(
        color: _bgCard,
        borderRadius: BorderRadius.circular(22),
        border: Border.all(color: _border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Text(
            label,
            style: TextStyle(
              color: _textPrimary,
              fontSize: 18,
              fontWeight: FontWeight.w700,
              letterSpacing: -0.2,
            ),
          ),
          const SizedBox(height: 6),
          Text(
            _waiting
                ? appStrings.waitingForArg1FinishInYourBrowser(label)
                : appStrings.onboardingModelSignInHint(label),
            style: TextStyle(color: _textSecondary, fontSize: 13.5, height: 1.45),
          ),
          const SizedBox(height: 16),
          if (_waiting)
            Row(
              children: <Widget>[
                const SizedBox.square(
                  dimension: 16,
                  child: CircularProgressIndicator(strokeWidth: 2),
                ),
                const Spacer(),
                TextButton(onPressed: _cancel, child: Text(appStrings.cancel)),
              ],
            )
          else
            FilledButton.icon(
              style: FilledButton.styleFrom(
                minimumSize: const Size.fromHeight(46),
                shape: RoundedRectangleBorder(
                  borderRadius: BorderRadius.circular(13),
                ),
              ),
              onPressed: () => _signIn(id, label),
              icon: AuthProviderIcon(provider: id),
              label: Text(appStrings.signInWithArg1(label)),
            ),
        ],
      ),
    );
  }
}

class ByokSettingsCard extends StatefulWidget {
  const ByokSettingsCard({
    super.key,
    required this.controller,
    this.showSignIn = true,
  });

  final NeoAgentController controller;

  /// Off when [ProviderSignInCard] already offers it on the same screen.
  final bool showSignIn;

  @override
  State<ByokSettingsCard> createState() => _ByokSettingsCardState();
}

class _ByokSettingsCardState extends State<ByokSettingsCard> {
  bool _loadedOnce = false;
  String? _signingInProviderId;

  /// Bumped by every start and cancel, so a cancelled sign-in that is still
  /// polling can never touch a newer one.
  int _signInAttempt = 0;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _load());
  }

  Future<void> _load() async {
    await widget.controller.refreshByokProviders();
    if (mounted) setState(() => _loadedOnce = true);
  }

  Future<void> _signIn(String providerId, String providerLabel) async {
    final attempt = ++_signInAttempt;
    bool isCurrent() => attempt == _signInAttempt;
    setState(() => _signingInProviderId = providerId);
    await _runProviderSignIn(
      context,
      widget.controller,
      providerId: providerId,
      providerLabel: providerLabel,
      isActive: () => mounted && isCurrent(),
    );
    if (mounted && isCurrent()) setState(() => _signingInProviderId = null);
  }

  void _cancelSignIn() {
    setState(() {
      _signInAttempt++;
      _signingInProviderId = null;
    });
  }

  @override
  Widget build(BuildContext context) {
    final controller = widget.controller;
    final providers = controller.byokProviders;
    return _SettingsGroup(
      anchor: 'apiKeys',
      title: appStrings.bringYourOwnKey2,
      description: appStrings.settingsApiKeysDescription,
      trailing: IconButton(
        tooltip: appStrings.refresh,
        onPressed: controller.isLoadingByokProviders ? null : _load,
        icon: controller.isLoadingByokProviders
            ? const SizedBox.square(
                dimension: 18,
                child: CircularProgressIndicator(strokeWidth: 2),
              )
            : Icon(Icons.refresh_rounded),
      ),
      children: <Widget>[
        NeoRouterConnectCard(controller: controller, scope: 'user'),
        if (!_loadedOnce && controller.isLoadingByokProviders)
          const _SettingsBlock(
            child: Center(child: CircularProgressIndicator()),
          )
        else if (providers.isEmpty)
          _SettingsBlock(
            child: Text(
              appStrings.noProvidersAreAvailableToConfigure,
              style: TextStyle(color: _textSecondary),
            ),
          )
        else ...<Widget>[
          for (final provider in providers)
            if (widget.showSignIn &&
                provider['signInAvailable'] == true &&
                provider['configured'] != true)
              _ProviderSignInRow(
                providerId: provider['id']?.toString() ?? '',
                providerLabel: provider['label']?.toString() ?? '',
                waiting: _signingInProviderId == provider['id'],
                enabled: _signingInProviderId == null,
                onSignIn: () => _signIn(
                  provider['id']?.toString() ?? '',
                  provider['label']?.toString() ?? '',
                ),
                onCancel: _cancelSignIn,
              ),
          for (final provider in providers)
            _ByokProviderRow(controller: controller, provider: provider),
        ],
      ],
    );
  }
}

/// "Sign in with OpenRouter" and similar: adds a provider without copying a key.
class _ProviderSignInRow extends StatelessWidget {
  const _ProviderSignInRow({
    required this.providerId,
    required this.providerLabel,
    required this.waiting,
    required this.enabled,
    required this.onSignIn,
    required this.onCancel,
  });

  final String providerLabel;
  final String providerId;
  final bool waiting;
  final bool enabled;
  final VoidCallback onSignIn;
  final VoidCallback onCancel;

  @override
  Widget build(BuildContext context) {
    return _SettingsRow(
      label: appStrings.signInWithArg1(providerLabel),
      description: waiting
          ? appStrings.waitingForArg1FinishInYourBrowser(providerLabel)
          : appStrings.approveNeoagentInYourArg1Account(providerLabel),
      control: waiting
          ? Row(
              mainAxisSize: MainAxisSize.min,
              children: <Widget>[
                const SizedBox.square(
                  dimension: 16,
                  child: CircularProgressIndicator(strokeWidth: 2),
                ),
                const SizedBox(width: 8),
                TextButton(onPressed: onCancel, child: Text(appStrings.cancel)),
              ],
            )
          : FilledButton.icon(
              onPressed: enabled ? onSignIn : null,
              icon: AuthProviderIcon(provider: providerId),
              label: Text(appStrings.signInWithArg1(providerLabel)),
            ),
    );
  }
}

/// Paste flow for servers the provider can't redirect back to (plain http on
/// a LAN address): the provider shows a one-time code instead.
class _ProviderSignInCodeDialog extends StatefulWidget {
  const _ProviderSignInCodeDialog({
    required this.controller,
    required this.signIn,
    required this.providerLabel,
  });

  final NeoAgentController controller;
  final ProviderSignIn signIn;
  final String providerLabel;

  @override
  State<_ProviderSignInCodeDialog> createState() =>
      _ProviderSignInCodeDialogState();
}

class _ProviderSignInCodeDialogState extends State<_ProviderSignInCodeDialog> {
  final TextEditingController _codeController = TextEditingController();
  bool _submitting = false;
  String? _errorMessage;

  @override
  void dispose() {
    _codeController.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    final code = _codeController.text.trim();
    if (code.isEmpty) return;
    setState(() {
      _submitting = true;
      _errorMessage = null;
    });
    try {
      await widget.controller.completeProviderSignIn(widget.signIn, code);
      if (mounted) Navigator.of(context).pop(true);
    } catch (error) {
      if (!mounted) return;
      setState(
        () => _errorMessage = widget.controller.friendlyErrorMessage(error),
      );
    } finally {
      if (mounted) setState(() => _submitting = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: Text(appStrings.pasteTheArg1Code(widget.providerLabel)),
      content: SizedBox(
        width: 420,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Text(
              appStrings.arg1ShowedAOneTimeCode(widget.providerLabel),
              style: TextStyle(color: _textSecondary, height: 1.4),
            ),
            const SizedBox(height: 16),
            TextField(
              controller: _codeController,
              autofocus: true,
              autocorrect: false,
              enabled: !_submitting,
              decoration: InputDecoration(labelText: appStrings.signInCode),
              onSubmitted: (_) => _submit(),
            ),
            if (_errorMessage != null) ...<Widget>[
              const SizedBox(height: 8),
              Text(_errorMessage!, style: TextStyle(color: _danger)),
            ],
          ],
        ),
      ),
      actions: <Widget>[
        TextButton(
          onPressed: _submitting
              ? null
              : () => Navigator.of(context).pop(false),
          child: Text(appStrings.cancel),
        ),
        FilledButton(
          onPressed: _submitting ? null : _submit,
          child: _submitting
              ? const SizedBox.square(
                  dimension: 16,
                  child: CircularProgressIndicator(
                    strokeWidth: 2,
                    color: Colors.white,
                  ),
                )
              : Text(appStrings.continue2),
        ),
      ],
    );
  }
}

class _ByokProviderRow extends StatelessWidget {
  const _ByokProviderRow({required this.controller, required this.provider});

  final NeoAgentController controller;
  final Map<String, dynamic> provider;

  @override
  Widget build(BuildContext context) {
    final id = provider['id']?.toString() ?? '';
    final label = provider['label']?.toString() ?? id;
    final description = provider['description']?.toString() ?? '';
    final configured = provider['configured'] == true;
    final isCustomEndpoint = provider['isCustomEndpoint'] == true;
    final supportsApiKey = provider['supportsApiKey'] == true;
    // A provider with no API key concept (e.g. Ollama) is only ever "yours"
    // by pointing it at a custom address -- same connect-a-URL flow as a
    // custom OpenAI-compatible endpoint.
    final isUrlOnly = isCustomEndpoint || !supportsApiKey;
    final customLabel = provider['customLabel']?.toString() ?? '';
    final baseUrl = provider['baseUrl']?.toString() ?? '';

    final title = isUrlOnly && customLabel.isNotEmpty ? customLabel : label;
    return _SettingsRow(
      label: title,
      description: configured && isUrlOnly && baseUrl.isNotEmpty
          ? baseUrl
          : description.isEmpty
          ? null
          : description,
      control: Wrap(
        spacing: 8,
        runSpacing: 8,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: <Widget>[
          _StatusPill(
            label: configured ? 'Using your key' : appStrings.notSetUp,
            color: configured ? _success : _textMuted,
          ),
          OutlinedButton(
            onPressed: () => _openEditDialog(context),
            child: Text(
              configured
                  ? 'Update'
                  : (isUrlOnly ? 'Connect endpoint' : appStrings.addKey),
            ),
          ),
          if (configured)
            IconButton(
              tooltip: appStrings.remove,
              onPressed: () => _confirmRemove(context),
              icon: Icon(Icons.delete_outline, size: 18),
            ),
        ],
      ),
    );
  }

  Future<void> _openEditDialog(BuildContext context) async {
    final providerId = provider['id']?.toString() ?? '';
    final providerLabel = provider['label']?.toString() ?? providerId;
    final supportsApiKey = provider['supportsApiKey'] == true;
    final isCustom = provider['isCustomEndpoint'] == true || !supportsApiKey;
    await showDialog<void>(
      context: context,
      builder: (dialogContext) => _ByokEditDialog(
        controller: controller,
        providerId: providerId,
        providerLabel: providerLabel,
        isCustomEndpoint: isCustom,
        supportsApiKey: supportsApiKey,
        requiresBaseUrl: provider['requiresBaseUrl'] == true,
        supportsBaseUrl: provider['supportsBaseUrl'] == true,
        defaultBaseUrl: provider['defaultBaseUrl']?.toString() ?? '',
        initialBaseUrl: provider['baseUrl']?.toString() ?? '',
        initialLabel: provider['customLabel']?.toString() ?? '',
        initialApiMode: provider['apiMode']?.toString() ?? 'auto',
        initialContextWindow: (provider['contextWindow'] as num?)?.toInt() ?? 0,
      ),
    );
  }

  Future<void> _confirmRemove(BuildContext context) async {
    final providerId = provider['id']?.toString() ?? '';
    final providerLabel = provider['label']?.toString() ?? providerId;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(appStrings.removeArg1Key(providerLabel)),
        content: Text(appStrings.runsWillFallBackToThe(providerLabel)),
        actions: <Widget>[
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: Text(appStrings.cancel),
          ),
          FilledButton(
            onPressed: () => Navigator.of(dialogContext).pop(true),
            style: FilledButton.styleFrom(backgroundColor: _danger),
            child: Text(appStrings.remove),
          ),
        ],
      ),
    );
    if (confirmed != true) return;
    try {
      await controller.clearByokProvider(providerId);
      if (context.mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(appStrings.arg1KeyRemoved(providerLabel))),
        );
      }
    } catch (e) {
      if (context.mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text(
              appStrings.couldNotRemoveKeyArg1(
                controller.friendlyErrorMessage(e),
              ),
            ),
          ),
        );
      }
    }
  }
}

class _ByokEditDialog extends StatefulWidget {
  const _ByokEditDialog({
    required this.controller,
    required this.providerId,
    required this.providerLabel,
    required this.isCustomEndpoint,
    required this.supportsApiKey,
    required this.requiresBaseUrl,
    required this.supportsBaseUrl,
    required this.defaultBaseUrl,
    required this.initialBaseUrl,
    required this.initialLabel,
    this.initialApiMode = 'auto',
    this.initialContextWindow = 0,
  });

  final NeoAgentController controller;
  final String providerId;
  final String providerLabel;
  final bool isCustomEndpoint;
  final bool supportsApiKey;
  final bool requiresBaseUrl;
  final bool supportsBaseUrl;
  final String defaultBaseUrl;
  final String initialBaseUrl;
  final String initialLabel;
  final String initialApiMode;
  final int initialContextWindow;

  @override
  State<_ByokEditDialog> createState() => _ByokEditDialogState();
}

class _ByokEditDialogState extends State<_ByokEditDialog> {
  late final TextEditingController _apiKeyController;
  late final TextEditingController _baseUrlController;
  late final TextEditingController _labelController;
  late final TextEditingController _contextWindowController;
  late String _apiMode = widget.initialApiMode;
  bool _obscureKey = true;
  bool _saving = false;
  bool _testing = false;
  String? _testMessage;
  bool? _testOk;
  String? _errorMessage;
  EndpointTestResult? _endpointTest;
  bool _useForNewChats = false;
  String? _chatModel;

  /// The API type, the model list and the context window only apply to the
  /// custom endpoint.
  bool get _endpointOptions => widget.providerId == customEndpointProviderId;

  /// The mode to store: auto stores what the last test detected.
  String get _resolvedApiMode => _apiMode == 'auto'
      ? (_endpointTest?.ok == true ? _endpointTest?.apiMode : null) ?? 'auto'
      : _apiMode;

  @override
  void initState() {
    super.initState();
    _apiKeyController = TextEditingController();
    _baseUrlController = TextEditingController(
      text: widget.initialBaseUrl.isNotEmpty
          ? widget.initialBaseUrl
          : widget.defaultBaseUrl,
    );
    _labelController = TextEditingController(text: widget.initialLabel);
    _contextWindowController = TextEditingController(
      text: widget.initialContextWindow > 0
          ? '${widget.initialContextWindow}'
          : '',
    );
  }

  @override
  void dispose() {
    _apiKeyController.dispose();
    _baseUrlController.dispose();
    _labelController.dispose();
    _contextWindowController.dispose();
    super.dispose();
  }

  Future<void> _test() async {
    final apiKey = _apiKeyController.text.trim();
    if (widget.supportsApiKey && apiKey.isEmpty) {
      setState(() {
        _testOk = false;
        _testMessage = appStrings.enterAnApiKeyFirst;
      });
      return;
    }
    setState(() {
      _testing = true;
      _testMessage = null;
      _testOk = null;
      _endpointTest = null;
    });
    try {
      final result = await widget.controller.testByokProvider(
        widget.providerId,
        apiKey: widget.supportsApiKey ? apiKey : null,
        baseUrl: widget.supportsBaseUrl ? _baseUrlController.text.trim() : null,
        apiMode: _endpointOptions ? _apiMode : null,
      );
      if (!mounted) return;
      final endpoint = EndpointTestResult.fromJson(result);
      setState(() {
        _testOk = endpoint.ok;
        _testMessage = endpoint.message.isNotEmpty
            ? endpoint.summary(detected: _apiMode == 'auto')
            : (endpoint.ok
                  ? appStrings.connectionLooksGood
                  : appStrings.couldNotConnect);
        if (_endpointOptions) {
          _endpointTest = endpoint;
          if (!endpoint.models.contains(_chatModel)) {
            _chatModel = endpoint.models.isEmpty ? null : endpoint.models.first;
          }
          if (_chatModel == null) _useForNewChats = false;
        }
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _testOk = false;
        _testMessage = widget.controller.friendlyErrorMessage(e);
      });
    } finally {
      if (mounted) setState(() => _testing = false);
    }
  }

  Future<void> _save() async {
    final apiKey = _apiKeyController.text.trim();
    if (widget.supportsApiKey && apiKey.isEmpty) {
      setState(() => _errorMessage = appStrings.anApiKeyIsRequired);
      return;
    }
    final baseUrl = _baseUrlController.text.trim();
    final baseUrlRequired = widget.requiresBaseUrl || !widget.supportsApiKey;
    if (baseUrlRequired && baseUrl.isEmpty) {
      setState(() => _errorMessage = appStrings.aBaseUrlIsRequiredFor);
      return;
    }
    setState(() {
      _saving = true;
      _errorMessage = null;
    });
    try {
      await widget.controller.saveByokProvider(
        widget.providerId,
        apiKey: widget.supportsApiKey ? apiKey : '',
        baseUrl: widget.supportsBaseUrl ? baseUrl : null,
        label: widget.isCustomEndpoint ? _labelController.text.trim() : null,
        apiMode: _endpointOptions ? _resolvedApiMode : null,
        contextWindow: _endpointOptions
            ? EndpointContextWindowField.parse(_contextWindowController.text)
            : null,
      );
      if (_endpointOptions && _useForNewChats && _chatModel != null) {
        await widget.controller.saveSettingsPayload(<String, dynamic>{
          'default_chat_model': '$customEndpointProviderId::$_chatModel',
        });
      }
      if (mounted) Navigator.of(context).pop();
    } catch (e) {
      if (mounted) {
        setState(
          () => _errorMessage = widget.controller.friendlyErrorMessage(e),
        );
      }
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final busy = _saving || _testing;
    final baseUrlRequired = widget.requiresBaseUrl || !widget.supportsApiKey;
    return AlertDialog(
      title: Text(
        widget.isCustomEndpoint
            ? appStrings.connectACustomEndpoint
            : appStrings.yourArg1Key(widget.providerLabel),
      ),
      content: SizedBox(
        width: 420,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Text(
              widget.isCustomEndpoint
                  ? appStrings.pointNeoagentAtAnyOpenaiCompatible +
                        appStrings.apiYourOwnServerASelf +
                        appStrings.hostedProvider
                  : appStrings.pasteYourArg1ApiKeyBelow(widget.providerLabel) +
                        appStrings.storedEncryptedAndOnlyUsedFor,
              style: TextStyle(color: _textSecondary, height: 1.4),
            ),
            const SizedBox(height: 16),
            if (widget.isCustomEndpoint) ...<Widget>[
              TextField(
                controller: _labelController,
                decoration: InputDecoration(
                  labelText: appStrings.nameOptional,
                  hintText: appStrings.eGMyLocalServer,
                ),
              ),
              const SizedBox(height: 12),
            ],
            if (widget.supportsBaseUrl) ...<Widget>[
              TextField(
                controller: _baseUrlController,
                decoration: InputDecoration(
                  labelText: baseUrlRequired
                      ? 'Base URL'
                      : appStrings.baseUrlOptional,
                  hintText: widget.defaultBaseUrl.isNotEmpty
                      ? widget.defaultBaseUrl
                      : 'https://api.example.com/v1',
                  helperText:
                      appStrings.mustBeReachableOnThePublic +
                      appStrings.privateNetworkAddressesArenTAllowed,
                  helperMaxLines: 2,
                ),
                keyboardType: TextInputType.url,
              ),
              const SizedBox(height: 12),
            ],
            if (_endpointOptions) ...<Widget>[
              EndpointApiModeField(
                value: _apiMode,
                onChanged: busy
                    ? null
                    : (mode) => setState(() {
                        _apiMode = mode;
                        _endpointTest = null;
                        _testMessage = null;
                        _useForNewChats = false;
                      }),
              ),
              const SizedBox(height: 12),
            ],
            if (widget.supportsApiKey) ...<Widget>[
              TextField(
                controller: _apiKeyController,
                obscureText: _obscureKey,
                autocorrect: false,
                decoration: InputDecoration(
                  labelText: appStrings.apiKey,
                  hintText: 'sk-...',
                  suffixIcon: IconButton(
                    icon: Icon(
                      _obscureKey
                          ? Icons.visibility_outlined
                          : Icons.visibility_off_outlined,
                    ),
                    onPressed: () => setState(() => _obscureKey = !_obscureKey),
                  ),
                ),
              ),
            ],
            const SizedBox(height: 6),
            Align(
              alignment: Alignment.centerLeft,
              child: TextButton.icon(
                onPressed: busy ? null : _test,
                icon: _testing
                    ? const SizedBox.square(
                        dimension: 14,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      )
                    : Icon(Icons.wifi_tethering_rounded, size: 16),
                label: Text(appStrings.testConnection),
              ),
            ),
            if (_testMessage != null)
              Text(
                _testMessage!,
                style: TextStyle(
                  color: _testOk == true ? _success : _danger,
                  fontSize: 12.5,
                ),
              ),
            if (_endpointOptions) ...<Widget>[
              if (_endpointTest?.ok == true &&
                  _endpointTest!.models.isNotEmpty) ...<Widget>[
                const SizedBox(height: 8),
                EndpointChatModelPicker(
                  models: _endpointTest!.models,
                  enabled: _useForNewChats,
                  model: _chatModel,
                  onEnabledChanged: (on) =>
                      setState(() => _useForNewChats = on),
                  onModelChanged: (id) => setState(() => _chatModel = id),
                ),
              ],
              Theme(
                data: Theme.of(
                  context,
                ).copyWith(dividerColor: Colors.transparent),
                child: ExpansionTile(
                  tilePadding: EdgeInsets.zero,
                  childrenPadding: const EdgeInsets.only(bottom: 8),
                  initiallyExpanded: widget.initialContextWindow > 0,
                  title: Text(
                    appStrings.endpointAdvanced,
                    style: Theme.of(context).textTheme.bodyMedium,
                  ),
                  children: <Widget>[
                    EndpointContextWindowField(
                      controller: _contextWindowController,
                    ),
                  ],
                ),
              ),
            ],
            if (_errorMessage != null) ...<Widget>[
              const SizedBox(height: 8),
              Text(_errorMessage!, style: TextStyle(color: _danger)),
            ],
            const SizedBox(height: 4),
            Text(
              appStrings.serverUsageLimitsDonTApply,
              style: TextStyle(
                color: _textMuted,
                fontSize: 11.5,
                fontStyle: FontStyle.italic,
              ),
            ),
          ],
        ),
      ),
      actions: <Widget>[
        TextButton(
          onPressed: busy ? null : () => Navigator.of(context).pop(),
          child: Text(appStrings.cancel),
        ),
        FilledButton(
          onPressed: busy ? null : _save,
          child: _saving
              ? const SizedBox.square(
                  dimension: 16,
                  child: CircularProgressIndicator(
                    strokeWidth: 2,
                    color: Colors.white,
                  ),
                )
              : Text(appStrings.save),
        ),
      ],
    );
  }
}
