part of 'main.dart';

// Integrations people add themselves: uploading a zip, connecting an account
// with the form it describes, and removing it again.

/// Uploads an integration, or a new version of one, and goes straight on to
/// connecting an account when it has none yet.
Future<void> _openCustomIntegrationUpload(
  BuildContext context,
  NeoAgentController controller,
) async {
  final installed = await showDialog<CustomIntegrationReview>(
    context: context,
    barrierDismissible: false,
    builder: (_) => _CustomIntegrationUploadDialog(controller: controller),
  );
  if (installed == null || !context.mounted) return;
  ScaffoldMessenger.of(context).showSnackBar(
    SnackBar(content: Text(appStrings.hubInstalled(installed.label))),
  );
  final item = controller.officialIntegrations
      .where((item) => item.id == installed.id)
      .firstOrNull;
  if (item != null && !item.isConnected) {
    await _openCustomIntegrationConnect(context, controller, item);
  }
}

/// Explains what the zip is, then shows what the chosen one would contact and
/// do before anything is installed.
class _CustomIntegrationUploadDialog extends StatefulWidget {
  const _CustomIntegrationUploadDialog({required this.controller});

  final NeoAgentController controller;

  @override
  State<_CustomIntegrationUploadDialog> createState() =>
      _CustomIntegrationUploadDialogState();
}

