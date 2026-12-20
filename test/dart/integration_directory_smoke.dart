// Run directly with the Dart SDK; no Flutter engine, HTTP or tokens required.
import '../../flutter_app/lib/features/integrations/directory.dart';

void main() {
  const cases = [
    ('gitlab', 'engineering', '', ['GitLab'], true),
    ('airtable', 'engineering', 'airtable', ['Airtable'], false),
    ('airtable', 'data', ' TABLE ', ['Airtable'], true),
    ('gitlab', '', 'issu', ['GitLab', 'Read project issues'], true),
    ('gitlab', 'engineering', 'sales', ['GitLab'], false),
    ('future_provider', 'tools', '', ['Example'], true),
  ];
  for (final (id, category, query, fields, want) in cases) {
    final got = matchesIntegrationDirectory(
      id: id,
      category: category,
      query: query,
      fields: fields,
    );
    if (got != want) {
      throw StateError(
        'Unexpected directory result: $id/$category/$query: $got',
      );
    }
  }
}
