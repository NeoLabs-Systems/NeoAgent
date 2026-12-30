#!/usr/bin/env bash
# Package a built Flutter Linux desktop bundle into .deb, Arch (.pkg.tar.zst),
# and AppImage installers for the target architecture (x64 or arm64).
#
# Usage:
#   bash scripts/package_linux_app.sh \
#     --version <semver> \
#     [--arch x64|arm64] \
#     [--flutter-dir flutter_app] \
#     [--dist-dir dist]
set -euo pipefail

usage() {
  cat <<'EOF'
Usage: package_linux_app.sh --version <version> [--arch x64|arm64] [--flutter-dir <dir>] [--dist-dir <dir>]
EOF
}

VERSION=""
ARCH_INPUT=""
FLUTTER_DIR="flutter_app"
DIST_DIR="dist"

while [ "$#" -gt 0 ]; do
  case "$1" in
    --version)
      VERSION="${2:-}"
      shift 2
      ;;
    --arch)
      ARCH_INPUT="${2:-}"
      shift 2
      ;;
    --flutter-dir)
      FLUTTER_DIR="${2:-}"
      shift 2
      ;;
    --dist-dir)
      DIST_DIR="${2:-}"
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage >&2
      exit 1
      ;;
  esac
done

if [ -z "$VERSION" ]; then
  echo "--version is required" >&2
  usage >&2
  exit 1
fi

normalize_arch() {
  local raw="${1:-$(uname -m)}"
  case "$raw" in
    x64|x86_64|amd64)
      FLUTTER_ARCH="x64"
      DEB_ARCH="amd64"
      LINUX_ARCH="x86_64"
      APPIMAGE_ARCH="x86_64"
      ;;
    arm64|aarch64)
      FLUTTER_ARCH="arm64"
      DEB_ARCH="arm64"
      LINUX_ARCH="aarch64"
      APPIMAGE_ARCH="aarch64"
      ;;
    *)
      echo "Unsupported Linux architecture: $raw" >&2
      exit 1
      ;;
  esac
}

write_desktop_entry() {
  local dest="$1"
  local exec_cmd="$2"
  local icon_ref="$3"
  printf '%s\n' \
    '[Desktop Entry]' \
    'Name=NeoAgent' \
    "Exec=$exec_cmd" \
    "Icon=$icon_ref" \
    'Terminal=false' \
    'Type=Application' \
    'Categories=Utility;' \
    > "$dest"
}

