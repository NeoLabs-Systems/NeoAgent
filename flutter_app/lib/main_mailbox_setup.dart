part of 'main.dart';

// Signing in to a mailbox with an app password, shared by the Email &
// Calendar integration and email as a messaging channel (personal or the
// server's shared mailbox). The providers come from the server, so none of
// this knows them.

/// What the sign-in form collects, as the server reads it
/// (mailbox.FormSetup).
class _MailboxFields {
  final TextEditingController email = TextEditingController();
  final TextEditingController password = TextEditingController();
  final TextEditingController username = TextEditingController();
  final TextEditingController imapHost = TextEditingController();
  final TextEditingController imapPort = TextEditingController(text: '993');
  final TextEditingController smtpHost = TextEditingController();
  final TextEditingController smtpPort = TextEditingController(text: '465');

  Map<String, dynamic> form(Map<String, dynamic> preset) => <String, dynamic>{
    'preset': preset['id'],
    'email': email.text.trim(),
    'password': password.text,
    'username': username.text.trim(),
    if (preset['custom'] == true) ...<String, dynamic>{
      'imap': <String, dynamic>{
        'host': imapHost.text.trim(),
        'port': int.tryParse(imapPort.text.trim()),
      },
      'smtp': <String, dynamic>{
        'host': smtpHost.text.trim(),
        'port': int.tryParse(smtpPort.text.trim()),
      },
    },
  };

  void dispose() {
    for (final input in <TextEditingController>[
      email,
      password,
      username,
      imapHost,
      imapPort,
      smtpHost,
      smtpPort,
    ]) {
      input.dispose();
    }
  }
}

/// The providers as tiles; [mailOnly] leaves out what else each one reaches.
class _MailboxProviderPicker extends StatelessWidget {
  const _MailboxProviderPicker({
    required this.presets,
    required this.onPick,
    this.mailOnly = false,
  });

  final List<Map<String, dynamic>> presets;
  final ValueChanged<Map<String, dynamic>> onPick;
  final bool mailOnly;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final columns = constraints.maxWidth >= 440 ? 3 : 2;
        final tileWidth = (constraints.maxWidth - (columns - 1) * 10) / columns;
        return Wrap(
          spacing: 10,
          runSpacing: 10,
          children: <Widget>[
            for (final preset in presets)
              _EmailPresetTile(
                width: tileWidth,
                preset: preset,
                mailOnly: mailOnly,
                onTap: () => onPick(preset),
              ),
          ],
        );
      },
    );
  }
}

/// The two steps for one provider: get an app password (or enter the
/// servers), then sign in. [serverExtras] and [signInExtras] end each step.
class _MailboxSignIn extends StatefulWidget {
  const _MailboxSignIn({
    required this.preset,
    required this.fields,
    this.serverExtras = const <Widget>[],
    this.signInExtras = const <Widget>[],
  });

  final Map<String, dynamic> preset;
  final _MailboxFields fields;
  final List<Widget> serverExtras;
  final List<Widget> signInExtras;

  @override
  State<_MailboxSignIn> createState() => _MailboxSignInState();
}

class _MailboxSignInState extends State<_MailboxSignIn> {
  bool _passwordHidden = true;

