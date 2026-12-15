import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';

import 'package:neoagent_flutter/src/l10n/app_language.dart';

/// The custom endpoint's provider id on the server.
const String customEndpointProviderId = 'openai-compatible';

/// Wire protocols a custom endpoint can speak, as the server names them.
const List<String> endpointApiModes = <String>[
  'auto',
  'chat',
  'responses',
  'anthropic',
];

String endpointApiModeLabel(String mode) => switch (mode) {
  'chat' => 'Chat Completions',
  'responses' => 'Responses API',
  'anthropic' => 'Anthropic Messages',
  _ => appStrings.endpointApiModeAuto,
};

/// What a connection test of a custom endpoint found.
class EndpointTestResult {
  const EndpointTestResult({
    required this.ok,
    required this.message,
    this.latencyMs,
    this.apiMode,
    this.models = const <String>[],
  });

  factory EndpointTestResult.fromJson(Map<String, dynamic> json) {
    final ok = json['ok'] == true;
    final latency = json['latencyMs'];
    final models = json['models'];
    return EndpointTestResult(
      ok: ok,
      message: (ok ? json['message'] : json['error'])?.toString() ?? '',
      latencyMs: latency is num ? latency.round() : null,
      apiMode: json['apiMode']?.toString(),
      models: models is List
          ? models.map((m) => m.toString()).toList(growable: false)
          : const <String>[],
    );
  }

  final bool ok;
  final String message;
  final int? latencyMs;
  final String? apiMode;
  final List<String> models;

  /// One line for the dialog: latency and model count when the test passed.
  String summary({required bool detected}) {
    if (!ok || latencyMs == null) return message;
    final line = appStrings.endpointConnected(latencyMs!, models.length);
    if (!detected || apiMode == null) return line;
    return '$line · ${appStrings.endpointDetected(endpointApiModeLabel(apiMode!))}';
  }
}

/// The API type picker of the custom endpoint dialog.
class EndpointApiModeField extends StatelessWidget {
  const EndpointApiModeField({
    super.key,
    required this.value,
    required this.onChanged,
  });

  final String value;
  final ValueChanged<String>? onChanged;

  @override
  Widget build(BuildContext context) {
    return DropdownButtonFormField<String>(
      initialValue: endpointApiModes.contains(value) ? value : 'auto',
      decoration: InputDecoration(labelText: appStrings.endpointApiMode),
      items: <DropdownMenuItem<String>>[
        for (final mode in endpointApiModes)
          DropdownMenuItem<String>(
            value: mode,
            child: Text(endpointApiModeLabel(mode)),
          ),
      ],
      onChanged: onChanged == null
          ? null
          : (mode) {
              if (mode != null) onChanged!(mode);
            },
    );
  }
}

/// "Use for new chats": shown once a test listed the endpoint's models.
class EndpointChatModelPicker extends StatelessWidget {
  const EndpointChatModelPicker({
    super.key,
    required this.models,
    required this.enabled,
    required this.model,
    required this.onEnabledChanged,
    required this.onModelChanged,
  });

  final List<String> models;
  final bool enabled;
  final String? model;
  final ValueChanged<bool> onEnabledChanged;
  final ValueChanged<String> onModelChanged;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: <Widget>[
        SwitchListTile(
          contentPadding: EdgeInsets.zero,
          title: Text(appStrings.endpointUseForNewChats),
          subtitle: Text(appStrings.endpointUseForNewChatsHelp),
          value: enabled,
          onChanged: onEnabledChanged,
        ),
        if (enabled)
          DropdownButtonFormField<String>(
            initialValue: models.contains(model) ? model : models.first,
            isExpanded: true,
            decoration: InputDecoration(labelText: appStrings.model),
            items: <DropdownMenuItem<String>>[
              for (final id in models)
                DropdownMenuItem<String>(
                  value: id,
                  child: Text(id, overflow: TextOverflow.ellipsis),
                ),
            ],
            onChanged: (id) {
              if (id != null) onModelChanged(id);
            },
          ),
      ],
    );
  }
}

/// The context window override; empty keeps what the model reports.
class EndpointContextWindowField extends StatelessWidget {
  const EndpointContextWindowField({super.key, required this.controller});

  final TextEditingController controller;

  /// The override in tokens, or 0 for none.
  static int parse(String text) => int.tryParse(text.trim()) ?? 0;

  @override
  Widget build(BuildContext context) {
    return TextField(
      controller: controller,
      keyboardType: TextInputType.number,
      inputFormatters: <TextInputFormatter>[
        FilteringTextInputFormatter.digitsOnly,
      ],
      decoration: InputDecoration(
        labelText: appStrings.endpointContextWindow,
        hintText: '128000',
        helperText: appStrings.endpointContextWindowHelp,
        helperMaxLines: 2,
      ),
    );
  }
}
