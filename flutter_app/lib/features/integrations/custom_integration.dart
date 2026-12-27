/// What `/api/custom-integrations` and the integration list say about
/// integrations people added themselves. Plain data, no widgets.
library;

List<T> _list<T>(Object? value, T Function(Map<String, dynamic>) read) =>
    value is List
    ? value
          .whereType<Map>()
          .map((item) => read(Map<String, dynamic>.from(item)))
          .toList()
    : <T>[];

List<String> _strings(Object? value) => value is List
    ? value.map((item) => item.toString()).toList()
    : const <String>[];

String _string(Object? value) => value?.toString() ?? '';

/// One input of an integration's connect form.
class CustomIntegrationField {
  CustomIntegrationField.fromJson(Map<String, dynamic> json)
    : id = _string(json['id']),
      label = _string(json['label']),
      help = _string(json['help']),
      placeholder = _string(json['placeholder']),
      secret = json['type'] == 'secret',
      optional = json['optional'] == true;

  static List<CustomIntegrationField> list(Object? value) =>
      _list(value, CustomIntegrationField.fromJson);

  final String id;
  final String label;
  final String help;
  final String placeholder;
  final bool secret;
  final bool optional;
}

/// One request the agent can make.
class CustomIntegrationTool {
  CustomIntegrationTool.fromJson(Map<String, dynamic> json)
    : name = _string(json['name']),
      description = _string(json['description']),
      readOnly = json['access'] == 'read';

  final String name;
  final String description;
  final bool readOnly;
}

/// One setting of a trigger.
class CustomIntegrationParameter {
  CustomIntegrationParameter.fromJson(Map<String, dynamic> json)
    : id = _string(json['id']),
      label = _string(json['label']),
      type = _string(json['type']),
      description = _string(json['description']),
      required = json['required'] == true,
      choices = _strings(json['choices']);

  final String id;
  final String label;

  /// A JSON schema type: string, number, integer, boolean or array.
  final String type;
  final String description;
  final bool required;
  final List<String> choices;
}

/// Something a task can watch.
class CustomIntegrationTrigger {
  CustomIntegrationTrigger.fromJson(Map<String, dynamic> json)
    : id = _string(json['id']),
      label = _string(json['label']),
      description = _string(json['description']),
      intervalMinutes = (json['intervalMinutes'] as num?)?.toInt() ?? 60,
      parameters = _list(
        json['parameters'],
        CustomIntegrationParameter.fromJson,
      );

  static List<CustomIntegrationTrigger> list(Object? value) =>
      _list(value, CustomIntegrationTrigger.fromJson);

  final String id;
  final String label;
  final String description;
  final int intervalMinutes;
  final List<CustomIntegrationParameter> parameters;
}

/// What an uploaded zip would add.
class CustomIntegrationReview {
  CustomIntegrationReview.fromJson(Map<String, dynamic> json)
    : id = _string(json['id']),
      label = _string(json['label']),
      description = _string(json['description']),
      version = _string(json['version']),
      hosts = _strings(json['hosts']),
      secrets = _strings(json['secrets']),
      tools = _list(json['tools'], CustomIntegrationTool.fromJson),
      triggers = CustomIntegrationTrigger.list(json['triggers']),
      replaces = _string(json['replaces']),
      reconnect = json['reconnect'] == true,
      shared = json['shared'] == true;

  /// The provider key it gets in the integration list.
  final String id;
  final String label;
  final String description;
  final String version;
  final List<String> hosts;

  /// The names of the secrets the zip brings; the server never sends values.
  final List<String> secrets;
  final List<CustomIntegrationTool> tools;
  final List<CustomIntegrationTrigger> triggers;

  /// The installed integration this one updates, by label, or empty.
  final String replaces;

  /// Whether connected accounts have to sign in again afterwards.
  final bool reconnect;

  /// Whether it updates an integration everybody on the server has.
  final bool shared;
}
