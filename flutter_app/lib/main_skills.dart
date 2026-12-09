part of 'main.dart';

/// What the Discover section shows when nothing is typed: a skills.sh
/// leaderboard, or a topic that runs a skills.sh search.
class _SkillsShShelf {
  const _SkillsShShelf(this.id, {this.list, this.query});

  final String id;
  final String? list;

  /// The skills.sh search a topic runs. Searches stay in English: that is the
  /// language of the skills.sh catalogue.
  final String? query;

  String get key => list ?? 'q:$query';

  String get label => switch (id) {
    'popular' => appStrings.skillsShelfPopular,
    'trending' => appStrings.skillsShelfTrending,
    'documents' => appStrings.skillsTopicDocuments,
    'browser' => appStrings.skillsTopicBrowser,
    'research' => appStrings.skillsTopicResearch,
    'writing' => appStrings.skillsTopicWriting,
    'design' => appStrings.skillsTopicDesign,
    'coding' => appStrings.skillsTopicCoding,
    'data' => appStrings.skillsTopicData,
    _ => appStrings.skillsTopicMarketing,
  };
}

const List<_SkillsShShelf> _skillsShShelves = <_SkillsShShelf>[
  _SkillsShShelf('popular', list: 'popular'),
  _SkillsShShelf('trending', list: 'trending'),
  _SkillsShShelf('documents', query: 'documents'),
  _SkillsShShelf('browser', query: 'browser'),
  _SkillsShShelf('research', query: 'research'),
  _SkillsShShelf('writing', query: 'writing'),
  _SkillsShShelf('design', query: 'design'),
  _SkillsShShelf('coding', query: 'code review'),
  _SkillsShShelf('data', query: 'data analysis'),
  _SkillsShShelf('marketing', query: 'marketing'),
];

/// The Skills tab, the hub for everything the agent knows how to do:
/// installed packages and skills, then the registry's skill packs and
/// plugins, then skills.sh. A search covers all three.
class _SkillsTab extends StatefulWidget {
  const _SkillsTab({required this.controller, required this.query});

  final NeoAgentController controller;

  /// The Tools page search, trimmed. Matched case-insensitively.
  final String query;

  @override
  State<_SkillsTab> createState() => _SkillsTabState();
}

class _SkillsTabState extends State<_SkillsTab> {
  // Shelves already fetched this session, so switching tabs doesn't refetch.
  static final Map<String, List<SkillsShItem>> _shelfCache =
      <String, List<SkillsShItem>>{};

  String _status = 'all';
  String _source = 'all';
  _SkillsShShelf _shelf = _skillsShShelves.first;
  Timer? _debounce;
  int _request = 0;
  List<SkillsShItem> _results = const <SkillsShItem>[];
  bool _loading = false;
  String? _error;

  bool get _searching => widget.query.length >= 2;

  @override
  void initState() {
    super.initState();
    _reload();
    _loadHub();
  }

  /// Shows installed packages at once, then asks their sources for updates.
  Future<void> _loadHub() async {
    try {
      await widget.controller.refreshHub();
      await widget.controller.checkHubUpdates();
    } catch (_) {
      // Installed skills still show, as loose cards, without the hub.
    }
  }

