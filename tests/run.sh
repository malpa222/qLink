#!/usr/bin/env bash
set -euo pipefail

if (( $# == 0 )); then
    scenarios=(add link search)
elif [[ $# == 1 && $1 =~ ^(add|link|search)$ ]]; then
    scenarios=("$1")
else
    echo "Usage: $0 [add|link|search]" >&2
    exit 2
fi
command -v jq >/dev/null || { echo 'These tests require jq' >&2; exit 1; }

cd "$(dirname "$0")/.."
tests=$PWD/tests
bin=$(mktemp -d "${TMPDIR:-/tmp}/open-adr.XXXXXX")
trap 'rm -rf -- "$bin"' EXIT
go build -o "$bin/open-adr" .
go build -o "$bin/client" ./tests/client
mkdir -p "$tests/runs"
run=$(mktemp -d "$tests/runs/$(date -u +%Y%m%dT%H%M%S.%N)-XXXXXX")

call() {
    local tool=$1 args=$2 check=$3 entry status=0
    printf '\n> %s %s\n' "$tool" "$args"
    entry=$("$bin/client" "$bin/open-adr" "$tool" "$args" | tee -a transcript.jsonl) || status=$?
    jq 'if .error then .error elif .response.isError then .response else .response.structuredContent end' <<<"$entry"
    if (( status )); then exit "$status"; fi
    if ! jq -e ".response | ($check)" <<<"$entry" >/dev/null; then
        echo "FAIL: $tool expected $check" >&2
        exit 1
    fi
}

expect() {
    call "$1" "$2" "(.isError != true) and (.structuredContent | ($3))"
}

reject() {
    call "$1" "$2" '.isError == true and (.content[0].text | length > 0)'
}

failed=0
for scenario in "${scenarios[@]}"; do
    dir=$run/$scenario
    mkdir "$dir"
    printf '\n=== %s ===\n' "$scenario"
    # Keep errexit active inside the scenario, but run the others after a failure.
    set +e
    (
        set -e
        cd "$dir"
        source "$tests/scenarios/$scenario.sh"
    )
    status=$?
    set -e
    if (( status )); then
        echo "FAIL: $scenario" >&2
        failed=1
    else
        echo "PASS: $scenario"
    fi
    printf 'Transcript: %s/transcript.jsonl\n' "$dir"
    if [[ -d $dir/docs/adr ]]; then
        printf 'Inspect: %q %s %s\n' "$tests/inspect.sh" "$scenario" "${run##*/}"
    fi
done
exit "$failed"
