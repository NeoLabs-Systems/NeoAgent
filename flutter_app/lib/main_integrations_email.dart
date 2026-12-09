part of 'main.dart';

/// Adds a mailbox (and its calendar and contacts, where the provider has
/// them) to the Email & Calendar integration with an app password, or a
/// calendar by its iCal link. The providers come from the server, so this
/// dialog knows none of them.
Future<void> _showEmailAccountSetupDialog(
  BuildContext context,
  NeoAgentController controller,
) async {
  Map<String, dynamic> config;
  try {
    config = await controller.getOfficialIntegrationConfig('email');
  } catch (error) {
    if (context.mounted) _showControllerError(context, controller, error);
    return;
  }
  if (!context.mounted) return;
  await showDialog<void>(
    context: context,
    barrierDismissible: false,
    builder: (_) =>
        _EmailAccountSetupDialog(controller: controller, config: config),
  );
}

class _EmailAccountSetupDialog extends StatefulWidget {
  const _EmailAccountSetupDialog({
    required this.controller,
    required this.config,
  });

  final NeoAgentController controller;
  final Map<String, dynamic> config;

  @override
  State<_EmailAccountSetupDialog> createState() =>
      _EmailAccountSetupDialogState();
}

class _EmailAccountSetupDialogState extends State<_EmailAccountSetupDialog> {
  late final List<Map<String, dynamic>> _presets = _jsonMapList(
    widget.config['presets'],
  );
  late final List<Map<String, dynamic>> _accounts = _jsonMapList(
    widget.config['accounts'],
  );
  final _MailboxFields _mailbox = _MailboxFields();
  final TextEditingController _caldavUrl = TextEditingController();
  final TextEditingController _carddavUrl = TextEditingController();
  final TextEditingController _feedUrl = TextEditingController();
  final TextEditingController _feedName = TextEditingController();

  Map<String, dynamic>? _preset;
  bool _calendar = true;
  bool _contacts = true;
  bool _busy = false;
  String _error = '';

  bool get _custom => _preset?['custom'] == true;
  bool get _feed => _preset?['feed'] == true;
  String get _presetLabel => _preset?['label']?.toString() ?? '';

  @override
  void dispose() {
    _mailbox.dispose();
    for (final input in <TextEditingController>[
      _caldavUrl,
      _carddavUrl,
      _feedUrl,
      _feedName,
    ]) {
      input.dispose();
    }
    super.dispose();
  }

  Map<String, dynamic> _form() => _feed
      ? <String, dynamic>{
          'preset': _preset?['id'],
          'url': _feedUrl.text.trim(),
          'name': _feedName.text.trim(),
        }
      : _mailboxForm();

  Map<String, dynamic> _mailboxForm() => <String, dynamic>{
    ..._mailbox.form(_preset!),
    if (_custom) ...<String, dynamic>{
      'caldavUrl': _caldavUrl.text.trim(),
      'carddavUrl': _carddavUrl.text.trim(),
    } else ...<String, dynamic>{
      'calendar': _calendar,
      'contacts': _contacts,
    },
  };

