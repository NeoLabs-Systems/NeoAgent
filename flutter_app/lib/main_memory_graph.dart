part of 'main.dart';

// ---------------------------------------------------------------------------
// Memory map on the memory page: the map, fullscreen, and the details of a
// selected entity. The map itself is in main_memory_graph_canvas.dart.
// ---------------------------------------------------------------------------

String _entityKindLabel(String kind) {
  switch (kind) {
    case 'domain':
      return appStrings.entityKindDomain;
    case 'email':
      return appStrings.entityKindEmail;
    case 'url':
      return appStrings.entityKindLink;
    case 'file':
      return appStrings.entityKindFile;
    case 'acronym':
      return appStrings.entityKindAcronym;
    case 'identifier':
      return appStrings.entityKindIdentifier;
    case 'version':
      return appStrings.entityKindVersion;
    default:
      return appStrings.entityKindConcept;
  }
}

class _MemoryMapSection extends StatefulWidget {
  const _MemoryMapSection({
    required this.controller,
    required this.selectedEntity,
    required this.onEntitySelected,
  });

  final NeoAgentController controller;
  final MemoryEntity? selectedEntity;
  final ValueChanged<MemoryEntity?> onEntitySelected;

  @override
  State<_MemoryMapSection> createState() => _MemoryMapSectionState();
}

class _MemoryMapSectionState extends State<_MemoryMapSection> {
  static const int _entityLimit = 120;

  MemoryGraph? _graph;
  Object? _error;
  Object? _requested;

  @override
  void initState() {
    super.initState();
    unawaited(_loadIfChanged());
  }

  @override
  void didUpdateWidget(_MemoryMapSection oldWidget) {
    super.didUpdateWidget(oldWidget);
    unawaited(_loadIfChanged());
  }

  Future<void> _loadIfChanged() async {
    final controller = widget.controller;
    final stats = controller.memoryOverview.stats;
    final wanted = (controller.selectedAgentId, stats.entities, stats.active);
    if (wanted == _requested) return;
    _requested = wanted;
    try {
      final graph = await controller.fetchMemoryGraph(limit: _entityLimit);
      if (!mounted || wanted != _requested) return;
      setState(() {
        _graph = graph;
        _error = null;
      });
    } catch (error) {
      if (!mounted || wanted != _requested) return;
      setState(() => _error = error);
    }
  }

  void _toggle(MemoryEntity entity) => widget.onEntitySelected(
    entity.id == widget.selectedEntity?.id ? null : entity,
  );

  Future<void> _openFullscreen(MemoryGraph graph) async {
    await Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (context) => _MemoryMapPage(
          controller: widget.controller,
          graph: graph,
          initialSelection: widget.selectedEntity,
          onEntitySelected: widget.onEntitySelected,
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final graph = _graph;
    final selected = widget.selectedEntity;
    final screen = MediaQuery.sizeOf(context);
    final height = math
        .min(screen.height * 0.72, screen.width)
        .clamp(340.0, 860.0);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        Row(
          children: <Widget>[
            Expanded(child: _SectionTitle(appStrings.knowledgeGraph)),
            if (selected != null)
              TextButton.icon(
                onPressed: () => widget.onEntitySelected(null),
                icon: const Icon(Icons.close, size: 16),
                label: Text(appStrings.clearFilter),
              ),
            IconButton(
              tooltip: appStrings.openFullscreen,
              icon: const Icon(Icons.open_in_full, size: 18),
              onPressed: graph == null ? null : () => _openFullscreen(graph),
            ),
          ],
        ),
        const SizedBox(height: 8),
        SizedBox(
          height: height,
          child: graph == null
              ? _GraphPlaceholder(error: _error)
              : _MemoryMapCanvas(
                  controller: widget.controller,
                  graph: graph,
                  selectedId: selected?.id,
                  onEntityTap: _toggle,
                ),
        ),
        if (graph != null && selected != null) ...<Widget>[
          const SizedBox(height: 14),
          _EntityInspector(
            entity: selected,
            neighbors: _graphNeighbors(graph, selected.id),
            onSelect: _toggle,
          ),
        ],
      ],
    );
  }
}

class _GraphPlaceholder extends StatelessWidget {
  const _GraphPlaceholder({this.error});

  final Object? error;

  @override
  Widget build(BuildContext context) {
    return DecoratedBox(
      decoration: _graphSurfaceDecoration(),
      child: Center(
        child: error == null
            ? const CircularProgressIndicator()
            : Text(
                _formatCaughtError(error!),
                style: TextStyle(color: _textSecondary),
              ),
      ),
    );
  }
}

