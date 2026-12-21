/// What the server's `/api/hub` and `/api/mcp` catalog endpoints answer. Plain
/// data, no widgets: the Tools screen renders it.
library;

List<Map<String, dynamic>> _maps(Object? value) => value is List
    ? value.whereType<Map>().map(Map<String, dynamic>.from).toList()
    : const <Map<String, dynamic>>[];

List<String> _strings(Object? value) => value is List
    ? value.map((item) => item.toString()).toList()
    : const <String>[];

String _string(Object? value) => value?.toString() ?? '';

DateTime? _date(Object? value) => DateTime.tryParse(_string(value));

/// How risky the files of a package look, from least to most.
enum ScanRisk {
  none,
  low,
  medium,
  high;

  static ScanRisk parse(Object? value) => ScanRisk.values.firstWhere(
    (risk) => risk.name == value,
    orElse: () => ScanRisk.none,
  );
}

/// One rule the install scanner matched, with where it matched.
class ScanFinding {
  const ScanFinding({
    required this.severity,
    required this.code,
    required this.file,
    required this.line,
    required this.excerpt,
  });

  factory ScanFinding.fromJson(Map<String, dynamic> json) => ScanFinding(
    severity: ScanRisk.parse(json['severity']),
    code: _string(json['code']),
    file: _string(json['file']),
    line: (json['line'] as num?)?.toInt() ?? 0,
    excerpt: _string(json['excerpt']),
  );

  final ScanRisk severity;
  final String code;
  final String file;
  final int line;
  final String excerpt;

  String get location => line > 0 ? '$file:$line' : file;
}

/// The install scanner's verdict on a package's files.
class ScanReport {
  const ScanReport({
    required this.risk,
    required this.findings,
    required this.hosts,
    required this.files,
  });

  factory ScanReport.fromJson(Object? value) {
    final json = value is Map
        ? Map<String, dynamic>.from(value)
        : const <String, dynamic>{};
    return ScanReport(
      risk: ScanRisk.parse(json['risk']),
      findings: _maps(json['findings']).map(ScanFinding.fromJson).toList(),
      hosts: _strings(json['hosts']),
      files: (json['files'] as num?)?.toInt() ?? 0,
    );
  }

  final ScanRisk risk;
  final List<ScanFinding> findings;

  /// Hosts the package's scripts talk to.
  final List<String> hosts;
  final int files;
}

/// A package the person installed: a skill pack or a plugin.
class HubPackage {
  const HubPackage({
    required this.id,
    required this.slug,
    required this.kind,
    required this.name,
    required this.description,
    required this.source,
    required this.registryId,
    required this.tier,
    required this.revision,
    required this.skills,
    required this.mcpServers,
    required this.scan,
    required this.held,
    required this.enabled,
    required this.autoUpdate,
    required this.updateAvailable,
    required this.updatable,
    required this.hasSettings,
  });

  factory HubPackage.fromJson(Map<String, dynamic> json) {
    final held = json['held'];
    return HubPackage(
      id: _string(json['id']),
      slug: _string(json['slug']),
      kind: _string(json['kind']),
      name: _string(json['name']),
      description: _string(json['description']),
      source: _string(json['source']),
      registryId: _string(json['registryId']),
      tier: _string(json['tier']),
      revision: _string(json['revision']),
      skills: _strings(json['skills']),
      mcpServers: json['mcpServers'] is List
          ? (json['mcpServers'] as List).whereType<num>().length
          : 0,
      scan: ScanReport.fromJson(json['scan']),
      held: held is Map ? HeldUpdate.fromJson(Map<String, dynamic>.from(held)) : null,
      enabled: json['enabled'] == true,
      autoUpdate: json['autoUpdate'] == true,
      updateAvailable: json['updateAvailable'] == true,
      updatable: json['updatable'] == true,
      hasSettings: json['hasSettings'] == true,
    );
  }

  final String id;

  /// The library tag its skills carry.
  final String slug;
  final String kind;
  final String name;
  final String description;
  final String source;
  final String registryId;
  final String tier;
  final String revision;
  final List<String> skills;

  /// How many MCP servers the plugin brought.
  final int mcpServers;
  final ScanReport scan;

  /// An update that waits for the person because it scans riskier.
  final HeldUpdate? held;
  final bool enabled;
  final bool autoUpdate;
  final bool updateAvailable;
  final bool updatable;
  final bool hasSettings;

  static List<HubPackage> list(Object? value) =>
      _maps(value).map(HubPackage.fromJson).toList();

  bool get isPlugin => kind == 'plugin';
  String get shortRevision =>
      revision.length > 7 ? revision.substring(0, 7) : revision;
}

/// An update held back: its revision and what the scanner found in it.
class HeldUpdate {
  const HeldUpdate({required this.revision, required this.scan});

  factory HeldUpdate.fromJson(Map<String, dynamic> json) => HeldUpdate(
    revision: _string(json['revision']),
    scan: ScanReport.fromJson(json['scan']),
  );

  final String revision;
  final ScanReport scan;
}

