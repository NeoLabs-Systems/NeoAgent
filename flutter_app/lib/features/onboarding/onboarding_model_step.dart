import 'package:material_ui/material_ui.dart';

import '../../main.dart';
import '../../src/mascot/mascot_mood.dart';
import '../../src/theme/palette.dart';
import '../messaging_hub/messaging_hub_widgets.dart';
import '../shared_messaging/shared_messaging_widgets.dart';
import 'onboarding_chrome.dart';
import 'package:neoagent_flutter/src/l10n/app_language.dart';

/// Only reached when no AI model works yet: a server with a provider already
/// never asks. One button connects one; the rest is for those who want it.
class OnboardingModelStep extends StatefulWidget {
  const OnboardingModelStep({
    super.key,
    required this.onNext,
    required this.onBack,
    required this.controller,
    this.forServer = false,
  });

  final VoidCallback onNext;
  final VoidCallback? onBack;
  final NeoAgentController controller;

  /// The admin's version: a provider for every account on the server, with
  /// one just for themselves as the fallback.
  final bool forServer;

  @override
  State<OnboardingModelStep> createState() => _OnboardingModelStepState();
}

class _OnboardingModelStepState extends State<OnboardingModelStep> {
  static const String _autoModelId = 'auto';

  /// What the person picked here; null until they pick, so the highlight
  /// follows the saved default as the catalog loads.
  String? _pickedModel;
  bool _saving = false;

  NeoAgentController get _controller => widget.controller;

  List<ModelMeta> get _models => _controller.supportedModels
      .where((m) => m.available && !m.id.startsWith('tool:'))
      .toList();

  /// The highlighted choice, recomputed whenever the model list changes.
  String _selection(List<ModelMeta> models) {
    bool listed(String? id) =>
        id == _autoModelId || models.any((model) => model.id == id);
    if (listed(_pickedModel)) return _pickedModel!;
    final saved = _controller.defaultChatModel;
    return listed(saved) ? saved : _autoModelId;
  }

  Future<void> _continue(List<ModelMeta> models) async {
    final selection = _selection(models);
    if (models.isEmpty || selection == _controller.defaultChatModel) {
      widget.onNext();
      return;
    }
    setState(() => _saving = true);
    try {
      await _controller.saveSettingsPayload(<String, Object?>{
        'default_chat_model': selection,
      });
      if (!mounted) return;
      widget.onNext();
    } catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            appStrings.failedToSaveSelectionArg1(
              _controller.friendlyErrorMessage(error),
            ),
          ),
        ),
      );
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: _controller,
      builder: (context, _) {
        final models = _models;
        final loading =
            models.isEmpty &&
            (_controller.isRefreshing || !_controller.hasLoadedInitialData);
        final ready = models.isNotEmpty;
        final server = widget.forServer;
        final String description;
        if (ready) {
          description = appStrings.onboardingModelDescription;
        } else if (server) {
          description = appStrings.onboardingServerDescription;
        } else {
          description =
              '${appStrings.onboardingModelNeededDescription} ${appStrings.uxModelSkipHint}';
        }
        return OnboardingScaffold(
          mood: ready ? MascotMood.done : MascotMood.thinking,
          eyebrow: server
              ? appStrings.onboardingEyebrowServer
              : appStrings.onboardingEyebrowIntelligence,
          title: server
              ? appStrings.onboardingServerTitle
              : appStrings.onboardingModelTitle,
          description: description,

          footer: OnboardingFooter(
            onBack: widget.onBack,
            primary: ready
                ? OnboardingPrimaryButton(
                    label: appStrings.onboardingNext,
                    icon: Icons.arrow_forward_rounded,
                    onPressed: _saving ? null : () => _continue(models),
                  )
                : OnboardingGhostButton(
                    label: appStrings.skipForNow,
                    onPressed: loading ? null : widget.onNext,
                  ),
          ),
          child: loading
              ? Center(
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    children: <Widget>[
                      const CircularProgressIndicator(),
                      const SizedBox(height: 14),
                      Text(
                        appStrings.onboardingLoadingModels,
                        style: TextStyle(color: paletteOf(context).textMuted),
                      ),
                    ],
                  ),
                )
              : ready
              ? _ModelReadyPanel(
                  models: models,
                  value: _selection(models),
                  onChanged: (id) => setState(() => _pickedModel = id),
                )
              : server
              ? _ServerProvidersPanel(controller: _controller)
              : _ConnectModelPanel(controller: _controller),
        );
      },
    );
  }
}

