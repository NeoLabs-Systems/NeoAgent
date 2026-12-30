part of 'main.dart';

// ignore_for_file: unused_element

const NeoAgentPalette _darkPalette = darkPalette;
const NeoAgentPalette _lightPalette = lightPalette;

/// The theme picked in Settings › General. The controller owns the preference
/// and mirrors it here because the color tokens below are read without a
/// BuildContext.
ThemeMode _appThemeMode = ThemeMode.system;

Brightness get _appBrightness {
  switch (_appThemeMode) {
    case ThemeMode.light:
      return Brightness.light;
    case ThemeMode.dark:
      return Brightness.dark;
    case ThemeMode.system:
      return WidgetsBinding.instance.platformDispatcher.platformBrightness;
  }
}

NeoAgentPalette get _palette =>
    _appBrightness == Brightness.light ? _lightPalette : _darkPalette;

Color get _bgPrimary => _palette.bgPrimary;
Color get _bgSecondary => _palette.bgSecondary;
Color get _bgTertiary => _palette.bgTertiary;
Color get _bgCard => _palette.bgCard;
Color get _textPrimary => _palette.textPrimary;
Color get _textSecondary => _palette.textSecondary;
Color get _textMuted => _palette.textMuted;
const Color _brandAccent = Color(0xFFB07D2B);
const Color _brandAccentAlt = Color(0xFF5E6B4C);
Color get _accent => _palette.accent;
Color get _accentHover => _palette.accentHover;
Color get _accentAlt => _palette.accentAlt;
Color get _accentMuted => _palette.accentMuted;
Color get _onAccent => _palette.onAccent;
Color get _border => _palette.border;
Color get _borderLight => _palette.borderLight;
Color get _success => _palette.success;
Color get _warning => _palette.warning;
Color get _danger => _palette.danger;
Color get _info => _palette.info;

List<BoxShadow> get _softPanelShadow => <BoxShadow>[
  BoxShadow(
    color: Colors.black.withValues(alpha: 0.18),
    blurRadius: 40,
    offset: const Offset(0, 18),
  ),
  BoxShadow(
    color: _accent.withValues(alpha: 0.07),
    blurRadius: 28,
    offset: const Offset(0, 8),
  ),
];

TextStyle _displayTitleStyle([double size = 28]) => TextStyle(
  fontSize: size,
  fontWeight: FontWeight.w700,
  height: 1.08,
  letterSpacing: -0.8,
  color: _textPrimary,
);

/// Heavy hero text — use for prominent numeric/stat displays, empty-state
/// headlines, and splash copy where w700 reads too light.
TextStyle _heroTitleStyle([double size = 24]) => TextStyle(
  fontSize: size,
  fontWeight: FontWeight.w800,
  height: 1.1,
  letterSpacing: -1.0,
  color: _textPrimary,
);

TextStyle _sectionEyebrowStyle() => neoSectionEyebrowStyle(_palette);

ThemeData _buildNeoAgentTheme(NeoAgentPalette palette, Brightness brightness) {
  final base = NeoLabsTheme.build(brightness, palette: palette);
  return base.copyWith(
    pageTransitionsTheme: const PageTransitionsTheme(
      builders: <TargetPlatform, PageTransitionsBuilder>{
        TargetPlatform.android: FadeForwardsPageTransitionsBuilder(),
        TargetPlatform.iOS: _NeoAgentCupertinoPageTransitionsBuilder(),
        TargetPlatform.macOS: _NeoAgentCupertinoPageTransitionsBuilder(),
        TargetPlatform.windows: FadeForwardsPageTransitionsBuilder(),
        TargetPlatform.linux: FadeForwardsPageTransitionsBuilder(),
      },
    ),
    elevatedButtonTheme: ElevatedButtonThemeData(
      style: ElevatedButton.styleFrom(
        padding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.md,
          vertical: AppSpacing.sm,
        ),
      ),
    ),
  );
}

class _NeoAgentCupertinoPageTransitionsBuilder extends PageTransitionsBuilder {
  const _NeoAgentCupertinoPageTransitionsBuilder();

  @override
  Duration get transitionDuration =>
      cupertino.CupertinoRouteTransitionMixin.kTransitionDuration;

  @override
  DelegatedTransitionBuilder? get delegatedTransition =>
      cupertino.CupertinoPageTransition.delegatedTransition;

  @override
  Widget buildTransitions<T>(
    PageRoute<T> route,
    BuildContext context,
    Animation<double> animation,
    Animation<double> secondaryAnimation,
    Widget child,
  ) {
    return cupertino.CupertinoRouteTransitionMixin.buildPageTransitions<T>(
      route,
      context,
      animation,
      secondaryAnimation,
      child,
    );
  }
}
