/// The native directory and remote catalogs use the same translated category IDs.
String integrationCategoryOf(String id) => switch (id) {
  _ when id.startsWith('custom_') => 'custom',
  'github' ||
  'gitlab' ||
  'tailscale' ||
  'linear' ||
  'atlassian' ||
  'sentry' ||
  'datadog' ||
  'cloudflare' ||
  'vercel' ||
  'supabase' => 'engineering',
  'airtable' || 'neocloud' || 'neorecall' || 'nextcloud' => 'data',
  'figma' => 'design',
  'home_assistant' || 'phone' => 'automation',
  'google_workspace' ||
  'microsoft_365' ||
  'notion' ||
  'slack' ||
  'trello' ||
  'email' ||
  'stripe' ||
  'hubspot' ||
  'zendesk' ||
  'intercom' ||
  'whatsapp_personal' => 'productivity',
  _ => 'tools',
};

/// Search refines the active category. A match in a different category must
/// not implicitly reset the user's selection.
bool matchesIntegrationDirectory({
  required String id,
  required String category,
  required String query,
  required Iterable<String> fields,
}) {
  if (category.isNotEmpty && integrationCategoryOf(id) != category) {
    return false;
  }
  final needle = query.trim().toLowerCase();
  return needle.isEmpty || fields.any((v) => v.toLowerCase().contains(needle));
}
