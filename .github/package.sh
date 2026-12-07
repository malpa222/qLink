#!/usr/bin/env bash
set -euo pipefail

os=$(go env GOOS)
platform=$os-$(go env GOARCH)
[[ $platform == "$1" ]] || { echo "Expected $1, got $platform" >&2; exit 1; }
case $platform in
    linux-amd64)
        target=x86_64-unknown-linux-gnu
        digest=76922089e81b702c1fc55dea80ea8a8bcbf517949b86853c3a73073a19ae90fc ;;
    linux-arm64)
        target=aarch64-unknown-linux-gnu
        digest=efcb5f66d7722438a45e765c13a9ce50c147573f76b82b2a066d17ea03546f5d ;;
    darwin-amd64)
        target=x86_64-apple-darwin
        digest=8bc749fdd7bf5e2083870aa12b0aa0334c918f60808c2d68240d10828718afa2 ;;
    darwin-arm64)
        target=aarch64-apple-darwin
        digest=28cf8b970f6ecd55ddd5787af2faa90bc256d2c543dac2945d5a533481aa168c ;;
    windows-amd64)
        target=x86_64-pc-windows-msvc
        digest=6d22e3fbd024e5415979889984042179b21bd945058991542d2f44f2239a26f5
        export PATH="$(cygpath -u "$MSYS_ROOT")/ucrt64/bin:$PATH" ;;
    *) exit 1 ;;
esac

work=$(mktemp -d "$PWD/.package.XXXXXX")
trap 'rm -rf -- "$work"' EXIT
version=$(go list -m -f '{{.Version}}' github.com/relatedb/relate/clients/go)
fetch() { curl --fail --silent --show-error --location --retry 3 "$1" -o "$2"; }
fetch "https://github.com/relatedb/relate/releases/download/$version/relate-ffi-$target.tar.gz" "$work/ffi.tar.gz"
(
    cd "$work"
    if [[ $os == darwin ]]; then
        echo "$digest  ffi.tar.gz" | shasum -a 256 -c -
    else
        echo "$digest  ffi.tar.gz" | sha256sum -c -
    fi
    tar -xzf ffi.tar.gz
)

export CGO_ENABLED=1 CGO_LDFLAGS="-L$work"
exe=open-adr
ldflags='-s -w'
case $os in
    linux)
        lib=librelate_ffi.so
        ldflags+=' -r $ORIGIN' ;;
    darwin)
        lib=librelate_ffi.dylib
        install_name_tool -id "@rpath/$lib" "$work/$lib"
        codesign --force --sign - "$work/$lib"
        ldflags+=' -extldflags=-Wl,-rpath,@executable_path' ;;
    windows)
        lib=relate_ffi.dll
        exe=open-adr.exe
        export CGO_LDFLAGS="-L$(cygpath -m "$work")"
        (cd "$work" && gendef "$lib" && dlltool --dllname "$lib" --def relate_ffi.def --output-lib librelate_ffi.dll.a) ;;
esac

case $2 in
    test)
        export LD_LIBRARY_PATH="$work"
        go test -count=1 ./...
        bash tests/run.sh
        exit 0 ;;
    build) mkdir -p dist "$work/bundle" "$work/project" ;;
    *) echo "Expected test or build" >&2; exit 2 ;;
esac

go build -trimpath -ldflags "$ldflags" -o "$work/bundle/$exe" .
go build -o "$work/client$(go env GOEXE)" ./tests/client
mv "$work/$lib" "$work/bundle/"
cp LICENSE.md "$work/bundle/"
for notice in LICENSE THIRDPARTY-NOTICES.md; do
    fetch "https://raw.githubusercontent.com/relatedb/relate/$version/$notice" "$work/bundle/RELATE-$notice"
done

if [[ $os == windows ]]; then
    archive="open-adr-$platform.zip"
    (cd "$work/bundle" && 7z a -tzip "$work/$archive" .)
    (cd "$work" && sha256sum "$archive" > SHA256SUMS)
    pwsh -NoProfile -File ./install.ps1 -FromDir "$work" -InstallDir "$work/install"
    server="$work/install/$exe"
else
    archive="open-adr-$platform.tar.gz"
    tar -czf "$work/$archive" -C "$work/bundle" .
    (cd "$work" && shasum -a 256 "$archive" > SHA256SUMS)
    OPEN_ADR_PREFIX="$work/install" sh install.sh --from-dir "$work"
    server="$work/install/bin/$exe"
fi
mv "$work/$archive" dist/

# Run from a fresh consumer project, not from beside the executable.
client="$work/client$(go env GOEXE)"
cd "$work/project"
"$client" "$server" list '{}' | jq -e '.response.structuredContent == []'
