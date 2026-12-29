#!/bin/sh
set -eu
case "$(uname -sm)" in
    "Darwin arm64") platform=macos-arm64 ;;
    "Linux aarch64") platform=linux-aarch64 ;;
    *) echo "Ferro Desktop requires macOS arm64 or Linux aarch64." >&2; exit 1 ;;
esac
exec "$(dirname "$0")/ferro-desktop-$platform" "$@"
