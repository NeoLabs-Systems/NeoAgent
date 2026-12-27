#!/usr/bin/env bash
# Build into a fresh output directory. Flutter's content-hash pass also indexes
# arbitrary pre-existing files; previous compression sidecars are not app assets.
set -euo pipefail
stage="$(mktemp -d "$PWD/.neoagent-web.XXXXXXXX")"
trap 'if [[ ! -e public && -d "$stage/previous" ]]; then mv "$stage/previous" public; fi; if [[ -d public || ! -d "$stage/previous" ]]; then rm -rf -- "$stage"; fi' EXIT
bundle="$stage/public"
mkdir -p "$bundle/assets/shaders"
output="$bundle"
if command -v cygpath >/dev/null 2>&1; then output="$(cygpath -w "$output")"; fi
build_id="$(go run ./cmd/neoagent-release web-build-id)"
(
  cd flutter_app
  flutter build web --release --wasm --web-content-hash --no-web-resources-cdn \
    --no-deprecated-js-interop --output "$output" --dart-define=NEOAGENT_BACKEND_URL= \
    --dart-define=NEOAGENT_WEB_BUILD_ID="$build_id"
)
for name in index.html flutter_bootstrap.js precache_manifest.json; do test -s "$bundle/$name"; done
compgen -G "$bundle/main.dart.*.wasm" >/dev/null
compgen -G "$bundle/main.dart.*.js" >/dev/null
if grep -nE 'http://localhost:3333|127\.0\.0\.1:3333' "$bundle"/main.dart*.js; then
  echo '::error::Bundled web client still points at localhost.'
  exit 1
fi
# --web-content-hash renames these, but index.html and the soloud runtime (its
# .wasm and worker) ask for them by their plain names. Keep a copy under both.
for dir in assets/packages/neolabs_flutter/assets/web assets/packages/flutter_soloud/web; do
  for file in "$bundle/$dir"/*; do
    plain="$(printf '%s' "$file" | sed -E 's/\.[0-9a-f]{8}(\.[a-z]+)$/\1/')"
    [[ "$plain" == "$file" ]] || cp "$file" "$plain"
  done
done
# Every file the page loads by path must exist.
for ref in $(grep -oE '(src|href)="assets/[^"]+"' "$bundle/index.html" | cut -d'"' -f2); do
  test -s "$bundle/$ref" || { echo "::error::index.html references missing $ref"; exit 1; }
done
compressible=(-name '*.js' -o -name '*.mjs' -o -name '*.wasm' -o -name '*.json' -o -name '*.css' -o -name '*.html' -o -name '*.svg')
find "$bundle" -type f \( "${compressible[@]}" \) -exec gzip -f -k -9 {} \;
if command -v brotli >/dev/null 2>&1; then
  find "$bundle" -type f \( "${compressible[@]}" \) -exec brotli -f -k -q 11 {} \;
fi
printf '%s' "$build_id" > "$bundle/.last_build_id"
# Same-volume rename; a failed compile or verification never touches the
# previous bundle. The EXIT handler restores it if the final rename fails.
if [[ -d public ]]; then mv public "$stage/previous"; fi
mv "$bundle" public
