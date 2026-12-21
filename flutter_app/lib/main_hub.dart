part of 'main.dart';

// The Skills tab's hub: installed skill packs and plugins, the registry's
// catalog, and the one install path every source goes through. A package is
// fetched and scanned first; the person sees what it adds and what the scanner
// found, and only then installs. Held updates come back through the same sheet.

/// "Update all" and "Check for updates", next to the Installed title.
class _HubUpdateControls extends StatefulWidget {
  const _HubUpdateControls({required this.controller});

  final NeoAgentController controller;

  @override
  State<_HubUpdateControls> createState() => _HubUpdateControlsState();
}

class _HubUpdateControlsState extends State<_HubUpdateControls> {
  bool _checking = false;
  bool _updating = false;

  Future<void> _check() async {
    setState(() => _checking = true);
    try {
      await widget.controller.checkHubUpdates();
    } catch (error) {
      if (mounted) {
        _showFormError(context, widget.controller.friendlyErrorMessage(error));
      }
    } finally {
      if (mounted) setState(() => _checking = false);
    }
  }

  Future<void> _updateAll() async {
    setState(() => _updating = true);
    try {
      final results = await widget.controller.updateAllHubPackages();
      if (!mounted) return;
      final updated = results.where((r) => r.status == 'updated').length;
      final held = results.where((r) => r.held).length;
      final failed = results.where((r) => r.error.isNotEmpty).toList();
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(appStrings.hubUpdateAllDone(updated, held))),
      );
      if (failed.isNotEmpty) {
        _showFormError(
          context,
          failed.map((r) => '${r.package.name}: ${r.error}').join('\n'),
        );
      }
    } catch (error) {
      if (mounted) {
        _showFormError(context, widget.controller.friendlyErrorMessage(error));
      }
    } finally {
      if (mounted) setState(() => _updating = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final pending = widget.controller.hubPackages
        .where((package) => package.updateAvailable && package.held == null)
        .length;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: <Widget>[
        if (pending > 0) ...<Widget>[
          _ToolCardButton(
            label: appStrings.hubUpdateAll(pending),
            busy: _updating,
            onPressed: _updateAll,
          ),
          const SizedBox(width: 2),
        ],
        IconButton(
          tooltip: appStrings.hubCheckForUpdates,
          visualDensity: VisualDensity.compact,
          onPressed: _checking ? null : _check,
          icon: _checking
              ? const SizedBox.square(
                  dimension: 16,
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              : Icon(Icons.refresh_rounded, size: 20),
        ),
      ],
    );
  }
}

/// A trust tier as a tag: who stands behind a registry entry.
Widget? _hubTierTag(String tier) => switch (tier) {
  'official' => _ToolTag(
    label: appStrings.skillsOfficial,
    color: _info,
    icon: Icons.verified_rounded,
  ),
  'verified' => _ToolTag(
    label: appStrings.hubTierVerified,
    color: _success,
    icon: Icons.shield_outlined,
  ),
  'community' => _ToolTag(
    label: appStrings.hubTierCommunity,
    color: _textMuted,
    icon: Icons.groups_outlined,
  ),
  _ => null,
};

/// A source without its scheme, for a one-line label.
String _hubSourceLabel(String source) =>
    source.replaceFirst(RegExp(r'^https?://'), '');

/// An installed skill pack or plugin: its switch, update state and actions,
/// with its skills behind the expand arrow.
class _HubPackageCard extends StatefulWidget {
  const _HubPackageCard({
    super.key,
    required this.controller,
    required this.package,
    required this.skills,
    required this.expandedByDefault,
  });

  final NeoAgentController controller;
  final HubPackage package;

  /// Its installed skills that pass the tab's search and filters.
  final List<SkillItem> skills;

  /// Open while a search or filter narrows the list, so matches show.
  final bool expandedByDefault;

  @override
  State<_HubPackageCard> createState() => _HubPackageCardState();
}

class _HubPackageCardState extends State<_HubPackageCard> {
  bool? _expanded;
  bool _busy = false;

  bool get _isExpanded => _expanded ?? widget.expandedByDefault;
  HubPackage get _package => widget.package;

