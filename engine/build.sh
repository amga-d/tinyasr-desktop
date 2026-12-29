#!/bin/sh
# Собирает tasr-bin и кладёт его вместе с моделями в ресурсы приложения.
# Запускать перед mygo build.
set -e
HERE=$(cd "$(dirname "$0")" && pwd)
case "$(uname -s)-$(uname -m)" in
  Darwin-arm64)
    TARGET=darwin-arm64 LIBS=
    # Та же минимальная macOS, что у приложения: иначе движок соберётся под текущую.
    export MACOSX_DEPLOYMENT_TARGET=13.0 ;;
  Linux-x86_64) TARGET=linux-amd64 LIBS="-lpthread -lm -ldl" ;;
  Linux-aarch64) TARGET=linux-arm64 LIBS="-lpthread -lm -ldl" ;;
  MINGW*-x86_64)
    TARGET=windows-amd64 EXE=.exe LIBS="-static -lws2_32 -luserenv -lntdll -lbcrypt -lsynchronization"
    export CARGO_BUILD_TARGET=x86_64-pc-windows-gnu ;;
  *) echo "unsupported system: $(uname -sm)" >&2; exit 1 ;;
esac
DEST="$HERE/../resources/$TARGET"
SRC="$HERE/.build/tinyasr"
REV=c2e03f26442ab2e4b9e14c3919a85eede2f86d84
HF=https://huggingface.co/TelegramMessenger/TinyASR/resolve/main/models

if [ ! -d "$SRC" ]; then
  git clone -q --filter=blob:none --sparse --no-checkout https://github.com/dkaraush/tinyasr.git "$SRC"
  git -C "$SRC" sparse-checkout set src include
  git -C "$SRC" checkout -q "$REV"
fi
cargo build --release --features c-api --manifest-path "$SRC/Cargo.toml"

mkdir -p "$DEST/models"
for f in en-ru-uk.tzf silero_vad.onnx; do
  [ -f "$DEST/models/$f" ] && continue
  curl -sSfL "$HF/$f.gz" | gunzip > "$DEST/models/$f.part"
  mv "$DEST/models/$f.part" "$DEST/models/$f"
done

cc -O2 -I"$SRC/include" "$HERE/tasr.c" "$SRC/target/$CARGO_BUILD_TARGET/release/libtinyasr.a" $LIBS -o "$DEST/tasr-bin$EXE"
echo "OK: $DEST"