/// A package the registry lists.
class HubCatalogPackage {
  const HubCatalogPackage({
    required this.id,
    required this.kind,
    required this.name,
    required this.description,
    required this.category,
    required this.tier,
    required this.homepage,
    required this.author,
    required this.stars,
    required this.createdAt,
    required this.updatedAt,
    required this.installedId,
  });

  factory HubCatalogPackage.fromJson(Map<String, dynamic> json) =>
      HubCatalogPackage(
        id: _string(json['id']),
        kind: _string(json['kind']),
        name: _string(json['name']),
        description: _string(json['description']),
        category: _string(json['category']),
        tier: _string(json['tier']),
        homepage: _string(json['homepage']),
        author: _string(json['author']),
        stars: (json['stars'] as num?)?.toInt() ?? 0,
        createdAt: _date(json['createdAt']),
        updatedAt: _date(json['updatedAt']),
        installedId: _string(json['installedId']),
      );

  final String id;
  final String kind;
  final String name;
  final String description;
  final String category;
  final String tier;
  final String homepage;
  final String author;
  final int stars;
  final DateTime? createdAt;
  final DateTime? updatedAt;

  /// The installed package this entry became, or empty.
  final String installedId;

  static List<HubCatalogPackage> list(Object? value) =>
      _maps(value).map(HubCatalogPackage.fromJson).toList();

  /// What install asks the server for.
  String get installSource => 'registry:$id';
}

/// A remote MCP server a plugin would add.
class HubPluginServer {
  const HubPluginServer({required this.name, required this.url, required this.auth});

  factory HubPluginServer.fromJson(Map<String, dynamic> json) => HubPluginServer(
    name: _string(json['name']),
    url: _string(json['url']),
    auth: _string(json['auth']),
  );

  final String name;
  final String url;
  final String auth;
}

/// What installing one of a plugin's routines would do.
class HubRoutinePlan {
  const HubRoutinePlan({
    required this.name,
    required this.triggerType,
    required this.summary,
    required this.status,
    required this.reason,
    required this.providerKey,
  });

  factory HubRoutinePlan.fromJson(Map<String, dynamic> json) => HubRoutinePlan(
    name: _string(json['name']),
    triggerType: _string(json['triggerType']),
    summary: _string(json['summary']),
    status: _string(json['status']),
    reason: _string(json['reason']),
    providerKey: _string(json['providerKey']),
  );

  final String name;
  final String triggerType;
  final String summary;

  /// ready, needs_account, exists or invalid.
  final String status;
  final String reason;

  /// The provider whose account a needs_account routine waits for.
  final String providerKey;
}

/// A package fetched and scanned, waiting for the person to confirm.
class HubInspection {
  const HubInspection({
    required this.token,
    required this.package,
    required this.skills,
    required this.servers,
    required this.routines,
    required this.hasSettings,
    required this.replaces,
  });

  factory HubInspection.fromJson(Map<String, dynamic> json) => HubInspection(
    token: _string(json['token']),
    package: HubPackage.fromJson(
      json['package'] is Map
          ? Map<String, dynamic>.from(json['package'] as Map)
          : const <String, dynamic>{},
    ),
    skills: _maps(json['skills']).map((skill) => _string(skill['name'])).toList(),
    servers: _maps(json['mcp']).map(HubPluginServer.fromJson).toList(),
    routines: _maps(json['routines']).map(HubRoutinePlan.fromJson).toList(),
    hasSettings: json['hasSettings'] == true,
    replaces: _string(json['replaces']),
  );

  final String token;
  final HubPackage package;
  final List<String> skills;
  final List<HubPluginServer> servers;
  final List<HubRoutinePlan> routines;
  final bool hasSettings;

  /// The installed package this one replaces, or empty.
  final String replaces;
}

/// A skill folder the server left out, and why.
class HubSkipped {
  const HubSkipped({required this.name, required this.reason});

  factory HubSkipped.fromJson(Map<String, dynamic> json) =>
      HubSkipped(name: _string(json['name']), reason: _string(json['reason']));

  static List<HubSkipped> list(Object? value) =>
      _maps(value).map(HubSkipped.fromJson).toList();

  final String name;
  final String reason;
}

/// What updating one package did.
class HubUpdateResult {
  const HubUpdateResult({
    required this.status,
    required this.package,
    required this.skipped,
    required this.error,
  });

  factory HubUpdateResult.fromJson(Map<String, dynamic> json) => HubUpdateResult(
    status: _string(json['status']),
    package: HubPackage.fromJson(
      json['package'] is Map
          ? Map<String, dynamic>.from(json['package'] as Map)
          : const <String, dynamic>{},
    ),
    skipped: HubSkipped.list(json['skipped']),
    error: _string(json['error']),
  );

  /// current, updated or held.
  final String status;
  final HubPackage package;
  final List<HubSkipped> skipped;
  final String error;

  static List<HubUpdateResult> list(Object? value) =>
      _maps(value).map(HubUpdateResult.fromJson).toList();

  bool get held => status == 'held';
}