class _CustomIntegrationUploadDialogState
    extends State<_CustomIntegrationUploadDialog> {
  String _filename = '';
  Uint8List? _archive;
  CustomIntegrationReview? _review;
  bool _busy = false;
  String _error = '';

  /// Runs one step at a time; what goes wrong shows in the dialog.
  Future<void> _run(Future<void> Function() step) async {
    setState(() {
      _busy = true;
      _error = '';
    });
    try {
      await step();
    } catch (error) {
      if (mounted) {
        setState(() => _error = widget.controller.friendlyErrorMessage(error));
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _choose() => _run(() async {
    final picked = await FilePicker.platform.pickFiles(
      type: FileType.custom,
      allowedExtensions: const <String>['zip'],
      withData: true,
    );
    final file = picked?.files.firstOrNull;
    if (file == null || !mounted) return;
    final bytes = file.bytes;
    if (bytes == null) {
      setState(() => _error = appStrings.skillLibraryUnreadable);
      return;
    }
    final review = await widget.controller.inspectCustomIntegration(
      filename: file.name,
      bytes: bytes,
    );
    if (!mounted) return;
    setState(() {
      _filename = file.name;
      _archive = bytes;
      _review = review;
    });
  });

  Future<void> _install() => _run(() async {
    final installed = await widget.controller.installCustomIntegration(
      filename: _filename,
      bytes: _archive!,
    );
    if (mounted) Navigator.of(context).pop(installed);
  });

  Future<void> _downloadStarter() => _run(() async {
    final file = await widget.controller.downloadCustomIntegrationStarter();
    await saveBytesFile(
      fileName: file.filename,
      bytes: file.bytes,
      mimeType: file.mimeType,
      dialogTitle: appStrings.customIntegrationStarter,
    );
  });

  @override
  Widget build(BuildContext context) {
    final review = _review;
    return _IntegrationDialog(
      width: 600,
      title: review?.label ?? appStrings.customIntegrationUpload,
      subtitle: review == null
          ? null
          : <String>[
              appStrings.customIntegration,
              review.version,
            ].where((part) => part.isNotEmpty).join(' · '),
      badge: review == null
          ? null
          : _ToolLetterBadge(name: review.label, size: 42),
      error: _error,
      onClose: _busy ? null : () => Navigator.of(context).pop(),
      leading: review == null
          ? TextButton.icon(
              onPressed: _busy ? null : _downloadStarter,
              icon: const Icon(Icons.download_rounded, size: 18),
              label: Text(appStrings.customIntegrationStarter),
            )
          : TextButton(
              onPressed: _busy ? null : _choose,
              child: Text(appStrings.customIntegrationChoose),
            ),
      actions: <Widget>[
        FilledButton(
          onPressed: _busy ? null : (review == null ? _choose : _install),
          child: _IntegrationBusyLabel(
            busy: _busy,
            label: review == null
                ? appStrings.customIntegrationChoose
                : review.replaces.isEmpty
                ? appStrings.install
                : appStrings.hubUpdateNow,
          ),
        ),
      ],
      body: review == null
          ? <Widget>[
              Text(
                appStrings.customIntegrationIntro,
                style: TextStyle(color: _textSecondary, height: 1.45),
              ),
            ]
          : _buildReview(review),
    );
  }

  List<Widget> _buildReview(CustomIntegrationReview review) {
    return <Widget>[
      if (review.description.isNotEmpty)
        Text(
          review.description,
          style: TextStyle(color: _textSecondary, height: 1.45),
        ),
      if (review.replaces.isNotEmpty)
        _IntegrationHint(appStrings.hubReplaces(review.replaces)),
      if (review.shared) ...<Widget>[
        const SizedBox(height: 12),
        _IntegrationNotice(
          text: appStrings.customIntegrationUpdatesShared,
          color: _info,
        ),
      ],
      if (review.reconnect) ...<Widget>[
        const SizedBox(height: 12),
        _IntegrationNotice(
          text: appStrings.customIntegrationReconnect,
          color: _warning,
        ),
      ],
      const SizedBox(height: 18),
      _TaskEditorSectionLabel(appStrings.hubContactsHosts),
      Wrap(
        spacing: 6,
        runSpacing: 6,
        children: <Widget>[
          for (final host in review.hosts)
            _ToolTag(
              label: host,
              color: _textSecondary,
              icon: Icons.public_rounded,
            ),
        ],
      ),
      _IntegrationHint(
        appStrings.customIntegrationTrust,
        icon: Icons.shield_outlined,
      ),
      if (review.secrets.isNotEmpty)
        _IntegrationHint(
          appStrings.customIntegrationSecrets(review.secrets.join(', ')),
          icon: Icons.lock_outline_rounded,
        ),
      if (review.tools.isNotEmpty) ...<Widget>[
        const SizedBox(height: 18),
        _TaskEditorSectionLabel(appStrings.hubWhatItAdds),
        _IntegrationGroupedList(
          children: <Widget>[
            for (final tool in review.tools)
              _CustomIntegrationRow(
                title: tool.name,
                description: tool.description,
                tag: tool.readOnly
                    ? _ToolTag(label: appStrings.readOnly, color: _success)
                    : _ToolTag(label: appStrings.readWrite, color: _warning),
              ),
          ],
        ),
      ],
      if (review.triggers.isNotEmpty) ...<Widget>[
        const SizedBox(height: 18),
        _TaskEditorSectionLabel(appStrings.customIntegrationTriggers),
        _CustomIntegrationTriggers(triggers: review.triggers),
      ],
    ];
  }
}

class _CustomIntegrationTriggers extends StatelessWidget {
  const _CustomIntegrationTriggers({required this.triggers});

  final List<CustomIntegrationTrigger> triggers;

  @override
  Widget build(BuildContext context) => _IntegrationGroupedList(
    children: <Widget>[
      for (final trigger in triggers)
        _CustomIntegrationRow(
          title: trigger.label,
          description: trigger.description,
        ),
    ],
  );
}

/// One tool or trigger of an integration.
class _CustomIntegrationRow extends StatelessWidget {
  const _CustomIntegrationRow({
    required this.title,
    required this.description,
    this.tag,
  });

  final String title;
  final String description;
  final Widget? tag;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
      child: Row(
        children: <Widget>[
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text(
                  title,
                  style: TextStyle(
                    color: _textPrimary,
                    fontWeight: FontWeight.w600,
                    fontSize: 13.5,
                  ),
                ),
                if (description.isNotEmpty)
                  Text(
                    description,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(color: _textSecondary, fontSize: 12.5),
                  ),
              ],
            ),
          ),
          if (tag != null) ...<Widget>[const SizedBox(width: 10), tag!],
        ],
      ),
    );
  }
}

