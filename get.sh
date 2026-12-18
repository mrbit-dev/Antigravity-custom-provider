#!/usr/bin/env sh
set -eu

REPO=${ARG_LUNA_REPO:-"mrbit-dev/Antigravity-custom-provider"}
VERSION=${ARG_LUNA_VERSION:-""}
INSTALL_DIR=${ARG_LUNA_INSTALL_DIR:-"$HOME/.local/bin"}
DO_SYNC=1

for arg in "$@"; do
  case "$arg" in
    --no-sync) DO_SYNC=0 ;;
    --sync) DO_SYNC=1 ;;
    --version=*) VERSION=${arg#--version=} ;;
    --dir=*) INSTALL_DIR=${arg#--dir=} ;;
  esac
done

OS_RAW=$(uname -s)
case "$OS_RAW" in
  Linux) OS="linux" ;;
  Darwin) OS="darwin" ;;
  *) printf 'Unsupported OS: %s\n' "$OS_RAW" >&2; exit 1 ;;
esac

ARCH_RAW=$(uname -m)
case "$ARCH_RAW" in
  x86_64|amd64) ARCH="amd64" ;;
  arm64|aarch64) ARCH="arm64" ;;
  *) printf 'Unsupported architecture: %s\n' "$ARCH_RAW" >&2; exit 1 ;;
esac

ASSET="arg-luna-${OS}-${ARCH}"

download() {
  url=$1
  dest=$2
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$url" -o "$dest"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO "$dest" "$url"
  else
    printf 'curl or wget is required.\n' >&2
    exit 1
  fi
}

if [ -z "$VERSION" ]; then
  API_URL="https://api.github.com/repos/${REPO}/releases/latest"
  TMP_META=$(mktemp)
  download "$API_URL" "$TMP_META"
  VERSION=$(sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$TMP_META" | head -n 1)
  rm -f "$TMP_META"
  if [ -z "$VERSION" ]; then
    printf 'Failed to resolve latest release tag from %s.\n' "$REPO" >&2
    exit 1
  fi
fi

TMP_DIR=$(mktemp -d)
trap 'rm -rf "$TMP_DIR"' EXIT

BASE_URL="https://github.com/${REPO}/releases/download/${VERSION}"
download "${BASE_URL}/${ASSET}" "${TMP_DIR}/${ASSET}"
download "${BASE_URL}/SHA256SUMS.txt" "${TMP_DIR}/SHA256SUMS.txt"

EXPECTED=$(awk -v f="$ASSET" '$2 == f || $2 == ("*" f) { print tolower($1); exit }' "${TMP_DIR}/SHA256SUMS.txt")
if [ -z "$EXPECTED" ]; then
  printf 'Fail-closed: SHA256SUMS.txt missing entry for %s.\n' "$ASSET" >&2
  exit 1
fi

if command -v sha256sum >/dev/null 2>&1; then
  ACTUAL=$(sha256sum "${TMP_DIR}/${ASSET}" | awk '{ print tolower($1) }')
elif command -v shasum >/dev/null 2>&1; then
  ACTUAL=$(shasum -a 256 "${TMP_DIR}/${ASSET}" | awk '{ print tolower($1) }')
else
  printf 'Fail-closed: sha256sum or shasum is required for checksum verification.\n' >&2
  exit 1
fi

if [ "$ACTUAL" != "$EXPECTED" ]; then
  printf 'Fail-closed: SHA-256 mismatch for %s (expected %s, got %s).\n' "$ASSET" "$EXPECTED" "$ACTUAL" >&2
  exit 1
fi

mkdir -p "$INSTALL_DIR"
chmod 0755 "${TMP_DIR}/${ASSET}"
mv -f "${TMP_DIR}/${ASSET}" "${INSTALL_DIR}/arg-luna"
printf 'Installed %s (%s, SHA-256 verified)\n' "${INSTALL_DIR}/arg-luna" "$VERSION"

if [ "$DO_SYNC" -eq 1 ]; then
  "${INSTALL_DIR}/arg-luna" install --sync
  "${INSTALL_DIR}/arg-luna" doctor
fi