  Future<void> _run(Future<void> Function() action) async {
    setState(() => _busy = true);
    try {
      await action();
    } catch (error) {
      if (mounted) {
        _showFormError(context, widget.controller.friendlyErrorMessage(error));
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _remove() async {
    final confirmed = await _confirmIntegrationAction(
      context,
      title: appStrings.hubRemoveTitle(_package.name),
      body: appStrings.hubRemoveBody(_package.skills.length),
      confirmLabel: appStrings.delete,
    );
    if (confirmed && mounted) {
      await _run(() => widget.controller.removeHubPackage(_package.id));
    }
  }

  void _onMenu(String action) {
    final controller = widget.controller;
    switch (action) {
      case 'update':
        _run(() => _updateHubPackage(context, controller, _package));
      case 'auto':
        _run(
          () => controller.setHubPackageSwitches(
            _package.id,
            autoUpdate: !_package.autoUpdate,
          ),
        );
      case 'settings':
        _openHubSettings(context, controller, _package);
      case 'source':
        _openExternalLink(_package.source);
      case 'remove':
        _remove();
    }
  }

  @override
  Widget build(BuildContext context) {
    final package = _package;
    final color = _toolAccentFor(package.name);
    final tier = _hubTierTag(package.tier);
    final names = package.skills;
    final summary = package.source.isNotEmpty
        ? <String>[
            _hubSourceLabel(package.source),
            if (package.shortRevision.isNotEmpty) package.shortRevision,
          ].join(' · ')
        : names.length <= 4
        ? names.join(' · ')
        : '${names.take(4).join(' · ')}  +${names.length - 4}';

    return Container(
      decoration: BoxDecoration(
        color: _bgSecondary,
        borderRadius: BorderRadius.circular(AppRadius.card),
        border: Border.all(
          color: package.held != null
              ? _warning.withValues(alpha: 0.45)
              : _border,
        ),
      ),
      clipBehavior: Clip.antiAlias,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          InkWell(
            onTap: () => setState(() => _expanded = !_isExpanded),
            child: Padding(
              padding: const EdgeInsets.fromLTRB(14, 12, 6, 12),
              child: Row(
                children: <Widget>[
                  AnimatedOpacity(
                    duration: const Duration(milliseconds: 160),
                    opacity: package.enabled ? 1 : 0.55,
                    child: _ToolIconTile(
                      color: color,
                      size: 34,
                      child: Icon(
                        package.isPlugin
                            ? Icons.extension_rounded
                            : Icons.folder_copy_rounded,
                        size: 18,
                        color: color,
                      ),
                    ),
                  ),
                  const SizedBox(width: 11),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      mainAxisSize: MainAxisSize.min,
                      children: <Widget>[
                        Row(
                          children: <Widget>[
                            Flexible(
                              child: Text(
                                package.name,
                                maxLines: 1,
                                overflow: TextOverflow.ellipsis,
                                style: TextStyle(
                                  fontSize: 14.5,
                                  fontWeight: FontWeight.w700,
                                  color: _textPrimary,
                                ),
                              ),
                            ),
                            const SizedBox(width: 8),
                            _ToolTag(
                              label: appStrings.skillLibrarySkillCount(
                                names.length,
                              ),
                              color: _accentAlt,
                            ),
                            if (tier != null) ...<Widget>[
                              const SizedBox(width: 6),
                              tier,
                            ],
                            if (package.held != null) ...<Widget>[
                              const SizedBox(width: 6),
                              _ToolTag(
                                label: appStrings.hubUpdateHeld,
                                color: _warning,
                                icon: Icons.pause_circle_outline_rounded,
                              ),
                            ] else if (package.updateAvailable) ...<Widget>[
                              const SizedBox(width: 6),
                              _ToolTag(
                                label: appStrings.hubUpdateAvailable,
                                color: _accent,
                                icon: Icons.arrow_upward_rounded,
                              ),
                            ],
                          ],
                        ),
                        const SizedBox(height: 3),
                        Text(
                          summary,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: _monoStyle(size: 11.5, color: _textMuted),
                        ),
                      ],
                    ),
                  ),
                  Transform.scale(
                    scale: 0.78,
                    child: Switch(
                      value: package.enabled,
                      onChanged: _busy
                          ? null
                          : (value) => _run(
                              () => widget.controller.setHubPackageSwitches(
                                package.id,
                                enabled: value,
                              ),
                            ),
                    ),
                  ),
                  PopupMenuButton<String>(
                    tooltip: appStrings.moreActions,
                    icon: Icon(Icons.more_horiz_rounded, color: _textSecondary),
                    onSelected: _onMenu,
                    itemBuilder: (context) => <PopupMenuEntry<String>>[
                      if (package.updatable) ...<PopupMenuEntry<String>>[
                        PopupMenuItem<String>(
                          value: 'update',
                          child: Text(
                            package.held != null
                                ? appStrings.hubReviewUpdate
                                : appStrings.hubUpdateNow,
                          ),
                        ),
                        CheckedPopupMenuItem<String>(
                          value: 'auto',
                          checked: package.autoUpdate,
                          child: Text(appStrings.hubAutoUpdate),
                        ),
                      ],
                      if (package.hasSettings)
                        PopupMenuItem<String>(
                          value: 'settings',
                          child: Text(appStrings.settings),
                        ),
                      if (package.source.startsWith('https://'))
                        PopupMenuItem<String>(
                          value: 'source',
                          child: Text(appStrings.hubViewSource),
                        ),
                      const PopupMenuDivider(),
                      PopupMenuItem<String>(
                        value: 'remove',
                        child: Text(
                          appStrings.delete,
                          style: TextStyle(color: _danger),
                        ),
                      ),
                    ],
                  ),
                  AnimatedRotation(
                    turns: _isExpanded ? 0.5 : 0,
                    duration: const Duration(milliseconds: 180),
                    child: Icon(Icons.expand_more_rounded, color: _textMuted),
                  ),
                  const SizedBox(width: 6),
                ],
              ),
            ),
          ),
          if (_busy) const LinearProgressIndicator(minHeight: 2),
          AnimatedSize(
            duration: const Duration(milliseconds: 200),
            curve: Curves.easeOut,
            alignment: Alignment.topCenter,
            child: !_isExpanded
                ? const SizedBox(width: double.infinity)
                : DecoratedBox(
                    decoration: BoxDecoration(
                      border: Border(top: BorderSide(color: _border)),
                    ),
                    child: _buildExpanded(),
                  ),
          ),
        ],
      ),
    );
  }

  Widget _buildExpanded() {
    final package = _package;
    return LayoutBuilder(
      builder: (context, constraints) {
        final columns = constraints.maxWidth >= 720 ? 2 : 1;
        final width = (constraints.maxWidth - 12) / columns;
        return Padding(
          padding: const EdgeInsets.fromLTRB(6, 6, 6, 8),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              if (package.description.isNotEmpty)
                Padding(
                  padding: const EdgeInsets.fromLTRB(8, 4, 8, 6),
                  child: Text(
                    package.description,
                    style: TextStyle(color: _textSecondary, fontSize: 12.5),
                  ),
                ),
              if (package.mcpServers > 0)
                Padding(
                  padding: const EdgeInsets.fromLTRB(8, 2, 8, 6),
                  child: Text(
                    appStrings.hubAddsServers(package.mcpServers),
                    style: TextStyle(color: _textMuted, fontSize: 12),
                  ),
                ),
              Wrap(
                children: <Widget>[
                  for (final skill in widget.skills)
                    SizedBox(
                      width: width,
                      child: _SkillLibraryRow(
                        controller: widget.controller,
                        skill: skill,
                      ),
                    ),
                ],
              ),
            ],
          ),
        );
      },
    );
  }
}

