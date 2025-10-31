#!/usr/bin/env bash
set -euo pipefail

# Pasta de saída
OUT_DIR="_build"
mkdir -p "$OUT_DIR"

# Binaries nome base
BASE_NAME="portscan"

# Lista de targets (GOOS GOARCH)
# Adapte conforme quiser: removi 386 em darwin porque não existe
TARGETS=(
  "linux amd64"
  "linux arm64"
  "linux 386"
  "windows amd64"
  "windows 386"
  "darwin amd64"
  "darwin arm64"
)

echo "Building into $OUT_DIR ..."

for t in "${TARGETS[@]}"; do
  read -r GOOS GOARCH <<<"$t"

  # Monta nome do arquivo seguindo o formato solicitado
  BIN_NAME="${BASE_NAME}-${GOOS}-${GOARCH}"
  EXT=""
  if [[ "$GOOS" == "windows" ]]; then
    EXT=".exe"
  fi

  OUT_BIN_PATH="${OUT_DIR}/${BIN_NAME}${EXT}"

  echo "=> Building $GOOS/$GOARCH -> $OUT_BIN_PATH"
  # Assegura ambiente limpo para build
  env GOOS="$GOOS" GOARCH="$GOARCH" go build -o "$OUT_BIN_PATH" .

  # Zipar o binário (coloca o binário na raiz do zip)
  ZIP_PATH="${OUT_DIR}/${BIN_NAME}.zip"
  echo "   Zipping -> $ZIP_PATH"
  # remove zip anterior caso exista
  rm -f "$ZIP_PATH"
  (cd "$OUT_DIR" && zip -q -9 "$(basename "$ZIP_PATH")" "$(basename "$OUT_BIN_PATH")")
done

echo "All builds finished. Files in $OUT_DIR:"
ls -la "$OUT_DIR"