bundle_soloud_codecs() {
  local bundle_lib="$BUNDLE_DIR/lib"
  local soloud_plugin="$bundle_lib/libflutter_soloud_plugin.so"
  if [ ! -f "$soloud_plugin" ]; then
    return 0
  fi

  # flutter_soloud links its own prebuilt x86_64 libFLAC/ogg/opus/vorbis builds
  # when NO_OPUS_OGG_LIBS is unset, so bundle them alongside the plugin. On
  # arm64 builds compiled with NO_OPUS_OGG_LIBS=1, no external codec libs are
  # linked; still verify that every dynamic dependency resolves cleanly.
  if [ -z "${NO_OPUS_OGG_LIBS:-}" ]; then
    local soloud_dir
    soloud_dir=$(python3 - "$FLUTTER_DIR/.dart_tool/package_config.json" <<'PY'
import json, pathlib, sys, urllib.parse as u
cfg_path = pathlib.Path(sys.argv[1])
cfg = json.load(cfg_path.open())
pkg = next(x for x in cfg['packages'] if x['name'] == 'flutter_soloud')
root = pkg['rootUri']
print(u.urlparse(root).path if root.startswith('file:') else (cfg_path.parent / root).resolve())
PY
)
    cp -P "$soloud_dir"/linux/libs/*.so.* "$bundle_lib/"
    # shellcheck disable=SC2016
    patchelf --set-rpath '$ORIGIN' "$soloud_plugin"
    ldd "$soloud_plugin" | grep -E "FLAC|ogg|opus|vorbis"
  fi

  if ldd "$soloud_plugin" | grep -q "not found"; then
    echo "flutter_soloud still has unresolved libraries:" >&2
    ldd "$soloud_plugin" >&2
    exit 1
  fi
}

build_deb() {
  local pkg_root="$WORK_DIR/neoagent-deb"
  local app_dir="$pkg_root/opt/neoagent"
  local desktop_dir="$pkg_root/usr/share/applications"
  local bin_link_dir="$pkg_root/usr/local/bin"

  mkdir -p "$pkg_root/DEBIAN" "$app_dir" "$desktop_dir" "$bin_link_dir"
  cp -R "$BUNDLE_DIR"/* "$app_dir/"
  cp "$ICON_PATH" "$app_dir/app_icon.png"
  ln -sf "/opt/neoagent/$APP_BIN_NAME" "$bin_link_dir/neoagent"

  printf '%s\n' \
    'Package: neoagent' \
    "Version: $DEB_VERSION" \
    'Section: utils' \
    'Priority: optional' \
    "Architecture: $DEB_ARCH" \
    'Maintainer: NeoAgent <https://github.com/NeoLabs-Systems/NeoAgent>' \
    'Depends: libgtk-3-0t64 | libgtk-3-0, libkeybinder-3.0-0, libayatana-appindicator3-1' \
    'Recommends: network-manager, xdotool, gnome-screenshot | grim | kde-spectacle' \
    'Description: NeoAgent Flutter desktop app' \
    ' Lets NeoAgent see and control this computer. Screen capture uses' \
    ' gnome-screenshot, grim or spectacle; mouse and keyboard control uses' \
    ' xdotool and needs an X11 (Xorg) session.' \
    > "$pkg_root/DEBIAN/control"

  write_desktop_entry \
    "$desktop_dir/neoagent.desktop" \
    "/opt/neoagent/$APP_BIN_NAME" \
    "/opt/neoagent/app_icon.png"

  chmod 0755 "$pkg_root/DEBIAN"
  chmod 0644 "$pkg_root/DEBIAN/control"

  dpkg-deb --build "$pkg_root" "$DIST_DIR/neoagent-linux-${DEB_ARCH}-${VERSION}.deb"
}

build_pacman() {
  local arch_root="$WORK_DIR/neoagent-arch"
  local app_dir="$arch_root/opt/neoagent"
  local desktop_dir="$arch_root/usr/share/applications"
  local bin_link_dir="$arch_root/usr/bin"

  mkdir -p "$app_dir" "$desktop_dir" "$bin_link_dir"
  cp -R "$BUNDLE_DIR"/* "$app_dir/"
  cp "$ICON_PATH" "$app_dir/app_icon.png"
  ln -sf "/opt/neoagent/$APP_BIN_NAME" "$bin_link_dir/neoagent"

  write_desktop_entry \
    "$desktop_dir/neoagent.desktop" \
    "/opt/neoagent/$APP_BIN_NAME" \
    "/opt/neoagent/app_icon.png"

  fpm -s dir -t pacman \
    -n neoagent \
    -v "$DEB_VERSION" \
    --iteration 1 \
    --architecture "$LINUX_ARCH" \
    --maintainer "NeoAgent <https://github.com/NeoLabs-Systems/NeoAgent>" \
    --description "NeoAgent Flutter desktop app" \
    --depends gtk3 \
    --depends libkeybinder3 \
    --depends libayatana-appindicator \
    --pacman-optional-depends "networkmanager: network status detection" \
    --pacman-optional-depends "xdotool: mouse and keyboard control (X11 session)" \
    --pacman-optional-depends "grim: screen capture on wlroots compositors" \
    --pacman-optional-depends "gnome-screenshot: screen capture on GNOME" \
    --pacman-optional-depends "spectacle: screen capture on KDE" \
    -C "$arch_root" \
    --package "$DIST_DIR/neoagent-arch-${LINUX_ARCH}-${VERSION}-1.pkg.tar.zst" \
    .
}

build_appimage() {
  local appdir="$WORK_DIR/NeoAgent.AppDir"
  local appimagetool="$WORK_DIR/appimagetool-${APPIMAGE_ARCH}"

  mkdir -p "$appdir/usr"
  cp -R "$BUNDLE_DIR"/. "$appdir/usr/"
  cp "$ICON_PATH" "$appdir/app_icon.png"

  write_desktop_entry "$appdir/neoagent.desktop" "neoagent" "app_icon"

  {
    printf '%s\n' '#!/bin/sh'
    # shellcheck disable=SC2016
    printf '%s\n' 'HERE="$(dirname "$(readlink -f "$0")")"'
    # shellcheck disable=SC2016
    printf '%s\n' 'export LD_LIBRARY_PATH="$HERE/usr/lib${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"'
    # shellcheck disable=SC2016
    printf 'exec "$HERE/usr/%s" "$@"\n' "$APP_BIN_NAME"
  } > "$appdir/AppRun"
  chmod +x "$appdir/AppRun"

  curl -fsSL -o "$appimagetool" \
    "https://github.com/AppImage/AppImageKit/releases/download/continuous/appimagetool-${APPIMAGE_ARCH}.AppImage"
  chmod +x "$appimagetool"

  ARCH="$APPIMAGE_ARCH" APPIMAGE_EXTRACT_AND_RUN=1 "$appimagetool" \
    "$appdir" "$DIST_DIR/neoagent-linux-${APPIMAGE_ARCH}-${VERSION}.AppImage"
}

normalize_arch "$ARCH_INPUT"
DEB_VERSION="$(printf '%s' "$VERSION" | sed 's/-/~/g')"
BUNDLE_DIR="$FLUTTER_DIR/build/linux/$FLUTTER_ARCH/release/bundle"
ICON_PATH="$FLUTTER_DIR/linux/runner/resources/app_icon.png"

if [ ! -d "$BUNDLE_DIR" ]; then
  echo "Flutter Linux bundle directory not found: $BUNDLE_DIR" >&2
  exit 1
fi

APP_BIN=$(find "$BUNDLE_DIR" -maxdepth 1 -type f -executable | head -n 1)
if [ -z "$APP_BIN" ]; then
  echo "No executable found in $BUNDLE_DIR" >&2
  exit 1
fi
APP_BIN_NAME=$(basename "$APP_BIN")

mkdir -p "$DIST_DIR"
WORK_DIR="$(mktemp -d "${RUNNER_TEMP:-/tmp}/neoagent-linux-pkg.XXXXXX")"
trap 'rm -rf "$WORK_DIR"' EXIT

bundle_soloud_codecs
build_deb
build_pacman
build_appimage
