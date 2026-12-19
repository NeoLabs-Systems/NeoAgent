#!/usr/bin/env bash
# Signs the APKs in $APKS with the private release key. See action.yml.
set -euo pipefail

if [ -z "${KEYSTORE_BASE64:-}" ] || [ -z "${KEYSTORE_PASSWORD:-}" ]; then
  echo "::error::The Android release key is not configured, so no APK can be released."
  exit 1
fi

build_tools="$(find "$ANDROID_HOME/build-tools" -mindepth 1 -maxdepth 1 -type d | sort -V | tail -n 1)"
apksigner="$build_tools/apksigner"
if [ ! -x "$apksigner" ]; then
  echo "::error::apksigner was not found in $ANDROID_HOME/build-tools."
  exit 1
fi

# Outside the workspace, so no artifact upload can pick the key up.
umask 077
work="$(mktemp -d "$RUNNER_TEMP/android-signing.XXXXXX")"
printf '%s' "$KEYSTORE_BASE64" | base64 --decode > "$work/release.p12"

legacy=(--ks "$LEGACY_KEYSTORE" --ks-pass env:LEGACY_PASSWORD)
release=(--ks "$work/release.p12" --ks-pass env:KEYSTORE_PASSWORD)
# Anyone can sign with the public key, so it must not share a user ID or
# accounts. It does keep permissions: AndroidX declares one signature permission
# in every app, and without this Android rejects the update as a duplicate.
"$apksigner" rotate --out "$work/lineage" \
  --old-signer "${legacy[@]}" --set-installed-data true \
  --set-shared-uid false --set-permission true --set-auth false \
  --set-rollback false \
  --new-signer "${release[@]}"

signed=0
while IFS= read -r apk; do
  [ -n "$apk" ] || continue
  "$apksigner" sign --lineage "$work/lineage" --rotation-min-sdk-version 28 \
    --v4-signing-enabled false \
    "${legacy[@]}" --next-signer "${release[@]}" "$apk"
  # What Android 9 and newer see must be the private key and nothing else.
  certs="$("$apksigner" verify --min-sdk-version 28 --print-certs "$apk" |
    sed -n 's/.*certificate SHA-256 digest: //p' | sort -u)"
  if [ "$certs" != "$CERTIFICATE_SHA256" ]; then
    echo "::error::$apk is not signed with the expected release certificate."
    exit 1
  fi
  "$apksigner" verify "$apk"
  echo "Signed $apk"
  signed=$((signed + 1))
done <<< "$APKS"

if [ "$signed" -eq 0 ]; then
  echo "::error::No APK was given to sign."
  exit 1
fi