  @override
  void didUpdateWidget(covariant _SkillsTab oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.query != widget.query) _reload();
  }

  @override
  void dispose() {
    _debounce?.cancel();
    super.dispose();
  }

  void _reload() {
    _debounce?.cancel();
    if (_searching) {
      final query = widget.query;
      setState(() {
        _loading = true;
        _error = null;
      });
      _debounce = Timer(
        const Duration(milliseconds: 350),
        () => _fetch(() => widget.controller.searchSkillsSh(query)),
      );
      return;
    }
    final shelf = _shelf;
    final cached = _shelfCache[shelf.key];
    if (cached != null) {
      setState(() {
        _request++;
        _results = cached;
        _loading = false;
        _error = null;
      });
      return;
    }
    setState(() {
      _results = const <SkillsShItem>[];
      _loading = true;
      _error = null;
    });
    _fetch(() async {
      final items = shelf.list != null
          ? await widget.controller.featuredSkillsSh(shelf.list!)
          : await widget.controller.searchSkillsSh(shelf.query!);
      _shelfCache[shelf.key] = items;
      return items;
    });
  }

  Future<void> _fetch(Future<List<SkillsShItem>> Function() load) async {
    final request = ++_request;
    try {
      final items = await load();
      if (!mounted || request != _request) return;
      setState(() {
        _results = items;
        _loading = false;
      });
    } catch (error) {
      if (!mounted || request != _request) return;
      setState(() {
        _results = const <SkillsShItem>[];
        _error = formatCaughtError(error);
        _loading = false;
      });
    }
  }

  void _selectShelf(_SkillsShShelf shelf) {
    if (shelf.key == _shelf.key) return;
    _shelf = shelf;
    _reload();
  }

  bool get _filtered => _status != 'all' || _source != 'all';

  bool _matchesQuery(List<String> fields) {
    final query = widget.query.toLowerCase();
    return query.isEmpty ||
        fields.any((field) => field.toLowerCase().contains(query));
  }

  List<SkillItem> _visibleSkills() {
    return widget.controller.skills.where((skill) {
      if (!_matchesQuery(<String>[
        skill.name,
        skill.description,
        skill.category,
        skill.source,
      ])) {
        return false;
      }
      switch (_status) {
        case 'active':
          if (!skill.enabled || skill.draft) return false;
        case 'draft':
          if (!skill.draft) return false;
        case 'disabled':
          if (skill.enabled) return false;
      }
      return _source == 'all' || skill.source == _source;
    }).toList();
  }

  @override
  Widget build(BuildContext context) {
    final controller = widget.controller;
    final skills = _visibleSkills();
    final packages = <HubPackage, List<SkillItem>>{};
    final bySlug = <String, HubPackage>{
      for (final package in controller.hubPackages) package.slug: package,
    };
    final loose = <SkillItem>[];
    for (final skill in skills) {
      final package = bySlug[skill.library];
      if (package == null) {
        loose.add(skill);
      } else {
        packages.putIfAbsent(package, () => <SkillItem>[]).add(skill);
      }
    }
    // A package with no matching skill still shows while nothing narrows the
    // list by skill, so a plugin that only brings servers stays reachable.
    if (!_filtered) {
      for (final package in controller.hubPackages) {
        if (!packages.containsKey(package) &&
            _matchesQuery(<String>[package.name, package.description])) {
          packages[package] = const <SkillItem>[];
        }
      }
    }
    final narrowed = widget.query.isNotEmpty || _filtered;
    final installedSources = <String>{
      for (final package in controller.hubPackages) package.source,
    };
    final installedBySkillsShId = <String, String>{
      for (final skill in controller.skills)
        if (skill.skillsShId.isNotEmpty) skill.skillsShId: skill.name,
    };

    return ListView(
      padding: const EdgeInsets.only(bottom: 24),
      children: <Widget>[
        _ToolsSectionBar(
          title: appStrings.skillsInstalled,
          count: packages.length + loose.length,
          trailing: <Widget>[
            _HubUpdateControls(controller: controller),
            _ToolsFilterMenu(
              icon: Icons.tune_rounded,
              label: appStrings.status,
              value: _status,
              options: const <String>['all', 'active', 'draft', 'disabled'],
              onSelected: (value) => setState(() => _status = value),
            ),
            _ToolsFilterMenu(
              icon: Icons.source_outlined,
              label: appStrings.source,
              value: _source,
              options: const <String>[
                'all',
                'built-in',
                'learned',
                'user',
                'skills.sh',
                'library',
              ],
              onSelected: (value) => setState(() => _source = value),
            ),
          ],
        ),
        if (packages.isEmpty && loose.isEmpty)
          _ToolsQuietNote(
            icon: Icons.auto_awesome_outlined,
            text: narrowed
                ? appStrings.noSkillsMatchTheseFilters
                : appStrings.skillsNoneInstalled,
          ),
        for (final entry in packages.entries) ...<Widget>[
          _HubPackageCard(
            key: ValueKey<String>('package:${entry.key.id}'),
            controller: controller,
            package: entry.key,
            skills: entry.value,
            expandedByDefault: narrowed && entry.value.isNotEmpty,
          ),
          const SizedBox(height: 10),
        ],
        if (loose.isNotEmpty)
          _ToolCardGrid(
            children: <Widget>[
              for (final skill in loose)
                _SkillCard(
                  key: ValueKey<String>('skill:${skill.name}'),
                  controller: controller,
                  skill: skill,
                ),
            ],
          ),
        const SizedBox(height: 32),
        _HubDiscover(controller: controller, query: widget.query),
        const SizedBox(height: 32),
        _ToolsSectionBar(
          title: _searching
              ? appStrings.skillsOnSkillsSh
              : appStrings.skillsDiscover,
          count: _loading ? null : _results.length,
          subtitle: 'skills.sh',
        ),
        if (!_searching) ...<Widget>[
          _ToolsChipBar<_SkillsShShelf>(
            options: _skillsShShelves,
            selected: _shelf,
            label: (shelf) => shelf.label,
            icon: (shelf) => switch (shelf.list) {
              'popular' => Icons.star_rounded,
              'trending' => Icons.trending_up_rounded,
              _ => null,
            },
            // Leaderboards first, then a hairline, then topics.
            dividerAfter: 2,
            onSelected: _selectShelf,
          ),
          const SizedBox(height: 14),
        ],
        if (_loading)
          const Padding(
            padding: EdgeInsets.symmetric(vertical: 12),
            child: LinearProgressIndicator(minHeight: 2),
          )
        else if (_results.isEmpty)
          _ToolsQuietNote(
            icon: _error == null
                ? Icons.travel_explore_rounded
                : Icons.cloud_off_rounded,
            text: _error ??
                (_searching
                    ? appStrings.noSkillsShMatches
                    : appStrings.skillsShHint),
          )
        else
          _ToolCardGrid(
            children: <Widget>[
              for (final item in _results)
                _SkillsShCard(
                  key: ValueKey<String>('sh:${item.id}'),
                  controller: controller,
                  item: item,
                  installed: installedSources.contains(item.hubSource),
                  installedName:
                      installedBySkillsShId[item.id] ??
                      (controller.skills.any(
                            (skill) => skill.name == item.installedName,
                          )
                          ? item.installedName
                          : ''),
                ),
            ],
          ),
      ],
    );
  }
}

