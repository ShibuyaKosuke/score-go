#!/bin/sh
# Chordino（NNLS Chroma Vamp プラグイン, GPL-2.0）を macOS (Apple Silicon) 向けにビルドして vamp/ に置く。
set -eu
cd "$(dirname "$0")"
brew list vamp-plugin-sdk >/dev/null 2>&1 || brew install vamp-plugin-sdk
brew list boost >/dev/null 2>&1 || brew install boost

mkdir -p build vamp
[ -d build/nnls-chroma ] || git clone --depth 1 https://github.com/c4dm/nnls-chroma.git build/nnls-chroma
SDK=/opt/homebrew/opt/vamp-plugin-sdk

make -C build/nnls-chroma -f Makefile.osx \
    VAMP_SDK_DIR="$SDK/include" BOOST_ROOT=/opt/homebrew/include \
    ARCHFLAGS="-arch arm64 -mmacosx-version-min=12.0" \
    LDFLAGS="-arch arm64 -dynamiclib -install_name nnls-chroma.dylib $SDK/lib/libvamp-sdk.a -exported_symbols_list vamp-plugin.list -framework Accelerate"

cp build/nnls-chroma/nnls-chroma.dylib build/nnls-chroma/nnls-chroma.cat build/nnls-chroma/nnls-chroma.n3 vamp/
