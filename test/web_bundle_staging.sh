#!/usr/bin/env bash
# Test packaging without compiling Flutter or downloading anything.
set -euo pipefail
script="$(cd "$(dirname "$0")/.." && pwd)/scripts/build-web-client.sh"
work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT
cd "$work"
mkdir -p bin public flutter_app
printf 'obsolete' > public/main.dart.old.js.gz
printf 'last-good' > public/index.html
cat > bin/go <<'MOCK'
#!/usr/bin/env bash
echo mock-build
MOCK
cat > bin/flutter <<'MOCK'
#!/usr/bin/env bash
set -eu
while [[ "$1" != --output ]]; do shift; done
out="$2"
test ! -e "$out/main.dart.old.js.gz"
[[ "${TEST_FAIL:-0}" == 0 ]] || exit 1
for path in index.html precache_manifest.json flutter_bootstrap.js main.dart.current.wasm main.dart.current.js; do
  printf '%s' "$path" > "$out/$path"
done
MOCK
chmod +x bin/go bin/flutter
export PATH="$PWD/bin:$PATH"
if TEST_FAIL=1 bash "$script"; then exit 1; fi
test "$(cat public/index.html)" = last-good
bash "$script"
test ! -e public/main.dart.old.js.gz
test "$(cat public/.last_build_id)" = mock-build
test "$(gzip -cd public/main.dart.current.js.gz)" = main.dart.current.js
! compgen -G '.neoagent-web.*' >/dev/null