/// A plugin's settings panel: a createSurface message carrying the saved
/// values as its data model.
class HubSettings {
  const HubSettings({required this.surface});

  factory HubSettings.fromJson(Map<String, dynamic> json) => HubSettings(
    surface: json['surface'] is Map
        ? Map<String, dynamic>.from(json['surface'] as Map)
        : const <String, dynamic>{},
  );

  final Map<String, dynamic> surface;
}

/// A remote MCP app the registry lists, as the agent in scope sees it.
class McpCatalogApp {
  const McpCatalogApp({
    required this.id,
    required this.name,
    required this.description,
    required this.category,
    required this.url,
    required this.transport,
    required this.auth,
    required this.authHint,
    required this.docs,
    required this.integration,
    required this.serverId,
    required this.suggested,
  });

  factory McpCatalogApp.fromJson(Map<String, dynamic> json) => McpCatalogApp(
    id: _string(json['id']),
    name: _string(json['name']),
    description: _string(json['description']),
    category: _string(json['category']),
    url: _string(json['url']),
    transport: _string(json['transport']),
    auth: _string(json['auth']),
    authHint: _string(json['authHint']),
    docs: _string(json['docs']),
    integration: _string(json['integration']),
    serverId: (json['serverId'] as num?)?.toInt(),
    suggested: json['suggested'] == true,
  );

  final String id;
  final String name;
  final String description;
  final String category;
  final String url;
  final String transport;

  /// none, oauth or bearer.
  final String auth;
  final String authHint;
  final String docs;

  /// The official integration that covers the same app, if any.
  final String integration;

  /// The agent's server connected to this app.
  final int? serverId;
  final bool suggested;

  static List<McpCatalogApp> list(Object? value) =>
      _maps(value).map(McpCatalogApp.fromJson).toList();

  McpServerDraft get draft =>
      McpServerDraft(name: name, url: url, transport: transport, auth: auth);
}

/// A server about to be added from the catalog or a paste.
class McpServerDraft {
  const McpServerDraft({
    required this.name,
    required this.url,
    required this.transport,
    required this.auth,
    this.token = '',
    this.headers = const <String, String>{},
    this.needsToken = false,
  });

  factory McpServerDraft.fromJson(Map<String, dynamic> json) => McpServerDraft(
    name: _string(json['name']),
    url: _string(json['url']),
    transport: _string(json['transport']),
    auth: _string(json['auth']),
    token: _string(json['token']),
    headers: json['headers'] is Map
        ? (json['headers'] as Map).map(
            (key, value) => MapEntry(key.toString(), value.toString()),
          )
        : const <String, String>{},
    needsToken: json['needsToken'] == true,
  );

  final String name;
  final String url;
  final String transport;
  final String auth;
  final String token;
  final Map<String, String> headers;

  /// The snippet named a bearer token but left a placeholder for it.
  final bool needsToken;

  McpServerDraft withToken(String value) => McpServerDraft(
    name: name,
    url: url,
    transport: transport,
    auth: value.isEmpty ? auth : 'bearer',
    token: value,
    headers: headers,
  );

  /// The stored server config.
  Map<String, dynamic> get config => <String, dynamic>{
    'transport': transport,
    'auth': <String, dynamic>{
      'type': auth,
      if (auth == 'bearer' && token.isNotEmpty) 'token': token,
    },
    if (headers.isNotEmpty) 'headers': headers,
  };
}

/// A server in a paste that NeoAgent cannot connect to, and why.
class McpSkippedServer {
  const McpSkippedServer({
    required this.name,
    required this.reason,
    required this.detail,
  });

  factory McpSkippedServer.fromJson(Map<String, dynamic> json) =>
      McpSkippedServer(
        name: _string(json['name']),
        reason: _string(json['reason']),
        detail: _string(json['detail']),
      );

  final String name;

  /// local_process or invalid_url.
  final String reason;
  final String detail;
}

/// What a pasted snippet names.
class McpPasteResult {
  const McpPasteResult({required this.servers, required this.skipped});

  factory McpPasteResult.fromJson(Map<String, dynamic> json) => McpPasteResult(
    servers: _maps(json['servers']).map(McpServerDraft.fromJson).toList(),
    skipped: _maps(json['skipped']).map(McpSkippedServer.fromJson).toList(),
  );

  static const McpPasteResult empty = McpPasteResult(
    servers: <McpServerDraft>[],
    skipped: <McpSkippedServer>[],
  );

  final List<McpServerDraft> servers;
  final List<McpSkippedServer> skipped;

}

/// One tool a running MCP server offers, and whether the agent may use it.
class McpToolItem {
  const McpToolItem({
    required this.name,
    required this.description,
    required this.enabled,
  });

  factory McpToolItem.fromJson(Map<String, dynamic> json) => McpToolItem(
    name: _string(json['name']),
    description: _string(json['description']),
    enabled: json['enabled'] != false,
  );

  final String name;
  final String description;
  final bool enabled;

  McpToolItem withEnabled(bool value) =>
      McpToolItem(name: name, description: description, enabled: value);
}