/// Updates one package. An update that scans riskier is held; the person
/// reviews it in the same sheet an install uses.
Future<void> _updateHubPackage(
  BuildContext context,
  NeoAgentController controller,
  HubPackage package,
) async {
  if (package.held != null) {
    return _reviewHeldUpdate(context, controller, package);
  }
  final result = await controller.updateHubPackage(package.id);
  if (!context.mounted) return;
  if (result.held) {
    return _reviewHeldUpdate(context, controller, result.package);
  }
  ScaffoldMessenger.of(context).showSnackBar(
    SnackBar(
      content: Text(
        result.status == 'updated'
            ? appStrings.hubPackageUpdated(package.name)
            : appStrings.hubPackageCurrent(package.name),
      ),
    ),
  );
}

Future<void> _reviewHeldUpdate(
  BuildContext context,
  NeoAgentController controller,
  HubPackage package,
) {
  final held = package.held;
  if (held == null) return Future<void>.value();
  return showDialog<void>(
    context: context,
    builder: (_) => _HubReviewDialog(
      controller: controller,
      update: true,
      load: () async => _HubReview(
        token: '',
        name: package.name,
        source: package.source,
        tier: package.tier,
        revision: held.revision,
        scan: held.scan,
        skills: const <String>[],
        servers: const <HubPluginServer>[],
        hasSettings: false,
        replaces: '',
      ),
      confirm: (_) async =>
          (await controller.updateHubPackage(package.id, accept: true)).skipped,
    ),
  );
}

/// Fetches and scans a package from any source, then shows what it adds and
/// what the scanner found; installs once the person confirms.
Future<void> _installFromHub(
  BuildContext context,
  NeoAgentController controller,
  Future<HubInspection> Function() inspect,
) {
  return showDialog<void>(
    context: context,
    builder: (_) => _HubReviewDialog(
      controller: controller,
      load: () async {
        final inspection = await inspect();
        final package = inspection.package;
        final replaced = controller.hubPackages
            .where((installed) => installed.id == inspection.replaces)
            .firstOrNull;
        return _HubReview(
          token: inspection.token,
          name: package.name,
          source: package.source,
          tier: package.tier,
          revision: package.revision,
          scan: package.scan,
          skills: inspection.skills,
          servers: inspection.servers,
          routines: inspection.routines,
          hasSettings: inspection.hasSettings,
          replaces: replaced?.name ?? '',
        );
      },
      confirm: (review) => controller.installHub(review.token, accept: true),
    ),
  );
}

/// Asks for a git or skills.sh link, then installs from it.
Future<void> _openHubLinkInstall(
  BuildContext context,
  NeoAgentController controller,
) async {
  final link = await showDialog<String>(
    context: context,
    builder: (_) => _ToolsTextPrompt(
      title: appStrings.hubInstallFromLink,
      subtitle: appStrings.hubInstallFromLinkSubtitle,
      badge: _ToolIconTile(
        color: _accent,
        child: Icon(Icons.link_rounded, size: 22, color: _accent),
      ),
      submitLabel: appStrings.hubCheckPackage,
      hintText: 'https://github.com/owner/repo',
      helperText: appStrings.hubInstallFromLinkHelp,
      monospace: true,
    ),
  );
  if (link == null || !context.mounted) return;
  await _installFromHub(
    context,
    controller,
    () => controller.inspectHubSource(link),
  );
}

