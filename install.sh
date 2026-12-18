#!/usr/bin/env sh
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
INSTALL_DIR=${ARG_LUNA_INSTALL_DIR:-"$HOME/.local/bin"}
DO_SYNC=0

for arg in "$@"; do
  case "$arg" in
    --sync) DO_SYNC=1 ;;
  esac
done

command -v go >/dev/null 2>&1 || { printf '%s\n' 'Go 1.22+ is required.' >&2; exit 1; }
case "$(go version)" in go1.[2-9][2-9]*|go1.[3-9]*) ;; *) printf '%s\n' 'Unsupported Go version.' >&2; exit 1 ;; esac
mkdir -p "$INSTALL_DIR"
go build -trimpath -ldflags '-s -w' -o "$INSTALL_DIR/arg-luna" "$ROOT/cmd/arg-luna"
printf 'Installed %s\n' "$INSTALL_DIR/arg-luna"

if [ "$DO_SYNC" -eq 1 ]; then
  "$INSTALL_DIR/arg-luna" install --sync
  "$INSTALL_DIR/arg-luna" doctor
fi
