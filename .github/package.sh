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
exe=qlink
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
        exe=qlink.exe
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

# Keep the standalone archives independent of Node and the npm manifests.
if [[ $os == windows ]]; then
    archive="qlink-$platform.zip"
    (cd "$work/bundle" && 7z a -tzip "$work/$archive" .)
    mkdir "$work/native"
    (cd "$work/native" && 7z x "../$archive")
else
    archive="qlink-$platform.tar.gz"
    tar -czf "$work/$archive" -C "$work/bundle" .
    mkdir "$work/native"
    tar -xzf "$work/$archive" -C "$work/native"
fi

# Stage both packages at exactly the tag version without changing the checkout.
mkdir "$work/launcher"
cp README.md LICENSE.md npm/qlink.cjs "$work/launcher/"
release=0.0.0-dev
if [[ ${GITHUB_REF_TYPE:-} == tag ]]; then release=${GITHUB_REF_NAME#v}; fi
jq --arg version "$release" '.version = $version | .optionalDependencies[] = $version' \
    npm/package.json > "$work/launcher/package.json"
node_os=${os/windows/win32}
cpu=$(go env GOARCH)
cpu=${cpu/amd64/x64}
jq -e --arg os "$node_os" --arg cpu "$cpu" --arg exe "$exe" '
    (.name + "-" + $os + "-" + $cpu) as $name |
    select(.optionalDependencies[$name] == .version) |
    {name: $name, version, license, repository, os: [$os], cpu: [$cpu], main: $exe} +
    (if $os == "linux" then {libc: ["glibc"]} else {} end)
' "$work/launcher/package.json" > "$work/bundle/package.json"

(cd "$work/launcher" && npm pack --silent)
(cd "$work/bundle" && npm pack --silent)
mv "$work/launcher/"*.tgz "$work/qlink.tgz"
mv "$work/bundle/"*.tgz "$work/qlink-$platform.tgz"

# Install the actual tarballs before publication, without hitting the registry.
client="$work/client$(go env GOEXE)"
(
    cd "$work/project"
    echo '{}' > package.json
    npm install --offline --ignore-scripts --no-audit --no-fund --include=optional \
        "../qlink.tgz" "../qlink-$platform.tgz"
    mkdir "other project"
    if [[ $os == windows ]]; then
        # Go's exec.Command cannot directly launch the npx.cmd shim.
        npx --offline -y @malpa222/qlink --help
        launcher=(node list '{}' node_modules/@malpa222/qlink/qlink.cjs)
    else
        launcher=(npx list '{}' --offline -y @malpa222/qlink)
    fi
    "$client" "${launcher[@]}" --project "other project" | jq -e '.response.structuredContent == []'
    [[ -d "other project/docs/adr" && ! -e docs/adr ]]
    "$client" "$work/native/$exe" list '{}' | jq -e '.response.structuredContent == []'
    [[ -d docs/adr ]]
)
mv "$work/$archive" "$work/qlink.tgz" "$work/qlink-$platform.tgz" dist/
