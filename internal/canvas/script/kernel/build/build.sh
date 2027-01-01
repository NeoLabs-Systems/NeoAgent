#!/bin/sh
# Builds ../kernel.wasm from Manifold, QuickJS-ng, kernel.cpp and seam.h.
# Only needed after a change to one of the two or for a new version of the libraries.
#
#   WASI_SDK=/path/to/wasi-sdk-35 WORK=/an/empty/folder ./build.sh
#
# The SDK: https://github.com/WebAssembly/wasi-sdk/releases/tag/wasi-sdk-35
set -eu

here=$(cd "$(dirname "$0")" && pwd)
sdk=$(cd "${WASI_SDK:?set it to the folder of wasi-sdk 35}" && pwd)
cd "${WORK:?set it to an empty folder}"

fetch() { # url, sha256, file
	curl -fsSL -o "$3" "$1"
	echo "$2  $3" | shasum -a 256 -c - >/dev/null
}
fetch https://github.com/elalish/manifold/releases/download/v4.0.0/manifold-4.0.0.tar.gz \
	97d9086a644211ae4baca6e4e4fd48ad4aea0450c8e704f058a98b6350457da2 manifold.tar.gz
fetch https://github.com/quickjs-ng/quickjs/releases/download/v0.19.0/quickjs-amalgam.zip \
	755a7a2f1c432402e31d7b7e903be09ce30d73a3be6ed4c9f219e1c0621946c7 quickjs.zip
mkdir manifold quickjs include include/manifold obj
tar xzf manifold.tar.gz -C manifold --strip-components 1
unzip -q quickjs.zip -d quickjs
cat >include/manifold/version.h <<'END'
#pragma once
#define MANIFOLD_VERSION_MAJOR 4
#define MANIFOLD_VERSION_MINOR 0
#define MANIFOLD_VERSION_PATCH 0
#define MANIFOLD_VERSION 4000000
END

# One thread and no exceptions: a failed assertion ends the instance, and the
# next model gets a new one.
common="-std=c++17 -fignore-exceptions -fno-rtti -msimd128 -mbulk-memory -DMANIFOLD_CROSS_SECTION=1 -DMANIFOLD_PAR=-1"
common="$common -Imanifold/include -Imanifold/src -Iinclude -Iquickjs"
export sdk common
ls manifold/src/*.cpp | xargs -P 8 -I{} sh -c '"$sdk/bin/wasm32-wasip1-clang++" -O3 $common -c {} -o obj/$(basename {} .cpp).o'
"$sdk/bin/wasm32-wasip1-clang++" -O2 $common -c "$here/kernel.cpp" -o obj/kernel.o
"$sdk/bin/wasm32-wasip1-clang" -O2 -DNDEBUG -D_GNU_SOURCE -DQUICKJS_NG_BUILD -w -c quickjs/quickjs-amalgam.c -o obj/quickjs.o
"$sdk/bin/wasm32-wasip1-clang++" -mexec-model=reactor -O2 -Wl,--gc-sections,--strip-all \
	-Wl,-z,stack-size=8388608 -Wl,--stack-first obj/*.o -o "${OUT:-$here/../kernel.wasm}"