/// Picks a zip of skill folders, then installs it.
Future<void> _openHubUpload(
  BuildContext context,
  NeoAgentController controller,
) async {
  final picked = await FilePicker.platform.pickFiles(
    type: FileType.custom,
    allowedExtensions: const <String>['zip'],
    withData: true,
  );
  final file = picked?.files.firstOrNull;
  final bytes = file?.bytes;
  if (file == null || !context.mounted) return;
  if (bytes == null) {
    _showFormError(context, appStrings.skillLibraryUnreadable);
    return;
  }
  await _installFromHub(
    context,
    controller,
    () => controller.inspectHubArchive(filename: file.name, bytes: bytes),
  );
}

/// What the review sheet shows about a package before it goes in.
class _HubReview {
  const _HubReview({
    required this.token,
    required this.name,
    required this.source,
    required this.tier,
    required this.revision,
    required this.scan,
    required this.skills,
    required this.servers,
    this.routines = const <HubRoutinePlan>[],
    required this.hasSettings,
    required this.replaces,
  });

  /// The staged install, empty for an update.
  final String token;
  final String name;
  final String source;
  final String tier;
  final String revision;
  final ScanReport scan;
  final List<String> skills;
  final List<HubPluginServer> servers;
  final List<HubRoutinePlan> routines;
  final bool hasSettings;

  /// The installed package this one replaces, by name, or empty.
  final String replaces;
}

enum _HubReviewStage { loading, review, installing, done }

/// The one sheet installs and held updates share: what the package adds, the
/// scanner's verdict with every finding, and the confirm button. A high-risk
/// package installs only after an explicit "Install anyway".
class _HubReviewDialog extends StatefulWidget {
  const _HubReviewDialog({
    required this.controller,
    required this.load,
    required this.confirm,
    this.update = false,
  });

  final NeoAgentController controller;
  final Future<_HubReview> Function() load;
  /// Installs or updates; pressing the button accepts the report shown.
  final Future<List<HubSkipped>> Function(_HubReview review) confirm;
  final bool update;

  @override
  State<_HubReviewDialog> createState() => _HubReviewDialogState();
}

