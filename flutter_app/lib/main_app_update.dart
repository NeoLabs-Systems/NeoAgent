part of 'main.dart';

/// The app's own updates in settings: where this install stands, the one
/// action that matters right now, and the channel.
class _AppUpdatePanel extends StatelessWidget {
  const _AppUpdatePanel({required this.controller});

  final NeoAgentController controller;

  @override
  Widget build(BuildContext context) {
    final release = controller.availableAppUpdate;
    final installing = controller.isInstallingAppUpdate;
    final checking = controller.isCheckingAppUpdate;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        Row(
          children: <Widget>[
            Icon(
              release == null
                  ? Icons.check_circle_outline
                  : Icons.system_update_alt,
              color: release == null ? _success : _accent,
              size: 20,
            ),
            const SizedBox(width: 10),
            Expanded(
              child: Text(
                installing
                    ? _appUpdateProgressLabel(controller.appUpdateProgress)
                    : release == null
                    ? appStrings.appUpdateUpToDate
                    : appStrings.appUpdateAvailable(release.version),
                style: const TextStyle(fontWeight: FontWeight.w600),
              ),
            ),
          ],
        ),
        const SizedBox(height: 4),
        Text(
          appStrings.installedArg1LastCheckedArg2(
            controller.installedAppVersion ?? '—',
            controller.appUpdateLastCheckedLabel,
          ),
          style: TextStyle(color: _textSecondary, fontSize: 13),
        ),
        if (installing) ...<Widget>[
          const SizedBox(height: 12),
          LinearProgressIndicator(
            value: controller.appUpdateProgress?.fraction,
            minHeight: 4,
            borderRadius: BorderRadius.circular(999),
          ),
        ],
        if (controller.appUpdateErrorMessage case final message?
            when !installing) ...<Widget>[
          const SizedBox(height: 12),
          _InlineError(message: message),
        ],
        const SizedBox(height: 16),
        Wrap(
          spacing: 10,
          runSpacing: 10,
          children: <Widget>[
            if (release != null)
              FilledButton.icon(
                onPressed: installing ? null : controller.installAppUpdate,
                icon: const Icon(Icons.system_update_alt_rounded),
                label: Text(appStrings.appUpdateInstall),
              ),
            OutlinedButton.icon(
              onPressed: checking || installing
                  ? null
                  : () => controller.checkForAppUpdates(),
              icon: checking
                  ? const SizedBox.square(
                      dimension: 16,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : const Icon(Icons.sync_rounded),
              label: Text(appStrings.checkNow),
            ),
          ],
        ),
        const SizedBox(height: 20),
        SegmentedButton<String>(
          segments: <ButtonSegment<String>>[
            ButtonSegment<String>(
              value: 'stable',
              label: Text(appStrings.stable),
            ),
            ButtonSegment<String>(value: 'beta', label: Text(appStrings.beta)),
          ],
          selected: <String>{controller.appUpdateChannel},
          onSelectionChanged: installing
              ? null
              : (selection) =>
                    unawaited(controller.setAppUpdateChannel(selection.first)),
        ),
        SwitchListTile.adaptive(
          value: controller.appUpdateAutoCheckEnabled,
          contentPadding: EdgeInsets.zero,
          title: Text(appStrings.appUpdateCheckAutomatically),
          onChanged: controller.setAppUpdateAutoCheckEnabled,
        ),
      ],
    );
  }
}