/// Asks for what the integration needs to sign in and connects the account
/// once it proved to work.
Future<void> _openCustomIntegrationConnect(
  BuildContext context,
  NeoAgentController controller,
  OfficialIntegrationItem item,
) async {
  final List<CustomIntegrationField> fields;
  try {
    final config = await controller.getOfficialIntegrationConfig(item.id);
    fields = CustomIntegrationField.list(config['fields']);
  } catch (error) {
    if (context.mounted) _showControllerError(context, controller, error);
    return;
  }
  if (!context.mounted) return;
  await showDialog<void>(
    context: context,
    barrierDismissible: false,
    builder: (_) => _CustomIntegrationConnectDialog(
      controller: controller,
      item: item,
      fields: fields,
    ),
  );
}

class _CustomIntegrationConnectDialog extends StatefulWidget {
  const _CustomIntegrationConnectDialog({
    required this.controller,
    required this.item,
    required this.fields,
  });

  final NeoAgentController controller;
  final OfficialIntegrationItem item;
  final List<CustomIntegrationField> fields;

  @override
  State<_CustomIntegrationConnectDialog> createState() =>
      _CustomIntegrationConnectDialogState();
}

class _CustomIntegrationConnectDialogState
    extends State<_CustomIntegrationConnectDialog> {
  late final Map<String, TextEditingController> _values =
      <String, TextEditingController>{
        for (final field in widget.fields) field.id: TextEditingController(),
      };
  bool _saving = false;
  String _error = '';

  @override
  void dispose() {
    for (final value in _values.values) {
      value.dispose();
    }
    super.dispose();
  }

  Future<void> _connect() async {
    for (final field in widget.fields) {
      if (!field.optional && _values[field.id]!.text.trim().isEmpty) {
        setState(
          () => _error = appStrings.fieldMissingOrInvalidArg1(field.label),
        );
        return;
      }
    }
    setState(() {
      _saving = true;
      _error = '';
    });
    try {
      await widget.controller.saveOfficialIntegrationConfig(
        widget.item.id,
        config: <String, dynamic>{
          for (final entry in _values.entries) entry.key: entry.value.text,
        },
      );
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
    final item = widget.item;
    return _IntegrationDialog(
      icon: item.icon,
      title: item.label,
      subtitle: item.description,
      error: _error,
      onClose: _saving ? null : () => Navigator.of(context).pop(),
      actions: <Widget>[
        FilledButton(
          onPressed: _saving ? null : _connect,
          child: _IntegrationBusyLabel(
            busy: _saving,
            label: appStrings.saveConnect,
          ),
        ),
      ],
      body: <Widget>[
        for (final (index, field) in widget.fields.indexed)
          Padding(
            padding: const EdgeInsets.only(bottom: 14),
            child: TextField(
              controller: _values[field.id],
              autofocus: index == 0,
              obscureText: field.secret,
              autocorrect: false,
              enableSuggestions: false,
              onSubmitted: _saving ? null : (_) => _connect(),
              decoration: InputDecoration(
                labelText: field.label,
                hintText: field.placeholder.isEmpty ? null : field.placeholder,
                helperText: field.help.isEmpty ? null : field.help,
                helperMaxLines: 3,
              ),
            ),
          ),
        // The agent does see text fields, such as the account's name.
        if (widget.fields.isEmpty || widget.fields.any((f) => f.secret))
          _IntegrationHint(
            widget.fields.isEmpty
                ? appStrings.customIntegrationNoFields
                : appStrings.customIntegrationEncrypted,
            icon: Icons.lock_outline_rounded,
          ),
      ],
    );
  }
}

/// What only a custom integration has on its page: the triggers it brings and,
/// for those in charge of it, sharing, updating and removing it.
class _CustomIntegrationSection extends StatelessWidget {
  const _CustomIntegrationSection({
    required this.controller,
    required this.item,
  });

  final NeoAgentController controller;
  final OfficialIntegrationItem item;

  Future<void> _remove(BuildContext context) async {
    final confirmed = await _confirmIntegrationAction(
      context,
      title: appStrings.customIntegrationRemoveTitle(item.label),
      body: item.shared
          ? appStrings.customIntegrationRemoveSharedBody
          : appStrings.customIntegrationRemoveBody,
      confirmLabel: appStrings.remove,
    );
    if (!confirmed) return;
    try {
      await controller.removeCustomIntegration(item.id);
      if (context.mounted) Navigator.of(context).pop();
    } catch (error) {
      if (context.mounted) _showControllerError(context, controller, error);
    }
  }

  Future<void> _share(BuildContext context, bool shared) async {
    if (!shared &&
        !await _confirmIntegrationAction(
          context,
          title: appStrings.customIntegrationUnshareTitle(item.label),
          body: appStrings.customIntegrationUnshareBody,
          confirmLabel: appStrings.stopSharing,
        )) {
      return;
    }
    try {
      await controller.shareCustomIntegration(item.id, shared: shared);
    } catch (error) {
      if (context.mounted) _showControllerError(context, controller, error);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        if (item.triggers.isNotEmpty) ...<Widget>[
          const SizedBox(height: 26),
          _IntegrationSectionLabel(appStrings.customIntegrationTriggers),
          _CustomIntegrationTriggers(triggers: item.triggers),
        ],
        const SizedBox(height: 18),
        if (item.manageable && controller.isAdmin)
          SwitchListTile(
            contentPadding: EdgeInsets.zero,
            title: Text(appStrings.customIntegrationShare),
            subtitle: Text(
              appStrings.customIntegrationShareHint,
              style: TextStyle(color: _textSecondary, fontSize: 12.5),
            ),
            value: item.shared,
            onChanged: (shared) => _share(context, shared),
          )
        else if (item.shared)
          _IntegrationHint(
            appStrings.customIntegrationShared,
            icon: Icons.group_outlined,
          ),
        if (item.manageable)
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: <Widget>[
              TextButton.icon(
                onPressed: () =>
                    _openCustomIntegrationUpload(context, controller),
                icon: const Icon(Icons.upload_file_rounded, size: 18),
                label: Text(appStrings.customIntegrationUpdate),
              ),
              TextButton.icon(
                style: TextButton.styleFrom(foregroundColor: _danger),
                onPressed: () => _remove(context),
                icon: const Icon(Icons.delete_outline_rounded, size: 18),
                label: Text(appStrings.remove),
              ),
            ],
          ),
      ],
    );
  }
}