  Future<void> _connect() async {
    setState(() {
      _busy = true;
      _error = '';
    });
    try {
      final added = _feed ? _feedName.text.trim() : _mailbox.email.text.trim();
      await widget.controller.saveOfficialIntegrationConfig(
        'email',
        config: _form(),
      );
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            added.isEmpty
                ? appStrings.calendarLinkAdded
                : appStrings.emailConnectedArg1(added),
          ),
        ),
      );
      Navigator.of(context).pop();
    } catch (_) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        _error =
            widget.controller.errorMessage ?? appStrings.couldNotConnectEmail;
      });
    }
  }

  void _openAlternative(String providerId) {
    Navigator.of(context).pop();
    final item = widget.controller.officialIntegrations
        .where((provider) => provider.id == providerId)
        .firstOrNull;
    if (item != null) _openIntegrationDetail(context, widget.controller, item);
  }

  @override
  Widget build(BuildContext context) {
    final preset = _preset;
    return _IntegrationDialog(
      icon: preset == null ? 'email' : (preset['icon']?.toString() ?? 'mail'),
      title: preset == null ? appStrings.emailSetupTitle : _presetLabel,
      subtitle: preset == null ? appStrings.emailSetupIntro : null,
      status: preset == null
          ? <_IntegrationSetupStatusItem>[
              for (final account in _accounts)
                _IntegrationSetupStatusItem(
                  label: account['email']?.toString() ?? '',
                  status: _jsonStringList(account['apps']).join(' · '),
                  isConnected: true,
                ),
            ]
          : const <_IntegrationSetupStatusItem>[],
      error: _error,
      onBack: preset == null ? null : () => setState(() => _preset = null),
      onClose: _busy ? null : () => Navigator.of(context).pop(),
      body: <Widget>[
        preset == null ? _providerPicker() : _accountForm(preset),
      ],
      actions: <Widget>[
        if (preset != null && preset['unsupported'] != true)
          FilledButton(
            onPressed: _busy ? null : _connect,
            child: _IntegrationBusyLabel(
              busy: _busy,
              label: _busy ? appStrings.emailChecking : appStrings.connect,
            ),
          ),
      ],
    );
  }

  Widget _providerPicker() {
    return _MailboxProviderPicker(
      presets: _presets,
      onPick: (preset) => setState(() {
        _preset = preset;
        _calendar = preset['calendar'] == true;
        _contacts = preset['contacts'] == true;
        _error = '';
      }),
    );
  }

  Widget _accountForm(Map<String, dynamic> preset) {
    final help = preset['help']?.toString() ?? '';
    if (preset['unsupported'] == true) {
      final alternative = preset['alternativeProvider']?.toString() ?? '';
      return Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Text(help, style: TextStyle(color: _textSecondary, height: 1.45)),
          if (alternative.isNotEmpty) ...<Widget>[
            const SizedBox(height: 14),
            FilledButton.icon(
              onPressed: () => _openAlternative(alternative),
              icon: const Icon(Icons.arrow_forward_rounded),
              label: Text(
                appStrings.emailOpenArg1(
                  widget.controller.officialIntegrations
                          .where((item) => item.id == alternative)
                          .firstOrNull
                          ?.label ??
                      alternative,
                ),
              ),
            ),
          ],
        ],
      );
    }
    if (_feed) return _feedForm(help);
    return _MailboxSignIn(
      preset: preset,
      fields: _mailbox,
      serverExtras: <Widget>[
        _davField(_caldavUrl, appStrings.caldavUrlOptional),
        _davField(_carddavUrl, appStrings.carddavUrlOptional),
      ],
      signInExtras: <Widget>[
        if (!_custom &&
            (preset['calendar'] == true ||
                preset['contacts'] == true)) ...<Widget>[
          const SizedBox(height: 8),
          if (preset['calendar'] == true)
            SwitchListTile.adaptive(
              contentPadding: EdgeInsets.zero,
              value: _calendar,
              onChanged: (value) => setState(() => _calendar = value),
              title: Text(appStrings.emailIncludeCalendar),
            ),
          if (preset['contacts'] == true)
            SwitchListTile.adaptive(
              contentPadding: EdgeInsets.zero,
              value: _contacts,
              onChanged: (value) => setState(() => _contacts = value),
              title: Text(appStrings.emailIncludeContacts),
            ),
        ],
      ],
    );
  }

  Widget _feedForm(String help) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        Text(help, style: TextStyle(color: _textSecondary, height: 1.45)),
        const SizedBox(height: 16),
        TextField(
          controller: _feedUrl,
          autofocus: true,
          keyboardType: TextInputType.url,
          autocorrect: false,
          decoration: InputDecoration(
            labelText: appStrings.calendarLink,
            hintText: 'webcal://… or https://….ics',
            helperText: appStrings.calendarLinkHelper,
            helperMaxLines: 2,
            border: const OutlineInputBorder(),
          ),
        ),
        const SizedBox(height: 12),
        TextField(
          controller: _feedName,
          decoration: InputDecoration(
            labelText: appStrings.calendarLinkName,
            border: const OutlineInputBorder(),
          ),
        ),
      ],
    );
  }

  Widget _davField(TextEditingController input, String label) {
    return Padding(
      padding: const EdgeInsets.only(top: 12),
      child: TextField(
        controller: input,
        keyboardType: TextInputType.url,
        autocorrect: false,
        decoration: InputDecoration(
          labelText: label,
          hintText: 'https://dav.example.com',
          border: const OutlineInputBorder(),
        ),
      ),
    );
  }
}
