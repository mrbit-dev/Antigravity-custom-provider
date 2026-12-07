#!/usr/bin/env sh
set -eu
ROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
INSTALL_DIR=${ARG_LUNA_INSTALL_DIR:-"$HOME/.local/bin"}
command -v go >/dev/null 2>&1 || { printf '%s\n' 'Go 1.22+ is required.' >&2; exit 1; }
case "$(go version)" in go1.[2-9][2-9]*|go1.[3-9]*) ;; *) printf '%s\n' 'Unsupported Go version.' >&2; exit 1 ;; esac
mkdir -p "$INSTALL_DIR"
go build -trimpath -ldflags '-s -w' -o "$INSTALL_DIR/arg-luna" "$ROOT/cmd/arg-luna"
printf 'Installed %s\n' "$INSTALL_DIR/arg-luna"