/// The task triggers custom integrations bring. Conditions are the task's own:
/// every trigger offers the same ones, whatever its integration describes.
List<_TaskTriggerOption> _customTriggerOptions(
  List<OfficialIntegrationItem> integrations,
) => <_TaskTriggerOption>[
  for (final item in integrations)
    for (final trigger in item.triggers)
      _TaskTriggerOption(
        type: _customTriggerType,
        section: appStrings.catalogCategoryCustom,
        label: '${item.label}: ${trigger.label}',
        description: trigger.description.isEmpty
            ? item.description
            : trigger.description,
        icon: Icons.extension_rounded,
        providerKey: item.id,
        fixedConfig: <String, dynamic>{'trigger': trigger.id},
        fields: <_TaskTriggerField>[
          for (final parameter in trigger.parameters)
            _TaskTriggerField(
              '$_paramsPrefix${parameter.id}',
              parameter.label,
              helper: parameter.description.isEmpty
                  ? null
                  : parameter.description,
              required: parameter.required,
              kind: switch (parameter.type) {
                'number' || 'integer' => _TaskTriggerFieldKind.number,
                'boolean' => _TaskTriggerFieldKind.toggle,
                'array' => _TaskTriggerFieldKind.list,
                _ when parameter.choices.isNotEmpty =>
                  _TaskTriggerFieldKind.choice,
                _ => _TaskTriggerFieldKind.text,
              },
              choices: <_TaskTriggerChoice>[
                if (!parameter.required)
                  const _TaskTriggerChoice('', '—'),
                for (final choice in parameter.choices)
                  _TaskTriggerChoice(choice, choice),
              ],
            ),
          _TaskTriggerField(
            'path',
            appStrings.triggerValue,
            helper: appStrings.triggerValueHelper,
            kind: _TaskTriggerFieldKind.value,
          ),
          _aboveField(),
          _belowField(),
          _TaskTriggerField('equals', appStrings.webWatchEquals),
          _TaskTriggerField('contains', appStrings.containsTextOptional),
          _TaskTriggerField(
            'checkIntervalMinutes',
            appStrings.webWatchInterval,
            kind: _TaskTriggerFieldKind.number,
            defaultValue: trigger.intervalMinutes,
          ),
        ],
      ),
];