class _HubReviewDialogState extends State<_HubReviewDialog> {
  _HubReviewStage _stage = _HubReviewStage.loading;
  _HubReview? _review;
  List<HubSkipped> _skipped = const <HubSkipped>[];
  String _error = '';

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final review = await widget.load();
      if (!mounted) return;
      setState(() {
        _review = review;
        _stage = _HubReviewStage.review;
      });
    } catch (error) {
      if (mounted) {
        setState(() => _error = widget.controller.friendlyErrorMessage(error));
      }
    }
  }

  Future<void> _confirm() async {
    final review = _review!;
    setState(() {
      _stage = _HubReviewStage.installing;
      _error = '';
    });
    try {
      final skipped = await widget.confirm(review);
      if (!mounted) return;
      if (skipped.isEmpty) {
        Navigator.of(context).pop();
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text(
              widget.update
                  ? appStrings.hubPackageUpdated(review.name)
                  : appStrings.hubInstalled(review.name),
            ),
          ),
        );
        return;
      }
      setState(() {
        _skipped = skipped;
        _stage = _HubReviewStage.done;
      });
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _stage = _HubReviewStage.review;
        _error = widget.controller.friendlyErrorMessage(error);
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final review = _review;
    final busy = _stage == _HubReviewStage.installing;
    final high = review?.scan.risk == ScanRisk.high;
    final label = widget.update
        ? (high ? appStrings.hubUpdateAnyway : appStrings.hubUpdateNow)
        : (high ? appStrings.hubInstallAnyway : appStrings.install);
    return _IntegrationDialog(
      width: 640,
      title: review?.name ?? appStrings.hubChecking,
      subtitle: review == null ? null : _hubSourceLabel(review.source),
      badge: review == null
          ? null
          : _ToolLetterBadge(name: review.name, size: 38),
      error: _error,
      onClose: busy ? null : () => Navigator.of(context).pop(),
      actions: <Widget>[
        if (_stage == _HubReviewStage.done)
          FilledButton(
            onPressed: () => Navigator.of(context).pop(),
            child: Text(appStrings.done),
          )
        else if (review != null) ...<Widget>[
          TextButton(
            onPressed: busy ? null : () => Navigator.of(context).pop(),
            child: Text(appStrings.cancel),
          ),
          FilledButton(
            style: high
                ? FilledButton.styleFrom(
                    backgroundColor: _danger,
                    foregroundColor: Colors.white,
                  )
                : null,
            onPressed: busy ? null : _confirm,
            child: _IntegrationBusyLabel(busy: busy, label: label),
          ),
        ],
      ],
      body: switch (_stage) {
        _HubReviewStage.loading => <Widget>[
          if (_error.isEmpty) ...<Widget>[
            const LinearProgressIndicator(minHeight: 2),
            const SizedBox(height: 12),
            Text(
              appStrings.hubCheckingFiles,
              style: TextStyle(color: _textSecondary, fontSize: 13),
            ),
          ],
        ],
        _HubReviewStage.done => _buildSkipped(review!),
        _ => _buildReview(review!),
      },
    );
  }

  List<Widget> _buildReview(_HubReview review) {
    final findings = <ScanFinding>[...review.scan.findings]
      ..sort((a, b) => b.severity.index.compareTo(a.severity.index));
    return <Widget>[
      Wrap(
        spacing: 6,
        runSpacing: 6,
        children: <Widget>[
          ?_hubTierTag(review.tier),
          if (review.revision.isNotEmpty)
            _ToolTag(
              label: review.revision.length > 7
                  ? review.revision.substring(0, 7)
                  : review.revision,
              color: _textMuted,
              icon: Icons.commit_rounded,
            ),
        ],
      ),
      const SizedBox(height: 14),
      _HubRiskBanner(scan: review.scan, update: widget.update),
      if (review.replaces.isNotEmpty) ...<Widget>[
        const SizedBox(height: 10),
        _IntegrationHint(appStrings.hubReplaces(review.replaces)),
      ],
      if (review.skills.isNotEmpty ||
          review.servers.isNotEmpty ||
          review.routines.isNotEmpty)
        _TaskEditorSectionLabel(appStrings.hubWhatItAdds),
      Wrap(
        spacing: 6,
        runSpacing: 6,
        children: <Widget>[
          for (final skill in review.skills.take(24))
            _ToolTag(label: skill, color: _accentAlt),
          if (review.skills.length > 24)
            _ToolTag(
              label: '+${review.skills.length - 24}',
              color: _textMuted,
            ),
        ],
      ),
      for (final server in review.servers) ...<Widget>[
        const SizedBox(height: 8),
        Row(
          children: <Widget>[
            Icon(Icons.dns_outlined, size: 16, color: _textMuted),
            const SizedBox(width: 8),
            Expanded(
              child: Text.rich(
                TextSpan(
                  children: <InlineSpan>[
                    TextSpan(
                      text: '${server.name}  ',
                      style: TextStyle(
                        color: _textPrimary,
                        fontWeight: FontWeight.w600,
                        fontSize: 13,
                      ),
                    ),
                    TextSpan(
                      text: server.url,
                      style: _monoStyle(size: 11.5, color: _textMuted),
                    ),
                  ],
                ),
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
              ),
            ),
            _ToolTag(label: _mcpAuthLabel(server.auth), color: _accentAlt),
          ],
        ),
      ],
      for (final routine in review.routines) ...<Widget>[
        const SizedBox(height: 8),
        _HubRoutineRow(routine: routine),
      ],
      if (review.hasSettings) ...<Widget>[
        const SizedBox(height: 8),
        Row(
          children: <Widget>[
            Icon(Icons.tune_rounded, size: 16, color: _textMuted),
            const SizedBox(width: 8),
            Text(
              appStrings.hubHasSettings,
              style: TextStyle(color: _textSecondary, fontSize: 13),
            ),
          ],
        ),
      ],
      if (review.scan.hosts.isNotEmpty) ...<Widget>[
        const SizedBox(height: 18),
        _TaskEditorSectionLabel(appStrings.hubContactsHosts),
        Wrap(
          spacing: 6,
          runSpacing: 6,
          children: <Widget>[
            for (final host in review.scan.hosts)
              _ToolTag(label: host, color: _textSecondary),
          ],
        ),
      ],
      if (findings.isNotEmpty) ...<Widget>[
        const SizedBox(height: 18),
        _TaskEditorSectionLabel(appStrings.hubFindings(findings.length)),
        for (final finding in findings) _HubFindingRow(finding: finding),
      ],
    ];
  }

  List<Widget> _buildSkipped(_HubReview review) {
    return <Widget>[
      Row(
        children: <Widget>[
          Icon(Icons.check_circle_rounded, color: _success),
          const SizedBox(width: 10),
          Expanded(
            child: Text(
              widget.update
                  ? appStrings.hubPackageUpdated(review.name)
                  : appStrings.hubInstalled(review.name),
              style: TextStyle(
                color: _textPrimary,
                fontWeight: FontWeight.w700,
                fontSize: 15,
              ),
            ),
          ),
        ],
      ),
      const SizedBox(height: 18),
      _TaskEditorSectionLabel(appStrings.skillLibrarySkippedTitle),
      for (final item in _skipped)
        Padding(
          padding: const EdgeInsets.only(bottom: 6),
          child: Text.rich(
            TextSpan(
              children: <InlineSpan>[
                TextSpan(
                  text: '${item.name}  ',
                  style: _monoStyle(size: 12.5, color: _textPrimary),
                ),
                TextSpan(
                  text: item.reason,
                  style: TextStyle(color: _textSecondary, fontSize: 12.5),
                ),
              ],
            ),
          ),
        ),
    ];
  }
}