BoxDecoration _graphSurfaceDecoration() => BoxDecoration(
  gradient: RadialGradient(
    radius: 1.1,
    colors: <Color>[
      Color.alphaBlend(_accent.withValues(alpha: 0.06), _bgSecondary),
      _bgPrimary,
    ],
  ),
  borderRadius: BorderRadius.circular(16),
  border: Border.all(color: _border),
);

class _MemoryMapPage extends StatefulWidget {
  const _MemoryMapPage({
    required this.controller,
    required this.graph,
    required this.initialSelection,
    required this.onEntitySelected,
  });

  final NeoAgentController controller;
  final MemoryGraph graph;
  final MemoryEntity? initialSelection;
  final ValueChanged<MemoryEntity?> onEntitySelected;

  @override
  State<_MemoryMapPage> createState() => _MemoryMapPageState();
}

class _MemoryMapPageState extends State<_MemoryMapPage> {
  late MemoryEntity? _selected = widget.initialSelection;

  void _toggle(MemoryEntity entity) {
    setState(() => _selected = entity.id == _selected?.id ? null : entity);
    widget.onEntitySelected(_selected);
  }

  @override
  Widget build(BuildContext context) {
    final selected = _selected;
    return Scaffold(
      backgroundColor: _bgPrimary,
      appBar: AppBar(title: Text(appStrings.knowledgeGraph)),
      body: SafeArea(
        child: Padding(
          padding: const EdgeInsets.fromLTRB(12, 0, 12, 12),
          child: LayoutBuilder(
            builder: (context, constraints) => Column(
              children: <Widget>[
                Expanded(
                  child: _MemoryMapCanvas(
                    controller: widget.controller,
                    fillsPage: true,
                    graph: widget.graph,
                    selectedId: selected?.id,
                    onEntityTap: _toggle,
                  ),
                ),
                if (selected != null) ...<Widget>[
                  const SizedBox(height: 12),
                  ConstrainedBox(
                    constraints: BoxConstraints(
                      maxHeight: constraints.maxHeight * 0.4,
                    ),
                    child: SingleChildScrollView(
                      primary: false,
                      child: _EntityInspector(
                        entity: selected,
                        neighbors: _graphNeighbors(widget.graph, selected.id),
                        onSelect: _toggle,
                      ),
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _EntityInspector extends StatelessWidget {
  const _EntityInspector({
    required this.entity,
    required this.neighbors,
    required this.onSelect,
  });

  final MemoryEntity entity;
  final List<({MemoryEntity entity, int weight})> neighbors;
  final ValueChanged<MemoryEntity> onSelect;

  @override
  Widget build(BuildContext context) {
    final lastSeen = entity.lastSeenAt;
    return _PanelSurface(
      padding: const EdgeInsets.all(14),
      borderRadius: BorderRadius.circular(14),
      fillColor: _bgCard.withValues(alpha: 0.86),
      borderColor: _borderLight,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Wrap(
            spacing: 8,
            runSpacing: 8,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: <Widget>[
              Text(
                entity.name,
                style: TextStyle(
                  color: _textPrimary,
                  fontSize: 16,
                  fontWeight: FontWeight.w700,
                ),
              ),
              _MetaPill(
                label: _entityKindLabel(entity.kind),
                icon: Icons.category_outlined,
              ),
              _MetaPill(
                label: appStrings.mentionsArg1(entity.mentionCount),
                icon: Icons.notes_outlined,
              ),
              if (lastSeen != null)
                _MetaPill(
                  label: appStrings.lastSeenArg1(_relativeTime(lastSeen)),
                  icon: Icons.schedule_outlined,
                ),
            ],
          ),
          const SizedBox(height: 12),
          Text(
            appStrings.linkedEntities,
            style: TextStyle(
              color: _textSecondary,
              fontSize: 12,
              fontWeight: FontWeight.w600,
            ),
          ),
          const SizedBox(height: 6),
          if (neighbors.isEmpty)
            Text(
              appStrings.noLinkedEntities,
              style: TextStyle(color: _textMuted, fontSize: 12),
            )
          else
            Wrap(
              spacing: 6,
              runSpacing: 6,
              children: neighbors
                  .map(
                    (neighbor) => ActionChip(
                      label: Text(
                        '${neighbor.entity.name} · ${neighbor.weight}',
                      ),
                      onPressed: () => onSelect(neighbor.entity),
                    ),
                  )
                  .toList(),
            ),
        ],
      ),
    );
  }
}