/// Where a skill came from, in the words the card shows.
String _skillOriginLabel(SkillItem skill) {
  if (skill.library.isNotEmpty) return skill.library;
  if (skill.skillsShId.isNotEmpty) return 'skills.sh';
  if (skill.builtIn) return appStrings.skillOriginBuiltIn;
  return switch (skill.source) {
    'learned' => appStrings.skillOriginLearned,
    'user' || 'local' => appStrings.skillOriginYours,
    _ => skill.source,
  };
}

class _SkillCard extends StatelessWidget {
  const _SkillCard({super.key, required this.controller, required this.skill});

  final NeoAgentController controller;
  final SkillItem skill;

  @override
  Widget build(BuildContext context) {
    return _ToolCard(
      name: skill.name,
      dimmed: !skill.enabled,
      onTap: () => _openSkillDialog(context, controller, skill.name),
      meta: Row(
        children: <Widget>[
          Flexible(
            child: Text(
              '${_skillOriginLabel(skill)} · ${skill.category}',
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: TextStyle(color: _textMuted, fontSize: 12),
            ),
          ),
          if (skill.draft) ...<Widget>[
            const SizedBox(width: 6),
            _ToolTag(label: appStrings.draft, color: _warning),
          ],
        ],
      ),
      trailing: Transform.scale(
        scale: 0.78,
        child: Switch(
          value: skill.enabled,
          onChanged: (value) => _setSkillEnabled(context, controller, skill, value),
        ),
      ),
      body: Text(
        skill.description.ifEmpty(appStrings.noDescription),
        maxLines: 2,
        overflow: TextOverflow.ellipsis,
        style: TextStyle(color: _textSecondary, fontSize: 12.5, height: 1.35),
      ),
    );
  }
}

