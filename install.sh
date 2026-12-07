#!/bin/sh
set -eu

fail() { echo "open-adr: $*" >&2; exit 1; }

install_open_adr() {
    case $(uname -s) in
        Linux) os=linux; lib=librelate_ffi.so ;;
        Darwin) os=darwin; lib=librelate_ffi.dylib ;;
        *) fail 'Expected Linux or macOS. On Windows use install.ps1.' ;;
    esac
    case $(uname -m) in
        x86_64|amd64) arch=amd64 ;;
        arm64|aarch64) arch=arm64 ;;
        *) fail 'Expected x86-64 or ARM64.' ;;
    esac
    archive=open-adr-$os-$arch.tar.gz
    prefix=${OPEN_ADR_PREFIX:-"$HOME/.local"}
    case $prefix in /*) ;; *) fail 'OPEN_ADR_PREFIX must be an absolute path.' ;; esac
    dest=$prefix/lib/open-adr
    link=$prefix/bin/open-adr
    if [ -L "$link" ]; then
        [ "$(readlink "$link")" = "$dest/open-adr" ] || fail "Unrelated link at $link"
    elif [ -e "$link" ]; then
        fail "File already exists at $link"
    fi
    if [ -L "$dest" ] || { [ -e "$dest" ] && [ ! -f "$dest/.installed" ]; }; then
        fail "Refusing to replace unmanaged installation at $dest"
    fi

    mkdir -p "$prefix/bin" "$prefix/lib"
    work=$(mktemp -d "$prefix/lib/.open-adr.XXXXXX")
    trap 'if [ -d "$work/old" ] && [ ! -e "$dest" ]; then mv "$work/old" "$dest" || exit 1; fi; rm -rf "$work"' EXIT
    trap 'exit 1' HUP INT TERM
    case $# in
        0) source=latest/download ;;
        1) printf '%s\n' "$1" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$' || fail 'Expected vX.Y.Z'
           source=download/$1 ;;
        2) [ "$1" = --from-dir ] || fail 'Expected --from-dir DIRECTORY'
           cp "$2/SHA256SUMS" "$2/$archive" "$work/" ;;
        *) fail 'Usage: install.sh [vX.Y.Z | --from-dir DIRECTORY]' ;;
    esac
    if [ "$#" -lt 2 ]; then
        for file in SHA256SUMS "$archive"; do
            curl -fsSL --proto '=https' --retry 3 "https://github.com/malpa222/open-adr/releases/$source/$file" -o "$work/$file"
        done
    fi
    (
        cd "$work"
        awk -v file="$archive" '$2 == file { print $1 "  " file; n++ } END { exit n != 1 }' SHA256SUMS > checksum || fail "Missing or ambiguous checksum for $archive"
        if command -v sha256sum >/dev/null; then sha256sum -c checksum; else shasum -a 256 -c checksum; fi
        mkdir new
        tar -xzf "$archive" -C new
        [ -x new/open-adr ] && [ -s "new/$lib" ] || fail 'Incomplete release archive'
        touch new/.installed
    )
    if [ -d "$dest" ]; then mv "$dest" "$work/old"; fi
    mv "$work/new" "$dest"
    if [ ! -L "$link" ]; then ln -s "$dest/open-adr" "$link"; fi
    echo "Installed $link"
    case :$PATH: in *:"$prefix/bin":*) ;; *) echo "Add $prefix/bin to PATH or use the absolute path in your MCP client." ;; esac
}

install_open_adr "$@"