  @override
  Widget build(BuildContext context) {
    final preset = widget.preset;
    final fields = widget.fields;
    final custom = preset['custom'] == true;
    final help = preset['help']?.toString() ?? '';
    final passwordUrl = preset['passwordUrl']?.toString() ?? '';
    final label = preset['label']?.toString() ?? '';
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        _OAuthAppStep(
          number: 1,
          first: true,
          title: custom
              ? appStrings.emailStepServers
              : appStrings.emailStepPassword,
          children: <Widget>[
            Text(help, style: TextStyle(color: _textSecondary, height: 1.45)),
            if (passwordUrl.isNotEmpty) ...<Widget>[
              const SizedBox(height: 8),
              FilledButton.tonalIcon(
                onPressed: () => url_launcher.launchUrl(
                  Uri.parse(passwordUrl),
                  mode: url_launcher.LaunchMode.externalApplication,
                ),
                icon: const Icon(Icons.open_in_new_rounded, size: 18),
                label: Text(appStrings.emailOpenPasswordPageArg1(label)),
              ),
            ],
            if (custom) ...<Widget>[
              _MailServerField(
                host: fields.imapHost,
                port: fields.imapPort,
                label: appStrings.imapServer,
              ),
              _MailServerField(
                host: fields.smtpHost,
                port: fields.smtpPort,
                label: appStrings.smtpServer,
              ),
              ...widget.serverExtras,
            ],
          ],
        ),
        _OAuthAppStep(
          number: 2,
          title: appStrings.emailStepSignIn,
          children: <Widget>[
            TextField(
              controller: fields.email,
              keyboardType: TextInputType.emailAddress,
              autocorrect: false,
              autofillHints: const <String>[AutofillHints.email],
              decoration: InputDecoration(
                labelText: appStrings.email,
                border: const OutlineInputBorder(),
              ),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: fields.password,
              obscureText: _passwordHidden,
              autocorrect: false,
              enableSuggestions: false,
              decoration: InputDecoration(
                labelText: appStrings.appPassword,
                helperText: appStrings.appPasswordHelper,
                border: const OutlineInputBorder(),
                suffixIcon: IconButton(
                  onPressed: () =>
                      setState(() => _passwordHidden = !_passwordHidden),
                  icon: Icon(
                    _passwordHidden
                        ? Icons.visibility_outlined
                        : Icons.visibility_off_outlined,
                  ),
                ),
              ),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: fields.username,
              autocorrect: false,
              decoration: InputDecoration(
                labelText: appStrings.emailUsernameOptional,
                border: const OutlineInputBorder(),
              ),
            ),
            ...widget.signInExtras,
          ],
        ),
      ],
    );
  }
}

class _MailServerField extends StatelessWidget {
  const _MailServerField({
    required this.host,
    required this.port,
    required this.label,
  });