/// A model just arrived. Automatic is the right answer for nearly everyone, so
/// picking a specific one waits behind a heading.
class _ModelReadyPanel extends StatelessWidget {
  const _ModelReadyPanel({
    required this.models,
    required this.value,
    required this.onChanged,
  });

  final List<ModelMeta> models;
  final String value;
  final ValueChanged<String> onChanged;

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          InlineNotice(
            tone: NoticeTone.success,
            message: appStrings.onboardingModelReady,
          ),
          const SizedBox(height: 8),
          HubDisclosure(
            title: appStrings.onboardingModelChoose,
            child: SizedBox(
              height: 320,
              child: ModelPickerPanel(
                models: models,
                value: value,
                allowAuto: true,
                onChanged: onChanged,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// No model works yet: sign in with one button, or add a provider key.
class _ConnectModelPanel extends StatelessWidget {
  const _ConnectModelPanel({required this.controller, this.showHint = true});

  final NeoAgentController controller;

  /// Off where the panel is itself the fallback to a shared provider.
  final bool showHint;

  @override
  Widget build(BuildContext context) {
    final canSignIn = controller.byokProviders.any(
      (provider) =>
          provider['signInAvailable'] == true && provider['configured'] != true,
    );
    final keys = ByokSettingsCard(controller: controller, showSignIn: false);
    return SingleChildScrollView(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          if (showHint) ...<Widget>[
            InlineNotice(
              tone: NoticeTone.info,
              message: appStrings.onboardingModelNoSharedHint,
            ),
            const SizedBox(height: 12),
          ],
          ProviderSignInCard(controller: controller),
          if (canSignIn) ...<Widget>[
            const SizedBox(height: 8),
            HubDisclosure(title: appStrings.onboardingModelUseKey, child: keys),
          ] else
            keys,
        ],
      ),
    );
  }
}

/// The admin's way to a model: one key on the server serves every account.
/// The usual providers are on the page, the rest one tap further, and a key
/// just for the admin stays possible.
class _ServerProvidersPanel extends StatefulWidget {
  const _ServerProvidersPanel({required this.controller});

  final NeoAgentController controller;

  @override
  State<_ServerProvidersPanel> createState() => _ServerProvidersPanelState();
}

class _ServerProvidersPanelState extends State<_ServerProvidersPanel> {
  /// The providers most people already have a key for, in this order.
  static const List<String> _featured = <String>[
    'ANTHROPIC_API_KEY',
    'OPENAI_API_KEY',
    'GOOGLE_AI_KEY',
    'OPENROUTER_API_KEY',
  ];

  List<ServerProviderSetting>? _providers;
  String? _loadError;

  /// While a just-saved key is being tried, so its warning does not flash.
  bool _checking = false;

  NeoAgentController get _controller => widget.controller;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final providers = await _controller.fetchServerProviders();
      if (!mounted) return;
      setState(() {
        _providers = providers;
        _loadError = null;
      });
    } catch (error) {
      if (!mounted) return;
      setState(() => _loadError = _controller.friendlyErrorMessage(error));
    }
  }

  Future<void> _add(ServerProviderSetting provider) async {
    final saved = await showDialog<bool>(
      context: context,
      builder: (_) =>
          ServerProviderDialog(controller: _controller, provider: provider),
    );
    if (saved != true || !mounted) return;
    setState(() => _checking = true);
    await _load();
    // The step turns into its success state once the catalog has a model.
    await _controller.refreshAfterProviderChange();
    if (mounted) setState(() => _checking = false);
  }