Color _scanRiskColor(ScanRisk risk) => switch (risk) {
  ScanRisk.high => _danger,
  ScanRisk.medium => _warning,
  ScanRisk.low => _info,
  ScanRisk.none => _success,
};

/// The scanner's verdict in one line, colored by how risky it looks.
class _HubRiskBanner extends StatelessWidget {
  const _HubRiskBanner({required this.scan, required this.update});

  final ScanReport scan;
  final bool update;

  @override
  Widget build(BuildContext context) {
    final color = _scanRiskColor(scan.risk);
    final count = scan.findings.length;
    final (icon, title, body) = switch (scan.risk) {
      ScanRisk.none => (
        Icons.verified_user_outlined,
        appStrings.hubRiskNoneTitle,
        appStrings.hubRiskNoneBody(scan.files),
      ),
      ScanRisk.low => (
        Icons.info_outline_rounded,
        appStrings.hubRiskLowTitle,
        appStrings.hubRiskLowBody(count),
      ),
      ScanRisk.medium => (
        Icons.report_outlined,
        appStrings.hubRiskMediumTitle,
        appStrings.hubRiskMediumBody(count, scan.files),
      ),
      ScanRisk.high => (
        Icons.gpp_bad_outlined,
        appStrings.hubRiskHighTitle,
        appStrings.hubRiskHighBody(count),
      ),
    };
    return Container(
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.08),
        borderRadius: BorderRadius.circular(AppRadius.card),
        border: Border.all(color: color.withValues(alpha: 0.4)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Icon(icon, color: color),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text(
                  title,
                  style: TextStyle(
                    color: _textPrimary,
                    fontWeight: FontWeight.w700,
                    fontSize: 14,
                  ),
                ),
                const SizedBox(height: 3),
                Text(
                  update ? '${appStrings.hubUpdateHeldBody} $body' : body,
                  style: TextStyle(
                    color: _textSecondary,
                    fontSize: 12.5,
                    height: 1.4,
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// A scanner rule in plain words.
String _scanRuleLabel(String code) => switch (code) {
  'secret_file_access' => appStrings.scanSecretFileAccess,
  'remote_code_execution' => appStrings.scanRemoteCodeExecution,
  'reverse_shell' => appStrings.scanReverseShell,
  'obfuscated_code' => appStrings.scanObfuscatedCode,
  'data_exfiltration' => appStrings.scanDataExfiltration,
  'suspicious_endpoint' => appStrings.scanSuspiciousEndpoint,
  'persistence' => appStrings.scanPersistence,
  'destructive_command' => appStrings.scanDestructiveCommand,
  'privilege_escalation' => appStrings.scanPrivilegeEscalation,
  'prompt_injection' => appStrings.scanPromptInjection,
  'embedded_credential' => appStrings.scanEmbeddedCredential,
  'encoded_blob' => appStrings.scanEncodedBlob,
  'binary_executable' => appStrings.scanBinaryExecutable,
  'unsafe_command_template' => appStrings.scanUnsafeCommandTemplate,
  'untrusted_dependency' => appStrings.scanUntrustedDependency,
  'path_escape' => appStrings.scanPathEscape,
  _ => code.replaceAll('_', ' '),
};

class _HubFindingRow extends StatelessWidget {
  const _HubFindingRow({required this.finding});

  final ScanFinding finding;

  @override
  Widget build(BuildContext context) {
    final color = _scanRiskColor(finding.severity);
    return Padding(
      padding: const EdgeInsets.only(bottom: 10),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Container(
            width: 8,
            height: 8,
            margin: const EdgeInsets.only(top: 5),
            decoration: BoxDecoration(shape: BoxShape.circle, color: color),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text(
                  _scanRuleLabel(finding.code),
                  style: TextStyle(
                    color: _textPrimary,
                    fontWeight: FontWeight.w600,
                    fontSize: 13,
                  ),
                ),
                if (finding.location.isNotEmpty)
                  Text(
                    finding.location,
                    style: _monoStyle(size: 11.5, color: _textMuted),
                  ),
                if (finding.excerpt.isNotEmpty) ...<Widget>[
                  const SizedBox(height: 4),
                  Container(
                    width: double.infinity,
                    padding: const EdgeInsets.symmetric(
                      horizontal: 10,
                      vertical: 7,
                    ),
                    decoration: BoxDecoration(
                      color: _bgSecondary,
                      borderRadius: BorderRadius.circular(AppRadius.tag),
                      border: Border.all(color: _border),
                    ),
                    child: SelectableText(
                      finding.excerpt,
                      maxLines: 3,
                      style: _monoStyle(size: 11.5, color: _textSecondary),
                    ),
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

/// A plugin's own settings panel, rendered from the A2UI surface it ships.
/// Whatever the panel's button sends, its form values are saved.
Future<void> _openHubSettings(
  BuildContext context,
  NeoAgentController controller,
  HubPackage package,
) {
  return showDialog<void>(
    context: context,
    builder: (_) =>
        _HubSettingsDialog(controller: controller, package: package),
  );
}

class _HubSettingsDialog extends StatefulWidget {
  const _HubSettingsDialog({required this.controller, required this.package});

  final NeoAgentController controller;
  final HubPackage package;

  @override
  State<_HubSettingsDialog> createState() => _HubSettingsDialogState();
}

class _HubSettingsDialogState extends State<_HubSettingsDialog> {
  HubSettings? _settings;
  bool _saving = false;
  String _error = '';

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final settings = await widget.controller.fetchHubSettings(
        widget.package.id,
      );
      if (mounted) setState(() => _settings = settings);
    } catch (error) {
      if (mounted) {
        setState(() => _error = widget.controller.friendlyErrorMessage(error));
      }
    }
  }

  Future<void> _save(Map<String, dynamic>? values) async {
    if (values == null) return;
    setState(() {
      _saving = true;
      _error = '';
    });
    try {
      await widget.controller.saveHubSettings(widget.package.id, values);
      if (!mounted) return;
      Navigator.of(context).pop();
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(appStrings.hubSettingsSaved)),
      );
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
    final settings = _settings;
    return _IntegrationDialog(
      title: widget.package.name,
      subtitle: appStrings.hubSettingsSubtitle,
      badge: _ToolLetterBadge(name: widget.package.name, size: 38),
      error: _error,
      onClose: _saving ? null : () => Navigator.of(context).pop(),
      body: <Widget>[
        if (settings == null && _error.isEmpty)
          const LinearProgressIndicator(minHeight: 2),
        if (settings != null)
          A2uiQuestion(
            createSurface: settings.surface,
            answered: _saving,
            fallback: Text(
              appStrings.hubSettingsUnavailable,
              style: TextStyle(color: _textSecondary),
            ),
            onAnswer: (_, values) => _save(values),
          ),
      ],
    );
  }
}

/// The registry's skill packs and plugins: categories, sorting and a kind
/// filter that appears once both kinds are listed.
class _HubDiscover extends StatefulWidget {
  const _HubDiscover({required this.controller, required this.query});

  final NeoAgentController controller;
  final String query;

  @override
  State<_HubDiscover> createState() => _HubDiscoverState();
}

class _HubDiscoverState extends State<_HubDiscover> {
  // The registry changes rarely; one fetch per session is enough.
  static List<HubCatalogPackage>? _cache;

  bool _loading = _cache == null;
  String? _error;
  String _category = '';
  String _kind = 'all';
  String? _sort;

  @override
  void initState() {
    super.initState();
    if (_cache == null) _load();
  }

  Future<void> _load() async {
    try {
      final packages = await widget.controller.fetchHubCatalog();
      _cache = packages;
      if (mounted) setState(() => _loading = false);
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _loading = false;
        _error = formatCaughtError(error);
      });
    }
  }

  bool _installed(HubCatalogPackage entry) => widget.controller.hubPackages.any(
    (package) =>
        package.registryId == entry.id || package.id == entry.installedId,
  );

  @override
  Widget build(BuildContext context) {
    final all = _cache ?? const <HubCatalogPackage>[];
    final query = widget.query.toLowerCase();
    final matching = all.where((entry) {
      return query.isEmpty ||
          <String>[
            entry.name,
            entry.description,
            entry.category,
            entry.author,
          ].any((field) => field.toLowerCase().contains(query));
    }).toList();
    final kinds = all.map((entry) => entry.kind).toSet();
    final starred = all.any((entry) => entry.stars > 0);
    final sorts = <String>[if (starred) 'stars', 'newest', 'updated'];
    final sort = sorts.contains(_sort) ? _sort! : sorts.first;
    final categories = _catalogCategories(
      matching.map((entry) => entry.category),
    );
    final category = categories.contains(_category) ? _category : '';
    final visible =
        matching.where((entry) {
          if (category.isNotEmpty && entry.category != category) return false;
          return _kind == 'all' || entry.kind == _kind;
        }).toList()..sort((a, b) {
          int byDate(DateTime? x, DateTime? y) =>
              (y ?? DateTime(0)).compareTo(x ?? DateTime(0));
          return switch (sort) {
            'stars' => b.stars.compareTo(a.stars),
            'newest' => byDate(a.createdAt, b.createdAt),
            _ => byDate(a.updatedAt, b.updatedAt),
          };
        });

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        _ToolsSectionBar(
          title: appStrings.hubDiscoverTitle,
          count: _loading ? null : visible.length,
          trailing: <Widget>[
            if (kinds.length > 1)
              _ToolsFilterMenu(
                icon: Icons.category_outlined,
                label: appStrings.hubKind,
                value: _kind,
                options: const <String>['all', 'plugin', 'skills'],
                optionLabel: (option) => switch (option) {
                  'plugin' => appStrings.hubKindPlugins,
                  'skills' => appStrings.hubKindSkillPacks,
                  _ => appStrings.all,
                },
                onSelected: (value) => setState(() => _kind = value),
              ),
            _ToolsFilterMenu(
              icon: Icons.sort_rounded,
              label: appStrings.hubSort,
              value: sort,
              options: sorts,
              optionLabel: (option) => switch (option) {
                'stars' => appStrings.hubSortStars,
                'newest' => appStrings.hubSortNewest,
                _ => appStrings.hubSortUpdated,
              },
              onSelected: (value) => setState(() => _sort = value),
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
        else if (visible.isEmpty)
          _ToolsQuietNote(
            icon: _error == null
                ? Icons.travel_explore_rounded
                : Icons.cloud_off_rounded,
            text: _error ?? appStrings.hubNoMatches,
          )
        else
          _ToolCardGrid(
            children: <Widget>[
              for (final entry in visible)
                _HubCatalogCard(
                  key: ValueKey<String>('hub:${entry.id}'),
                  controller: widget.controller,
                  entry: entry,
                  installed: _installed(entry),
                ),
            ],
          ),
      ],
    );
  }
}

class _HubCatalogCard extends StatelessWidget {
  const _HubCatalogCard({
    super.key,
    required this.controller,
    required this.entry,
    required this.installed,
  });

  final NeoAgentController controller;
  final HubCatalogPackage entry;
  final bool installed;

  @override
  Widget build(BuildContext context) {
    final tier = _hubTierTag(entry.tier);
    return _ToolCard(
      name: entry.name,
      onTap: () => _openExternalLink(entry.homepage),
      meta: Text(
        <String>[
          if (entry.author.isNotEmpty) entry.author,
          _catalogCategoryLabel(entry.category),
        ].join(' · '),
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
        style: TextStyle(color: _textMuted, fontSize: 12),
      ),
      trailing: installed
          ? _ToolTag(
              label: appStrings.skillsInstalled,
              color: _success,
              icon: Icons.check_rounded,
            )
          : _ToolCardButton(
              label: appStrings.skillsGet,
              onPressed: () => _installFromHub(
                context,
                controller,
                () => controller.inspectHubSource(entry.installSource),
              ),
            ),
      body: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          Text(
            entry.description.ifEmpty(appStrings.noDescription),
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: TextStyle(color: _textSecondary, fontSize: 12.5),
          ),
          const SizedBox(height: 6),
          Row(
            children: <Widget>[
              ?tier,
              if (entry.stars > 0) ...<Widget>[
                if (tier != null) const SizedBox(width: 8),
                Icon(Icons.star_rounded, size: 14, color: _textMuted),
                const SizedBox(width: 3),
                Text(
                  _formatInstallCount(entry.stars),
                  style: TextStyle(
                    color: _textSecondary,
                    fontSize: 12,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ],
            ],
          ),
        ],
      ),
    );
  }
}

/// One routine a plugin brings: its trigger and whether it goes in. A routine
/// goes in switched off, so the person looks at it before it runs.
class _HubRoutineRow extends StatelessWidget {
  const _HubRoutineRow({required this.routine});

  final HubRoutinePlan routine;

  @override
  Widget build(BuildContext context) {
    final (label, color) = switch (routine.status) {
      'ready' => (appStrings.hubRoutineReady, _accentAlt),
      'needs_account' => (appStrings.hubRoutineNeedsAccount, _warning),
      'exists' => (appStrings.hubRoutineExists, _textMuted),
      _ => (appStrings.hubRoutineInvalid, _danger),
    };
    final detail = <String>[
      routine.reason,
      routine.summary,
      _taskTriggerOptionForType(routine.triggerType).label,
    ].firstWhere((text) => text.isNotEmpty);
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        Padding(
          padding: const EdgeInsets.only(top: 2),
          child: Icon(Icons.event_repeat_rounded, size: 16, color: _textMuted),
        ),
        const SizedBox(width: 8),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Text(
                routine.name,
                style: TextStyle(
                  color: _textPrimary,
                  fontWeight: FontWeight.w600,
                  fontSize: 13,
                ),
              ),
              Text(
                detail,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: TextStyle(color: _textSecondary, fontSize: 12),
              ),
            ],
          ),
        ),
        const SizedBox(width: 8),
        _ToolTag(label: label, color: color),
      ],
    );
  }
}

/// Saves the agent's routines and the person's own skills as a plugin zip,
/// which the upload above installs on any NeoAgent.
Future<void> _exportHubSetup(
  BuildContext context,
  NeoAgentController controller,
) async {
  final messenger = ScaffoldMessenger.of(context);
  try {
    final file = await controller.exportHubSetup();
    final saved = await saveBytesFile(
      fileName: file.filename,
      bytes: file.bytes,
      mimeType: file.mimeType,
      dialogTitle: appStrings.hubExportSetup,
    );
    if (saved) {
      messenger.showSnackBar(
        SnackBar(content: Text(appStrings.hubExportSetupSaved)),
      );
    }
  } catch (error) {
    messenger.showSnackBar(
      SnackBar(content: Text(controller.friendlyErrorMessage(error))),
    );
  }
}
