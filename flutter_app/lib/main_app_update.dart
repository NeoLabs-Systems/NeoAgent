part of 'main.dart';

/// NeoAgent's words for the shared app update banner and panel.
NeoAppUpdateStrings _appUpdateStrings(NeoAgentController controller) =>
    NeoAppUpdateStrings(
      available: appStrings.appUpdateAvailable,
      upToDate: appStrings.appUpdateUpToDate,
      updateNow: appStrings.appUpdateInstall,
      notNow: appStrings.notNow,
      retry: appStrings.retry,
      checkNow: appStrings.checkNow,
      downloading: appStrings.appUpdateDownloading,
      verifying: appStrings.appUpdateVerifying,
      installing: appStrings.appUpdateInstalling,
      status: appStrings.installedArg1LastCheckedArg2,
      neverChecked: appStrings.notCheckedYet,
      checkedAt: (time) {
        final local = time.toLocal();
        String two(int value) => value.toString().padLeft(2, '0');
        return appStrings.arg1Arg2Arg3Arg4Arg5(
          local.year,
          two(local.month),
          two(local.day),
          two(local.hour),
          two(local.minute),
        );
      },
      stable: appStrings.stable,
      beta: appStrings.beta,
      checkAutomatically: appStrings.appUpdateCheckAutomatically,
      checkFailed: (status, detail) => status != null
          ? appStrings.githubReleaseCheckFailedWithHttp(status)
          : !controller.hasNetworkConnection
          ? appStrings.noNetworkConnectionReconnectToCheck
          : formatCaughtError(detail ?? ''),
      notSigned: appStrings.appUpdateNotSigned,
      verificationFailed: appStrings.appUpdateVerificationFailed,
      downloadFailed: appStrings.appUpdateDownloadFailed,
      installFailed: (detail) => detail == null
          ? appStrings.androidPackageInstallerCouldNotBe
          : appStrings.appUpdateInstallFailed(detail),
      allowUnknownApps: appStrings.allowInstallUnknownAppsForNeoagent,
    );

/// The app's own updates in settings, on desktop and in the Android launcher.
class _AppUpdatePanel extends StatelessWidget {
  const _AppUpdatePanel({
    required this.controller,
    this.title,
    this.framed = true,
  });

  final NeoAgentController controller;
  final String? title;
  final bool framed;

  @override
  Widget build(BuildContext context) => NeoAppUpdatePanel(
    palette: _palette,
    updater: controller.appUpdater,
    strings: _appUpdateStrings(controller),
    channel: controller.appUpdateChannel,
    onChannelChanged: (channel) =>
        unawaited(controller.setAppUpdateChannel(channel)),
    checkAutomatically: controller.appUpdateAutoCheckEnabled,
    onCheckAutomaticallyChanged: (enabled) =>
        unawaited(controller.setAppUpdateAutoCheckEnabled(enabled)),
    title: title,
    framed: framed,
  );
}