  final TextEditingController host;
  final TextEditingController port;
  final String label;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(top: 12),
      child: Row(
        children: <Widget>[
          Expanded(
            flex: 3,
            child: TextField(
              controller: host,
              keyboardType: TextInputType.url,
              autocorrect: false,
              decoration: InputDecoration(
                labelText: label,
                hintText: 'mail.example.com',
                border: const OutlineInputBorder(),
              ),
            ),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: TextField(
              controller: port,
              keyboardType: TextInputType.number,
              decoration: InputDecoration(
                labelText: appStrings.port,
                border: const OutlineInputBorder(),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _EmailPresetTile extends StatelessWidget {
  const _EmailPresetTile({
    required this.preset,
    required this.onTap,
    this.width = 168,
    this.mailOnly = false,
  });

  final Map<String, dynamic> preset;
  final double width;
  final VoidCallback onTap;
  final bool mailOnly;

  @override
  Widget build(BuildContext context) {
    final label = preset['label']?.toString() ?? '';
    final reaches = <String>[
      if (preset['feed'] != true) appStrings.email,
      if (preset['calendar'] == true || preset['feed'] == true)
        appStrings.triggerSectionCalendar,
    ];
    return SizedBox(
      width: width,
      child: Material(
        color: _bgSecondary,
        borderRadius: BorderRadius.circular(16),
        child: InkWell(
          borderRadius: BorderRadius.circular(16),
          onTap: onTap,
          child: Container(
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(16),
              border: Border.all(color: _border),
            ),
            child: Row(
              children: <Widget>[
                _OfficialIntegrationIcon.named(
                  icon: preset['icon']?.toString() ?? 'mail',
                  label: label,
                  size: 34,
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Text(
                        label,
                        maxLines: 2,
                        style: const TextStyle(fontWeight: FontWeight.w600),
                      ),
                      if (!mailOnly &&
                          preset['custom'] != true &&
                          preset['unsupported'] != true)
                        Text(
                          reaches.join(' · '),
                          style: TextStyle(
                            color: _textSecondary,
                            fontSize: 11.5,
                          ),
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

/// Signs a messaging channel in to a mailbox: the agent's own, or the
/// server's shared one. [submit] saves the form and resolves to an error
/// message, or null when the mailbox is connected.
Future<void> _showMailboxChannelDialog(
  BuildContext context,
  NeoAgentController controller, {
  required String title,
  required String intro,
  required Future<String?> Function(Map<String, dynamic> form) submit,
}) async {
  Map<String, dynamic> config;
  try {
    config = await controller.getOfficialIntegrationConfig('email');
  } catch (error) {
    if (context.mounted) _showControllerError(context, controller, error);
    return;
  }
  if (!context.mounted) return;
  // Calendar links and providers that refuse app passwords cannot carry mail.
  final presets = _jsonMapList(config['presets'])
      .where(
        (preset) => preset['feed'] != true && preset['unsupported'] != true,
      )
      .toList(growable: false);
  await showDialog<void>(
    context: context,
    barrierDismissible: false,
    builder: (_) => _MailboxChannelDialog(
      title: title,
      intro: intro,
      presets: presets,
      submit: submit,
    ),
  );
}

class _MailboxChannelDialog extends StatefulWidget {
  const _MailboxChannelDialog({
    required this.title,
    required this.intro,
    required this.presets,
    required this.submit,
  });

  final String title;
  final String intro;
  final List<Map<String, dynamic>> presets;
  final Future<String?> Function(Map<String, dynamic> form) submit;

  @override
  State<_MailboxChannelDialog> createState() => _MailboxChannelDialogState();
}

class _MailboxChannelDialogState extends State<_MailboxChannelDialog> {
  final _MailboxFields _fields = _MailboxFields();
  Map<String, dynamic>? _preset;
  bool _busy = false;
  String _error = '';

  @override
  void dispose() {
    _fields.dispose();
    super.dispose();
  }

  Future<void> _connect(Map<String, dynamic> preset) async {
    setState(() {
      _busy = true;
      _error = '';
    });
    final error = await widget.submit(_fields.form(preset));
    if (!mounted) return;
    if (error == null) {
      Navigator.of(context).pop();
      return;
    }
    setState(() {
      _busy = false;
      _error = error;
    });
  }

  @override
  Widget build(BuildContext context) {
    final preset = _preset;
    return _IntegrationDialog(
      icon: preset == null ? 'email' : (preset['icon']?.toString() ?? 'mail'),
      title: preset == null
          ? widget.title
          : preset['label']?.toString() ?? widget.title,
      subtitle: preset == null ? widget.intro : null,
      error: _error,
      onBack: preset == null || _busy
          ? null
          : () => setState(() {
              _preset = null;
              _error = '';
            }),
      onClose: _busy ? null : () => Navigator.of(context).pop(),
      body: <Widget>[
        if (preset == null)
          _MailboxProviderPicker(
            presets: widget.presets,
            mailOnly: true,
            onPick: (picked) => setState(() => _preset = picked),
          )
        else
          _MailboxSignIn(preset: preset, fields: _fields),
      ],
      actions: <Widget>[
        if (preset != null)
          FilledButton(
            onPressed: _busy ? null : () => _connect(preset),
            child: _IntegrationBusyLabel(
              busy: _busy,
              label: _busy ? appStrings.emailChecking : appStrings.connect,
            ),
          ),
      ],
    );
  }
}

/// Email as the agent's own channel: its mailbox, answered in the thread.
Future<void> _openMailboxMessagingConfig(
  BuildContext context,
  NeoAgentController controller,
  MessagingPlatformDescriptor platform,
) {
  return _showMailboxChannelDialog(
    context,
    controller,
    title: appStrings.connectArg1(platform.label),
    intro: appStrings.emailChannelIntro(controller.activeAgentLabel),
    submit: (form) async {
      try {
        // The server keeps the mailbox sealed; nothing is copied to settings.
        await controller.connectMessagingPlatform(
          platform: platform.id,
          config: form,
        );
        return null;
      } catch (error) {
        return controller.friendlyErrorMessage(error);
      }
    },
  );
}
