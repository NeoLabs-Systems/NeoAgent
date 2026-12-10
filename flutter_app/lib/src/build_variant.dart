/// Whether this build lets the agent operate this phone. The lite Android
/// build turns it off: it ships without the accessibility service, which Play
/// Protect blocks in apps installed from outside a store.
const bool phoneControlBuild = bool.fromEnvironment(
  'NEOAGENT_PHONE_CONTROL',
  defaultValue: true,
);