  @override
  Widget build(BuildContext context) {
    final providers = _providers;
    final error = _loadError;
    if (providers == null) {
      return Center(
        child: error == null
            ? const CircularProgressIndicator()
            : InlineNotice(
                tone: NoticeTone.danger,
                message: error,
                actionLabel: appStrings.retry,
                onAction: () {
                  setState(() => _loadError = null);
                  _load();
                },
              ),
      );
    }
    // Older servers do not say which settings are models; show them all.
    final known = providers.any((provider) => provider.role.isNotEmpty);
    final choices = providers
        .where((provider) => !known || provider.powersChat)
        .toList(growable: false);
    final featured = <ServerProviderSetting>[
      for (final key in _featured)
        ...choices.where((provider) => provider.key == key),
    ];
    final others = choices
        .where((provider) => !_featured.contains(provider.key))
        .toList(growable: false);
    final configured = choices.where((provider) => provider.configured);
    return SingleChildScrollView(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          // A key that is saved but brings no model is the one problem this
          // page cannot fix by itself.
          if (_checking)
            const Padding(
              padding: EdgeInsets.only(bottom: 12),
              child: LinearProgressIndicator(),
            )
          else if (configured.isNotEmpty) ...<Widget>[
            InlineNotice(
              tone: NoticeTone.warning,
              message: appStrings.onboardingServerKeyNoModels(
                configured.map((provider) => provider.label).join(', '),
              ),
            ),
            const SizedBox(height: 12),
          ],
          if (featured.isNotEmpty)
            HubGroup(
              children: <Widget>[
                for (final provider in featured)
                  _ServerProviderRow(
                    provider: provider,
                    onAdd: () => _add(provider),
                  ),
              ],
            ),
          if (others.isNotEmpty) ...<Widget>[
            const SizedBox(height: 4),
            HubDisclosure(
              title: appStrings.onboardingServerMoreProviders,
              child: HubGroup(
                children: <Widget>[
                  for (final provider in others)
                    _ServerProviderRow(
                      provider: provider,
                      onAdd: () => _add(provider),
                    ),
                ],
              ),
            ),
          ],
          HubDisclosure(
            title: appStrings.onboardingServerJustForMe,
            subtitle: appStrings.onboardingServerJustForMeHint,
            child: _ConnectModelPanel(controller: _controller, showHint: false),
          ),
          const SizedBox(height: 6),
          Text(
            appStrings.onboardingServerLaterHint,
            style: TextStyle(
              color: paletteOf(context).textMuted,
              fontSize: 12.5,
              height: 1.45,
            ),
          ),
        ],
      ),
    );
  }
}

/// One provider: its name, what it takes, and the one action it needs.
class _ServerProviderRow extends StatelessWidget {
  const _ServerProviderRow({required this.provider, required this.onAdd});

  final ServerProviderSetting provider;
  final VoidCallback onAdd;

  @override
  Widget build(BuildContext context) {
    final p = paletteOf(context);
    final configured = provider.configured;
    return InkWell(
      onTap: onAdd,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 10, 12),
        child: Row(
          children: <Widget>[
            PlatformBadge(
              icon: provider.isUrl ? Icons.link_rounded : Icons.key_rounded,
              color: configured ? p.success : p.accent,
              size: 40,
            ),
            const SizedBox(width: 14),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Text(
                    provider.label,
                    style: TextStyle(
                      color: p.textPrimary,
                      fontSize: 14.5,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  const SizedBox(height: 2),
                  Text(
                    configured
                        ? provider.hint
                        : provider.isUrl
                        ? appStrings.onboardingServerNeedsAddress
                        : appStrings.onboardingServerNeedsKey,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(color: p.textSecondary, fontSize: 12.5),
                  ),
                ],
              ),
            ),
            const SizedBox(width: 8),
            TextButton(
              onPressed: onAdd,
              child: Text(
                configured
                    ? appStrings.replaceKey
                    : provider.isUrl
                    ? appStrings.setUrl
                    : appStrings.addKey,
              ),
            ),
          ],
        ),
      ),
    );
  }
}
