#!/bin/sh
# Builds ../h264.wasm from minih264 and h264.c.
# Only needed after a change to h264.c or for a new version of the library.
#
#   CLANG=/path/to/clang WORK=/an/empty/folder ./build.sh
#
# Any clang that knows wasm32 will do, with wasm-ld beside it or named in
# WASM_LD. No C library is needed: clang has the few functions built in.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
cd "${WORK:?set it to an empty folder}"

commit=5d2b0058143ae225a7eb9664bba1f7324ab4a098
curl -fsSL -o minih264e.h "https://raw.githubusercontent.com/lieff/minih264/$commit/minih264e.h"
echo "2e1741fd7eebd067d44410d089f7616f7283766fe79304d202a6ee94a4f7d365  minih264e.h" | shasum -a 256 -c - >/dev/null

mkdir include
: >include/stdio.h
echo '#define assert(condition) ((void)0)' >include/assert.h
cat >include/string.h <<'END'
#include <stddef.h>
#define memcpy __builtin_memcpy
#define memmove __builtin_memmove
#define memset __builtin_memset
END

"${CLANG:-clang}" --target=wasm32-unknown-unknown -O3 -msimd128 -mbulk-memory \
	-ffreestanding -fno-strict-aliasing -nostdlib -Iinclude -I. \
	-fuse-ld="${WASM_LD:-wasm-ld}" -Wl,--no-entry -Wl,--strip-all -Wl,--stack-first -Wl,-z,stack-size=1048576 \
	"$here/h264.c" -o "${OUT:-$here/../h264.wasm}"