Future<void> _setSkillEnabled(
  BuildContext context,
  NeoAgentController controller,
  SkillItem skill,
  bool enabled,
) async {
  try {
    await controller.setSkillEnabled(skill.name, enabled);
  } catch (error) {
    if (context.mounted) {
      _showFormError(context, controller.friendlyErrorMessage(error));
    }
  }
}

/// A skills.sh skill. It installs through the hub like any package, after
/// the person has seen what the scanner found in it.
class _SkillsShCard extends StatelessWidget {
  const _SkillsShCard({
    super.key,
    required this.controller,
    required this.item,
    required this.installed,
    required this.installedName,
  });

  final NeoAgentController controller;
  final SkillsShItem item;

  /// The hub installed this skill.
  final bool installed;

  /// The local skill this one was installed as before the hub, or empty.
  final String installedName;

  bool get _isInstalled => installed || installedName.isNotEmpty;

  void _install(BuildContext context) {
    _installFromHub(
      context,
      controller,
      () => controller.inspectHubSource(item.hubSource),
    );
  }

  void _open(BuildContext context) {
    if (installedName.isNotEmpty) {
      _openSkillDialog(context, controller, installedName);
      return;
    }
    _openExternalLink('https://skills.sh/${item.id}');
  }

  @override
  Widget build(BuildContext context) {
    return _ToolCard(
      name: item.name,
      onTap: () => _open(context),
      meta: Text(
        item.source,
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
        style: _monoStyle(size: 11, color: _textMuted),
      ),
      trailing: _isInstalled
          ? _ToolCardButton(
              label: appStrings.open,
              primary: false,
              onPressed: () => _open(context),
            )
          : _ToolCardButton(
              label: appStrings.skillsGet,
              onPressed: () => _install(context),
            ),
      body: Row(
        children: <Widget>[
          if (item.installs != null) ...<Widget>[
            Icon(Icons.download_rounded, size: 14, color: _textMuted),
            const SizedBox(width: 4),
            Text(
              _formatInstallCount(item.installs!),
              style: TextStyle(
                color: _textSecondary,
                fontSize: 12,
                fontWeight: FontWeight.w600,
              ),
            ),
            const SizedBox(width: 10),
          ],
          if (item.official)
            _ToolTag(
              label: appStrings.skillsOfficial,
              color: _info,
              icon: Icons.verified_rounded,
            ),
          if (_isInstalled) ...<Widget>[
            if (item.official) const SizedBox(width: 6),
            _ToolTag(
              label: appStrings.skillsInstalled,
              color: _success,
              icon: Icons.check_rounded,
            ),
          ],
        ],
      ),
    );
  }
}

Future<void> _openSkillDialog(
  BuildContext context,
  NeoAgentController controller,
  String name,
) {
  return showDialog<void>(
    context: context,
    builder: (_) => _SkillDialog(controller: controller, skillName: name),
  );
}

/// One skill: its SKILL.md in a large editor, the on/off switch, and delete.
class _SkillDialog extends StatefulWidget {
  const _SkillDialog({required this.controller, required this.skillName});

  final NeoAgentController controller;
  final String skillName;

  @override
  State<_SkillDialog> createState() => _SkillDialogState();
}

class _SkillDialogState extends State<_SkillDialog> {
  final TextEditingController _content = TextEditingController();
  String _saved = '';
  bool _loading = true;
  bool _saving = false;
  bool _deleting = false;
  String _error = '';

  bool get _dirty => !_loading && _content.text != _saved;
  bool get _busy => _saving || _deleting;

  @override
  void initState() {
    super.initState();
    _content.addListener(() => setState(() {}));
    _load();
  }

  @override
  void dispose() {
    _content.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final document = await widget.controller.fetchSkillDocument(
        widget.skillName,
      );
      _saved = document.content;
      _content.text = document.content;
    } catch (error) {
      _error = widget.controller.friendlyErrorMessage(error);
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  Future<void> _save() async {
    final content = _content.text;
    setState(() {
      _saving = true;
      _error = '';
    });
    try {
      await widget.controller.saveSkillContent(
        name: widget.skillName,
        content: content,
      );
      _saved = content;
    } catch (error) {
      _error = widget.controller.friendlyErrorMessage(error);
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  Future<void> _delete(SkillItem skill) async {
    final confirmed = await _confirmIntegrationAction(
      context,
      title: appStrings.deleteSkill,
      body: skill.builtIn
          ? appStrings.skillBuiltInDeleteBody(skill.name)
          : appStrings.arg1WillBeRemovedPermanently(skill.name),
      confirmLabel: appStrings.delete,
    );
    if (!confirmed || !mounted) return;
    setState(() {
      _deleting = true;
      _error = '';
    });
    final messenger = ScaffoldMessenger.of(context);
    try {
      await widget.controller.deleteSkill(skill.name);
      if (!mounted) return;
      Navigator.of(context).pop();
      messenger.showSnackBar(
        SnackBar(content: Text(appStrings.deletedArg1(skill.name))),
      );
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _deleting = false;
        _error = widget.controller.friendlyErrorMessage(error);
      });
    }
  }

  /// Leaving with unsaved edits asks first.
  Future<void> _close() async {
    if (_dirty) {
      final discard = await _confirmIntegrationAction(
        context,
        title: appStrings.skillDiscardTitle,
        body: appStrings.skillDiscardBody(widget.skillName),
        confirmLabel: appStrings.discard,
      );
      if (!discard || !mounted) return;
    }
    Navigator.of(context).pop();
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: widget.controller,
      builder: (context, _) {
        final skill = widget.controller.skills
            .where((item) => item.name == widget.skillName)
            .firstOrNull;
        final editorHeight = (MediaQuery.sizeOf(context).height * 0.58)
            .clamp(240.0, 640.0);
        return PopScope(
          canPop: !_dirty && !_busy,
          onPopInvokedWithResult: (didPop, _) {
            if (!didPop && !_busy) _close();
          },
          child: _IntegrationDialog(
            width: 880,
            title: widget.skillName,
            badge: _ToolLetterBadge(name: widget.skillName, size: 38),
            subtitle: skill == null
                ? appStrings.thisSkillIsNoLongerInstalled
                : '${_skillOriginLabel(skill)} · ${skill.category}${skill.draft ? ' · ${appStrings.draft}' : ''}',
            error: _error,
            onClose: _busy ? null : _close,
            leading: skill == null
                ? null
                : _IntegrationDangerButton(
                    label: appStrings.delete,
                    onPressed: _busy ? null : () => _delete(skill),
                  ),
            actions: <Widget>[
              if (skill != null)
                Row(
                  mainAxisSize: MainAxisSize.min,
                  children: <Widget>[
                    Text(
                      skill.enabled ? appStrings.on : appStrings.off,
                      style: TextStyle(
                        color: _textSecondary,
                        fontSize: 13,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    Switch(
                      value: skill.enabled,
                      onChanged: _busy
                          ? null
                          : (value) => _setSkillEnabled(
                              context,
                              widget.controller,
                              skill,
                              value,
                            ),
                    ),
                    const SizedBox(width: 4),
                  ],
                ),
              FilledButton(
                onPressed: _dirty && !_busy && skill != null ? _save : null,
                child: _IntegrationBusyLabel(
                  busy: _saving,
                  label: appStrings.save,
                ),
              ),
            ],
            body: <Widget>[
              if (skill != null && skill.description.isNotEmpty) ...<Widget>[
                Text(
                  skill.description,
                  style: TextStyle(
                    color: _textSecondary,
                    fontSize: 13.5,
                    height: 1.45,
                  ),
                ),
                const SizedBox(height: 14),
              ],
              if (skill?.builtIn == true)
                _IntegrationHint(
                  appStrings.skillBuiltInEditHint,
                ),
              SizedBox(
                height: editorHeight,
                child: _loading
                    ? const Center(child: CircularProgressIndicator())
                    : TextField(
                        controller: _content,
                        enabled: !_busy && skill != null,
                        expands: true,
                        maxLines: null,
                        textAlignVertical: TextAlignVertical.top,
                        style: _monoStyle(size: 12.5, color: _textPrimary)
                            .copyWith(height: 1.5),
                        decoration: InputDecoration(
                          hintText: appStrings.skillContent,
                          contentPadding: const EdgeInsets.all(14),
                        ),
                      ),
              ),
            ],
          ),
        );
      },
    );
  }
}

/// A new skill written by hand: a file name and the SKILL.md content.
Future<void> _openCreateSkill(
  BuildContext context,
  NeoAgentController controller,
) {
  return showDialog<void>(
    context: context,
    builder: (_) => _CreateSkillDialog(controller: controller),
  );
}

class _CreateSkillDialog extends StatefulWidget {
  const _CreateSkillDialog({required this.controller});

  final NeoAgentController controller;

  @override
  State<_CreateSkillDialog> createState() => _CreateSkillDialogState();
}

class _CreateSkillDialogState extends State<_CreateSkillDialog> {
  final TextEditingController _name = TextEditingController();
  final TextEditingController _content = TextEditingController(
    text: appStrings.nameNewSkillDescriptionDescribeWhat,
  );
  bool _saving = false;
  String _error = '';

  @override
  void dispose() {
    _name.dispose();
    _content.dispose();
    super.dispose();
  }

  Future<void> _create() async {
    final filename = _name.text.trim();
    if (filename.isEmpty) {
      setState(() => _error = appStrings.pleaseEnterAFilename);
      return;
    }
    setState(() {
      _saving = true;
      _error = '';
    });
    try {
      await widget.controller.createSkill(
        filename: filename,
        content: _content.text,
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
    final editorHeight = (MediaQuery.sizeOf(context).height * 0.5)
        .clamp(220.0, 560.0);
    return _IntegrationDialog(
      width: 880,
      title: appStrings.newSkill2,
      error: _error,
      onClose: _saving ? null : () => Navigator.of(context).pop(),
      actions: <Widget>[
        FilledButton(
          onPressed: _saving ? null : _create,
          child: _IntegrationBusyLabel(busy: _saving, label: appStrings.create),
        ),
      ],
      body: <Widget>[
        TextField(
          controller: _name,
          autofocus: true,
          enabled: !_saving,
          decoration: InputDecoration(
            labelText: appStrings.filename,
            isDense: true,
          ),
        ),
        const SizedBox(height: 12),
        SizedBox(
          height: editorHeight,
          child: TextField(
            controller: _content,
            enabled: !_saving,
            expands: true,
            maxLines: null,
            textAlignVertical: TextAlignVertical.top,
            style: _monoStyle(size: 12.5, color: _textPrimary)
                .copyWith(height: 1.5),
            decoration: const InputDecoration(
              contentPadding: EdgeInsets.all(14),
            ),
          ),
        ),
      ],
    );
  }
}

/// One skill inside an expanded package card.
class _SkillLibraryRow extends StatelessWidget {
  const _SkillLibraryRow({required this.controller, required this.skill});

  final NeoAgentController controller;
  final SkillItem skill;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      borderRadius: BorderRadius.circular(AppRadius.tag),
      onTap: () => _openSkillDialog(context, controller, skill.name),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(8, 6, 0, 6),
        child: Row(
          children: <Widget>[
            Expanded(
              child: AnimatedOpacity(
                duration: const Duration(milliseconds: 160),
                opacity: skill.enabled ? 1 : 0.55,
                child: Row(
                  children: <Widget>[
                    _ToolLetterBadge(name: skill.name, size: 26),
                    const SizedBox(width: 10),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        mainAxisSize: MainAxisSize.min,
                        children: <Widget>[
                          Text(
                            skill.name,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: TextStyle(
                              fontSize: 13.5,
                              fontWeight: FontWeight.w600,
                              color: _textPrimary,
                            ),
                          ),
                          Text(
                            skill.description.ifEmpty(appStrings.noDescription),
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            style: TextStyle(color: _textMuted, fontSize: 12),
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ),
            Transform.scale(
              scale: 0.7,
              child: Switch(
                value: skill.enabled,
                onChanged: (value) =>
                    _setSkillEnabled(context, controller, skill, value),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
