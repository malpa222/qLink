#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 1 || $# -gt 2 || ! $1 =~ ^(add|link|search)$ || ${2-} == */* ]]; then
    echo "Usage: $0 add|link|search [run-id]" >&2
    exit 2
fi
cd "$(dirname "$0")"
graph=
for candidate in "$PWD"/runs/*/"$1"/docs/adr; do
    [[ -d $candidate ]] || continue
    if [[ $# == 1 || $candidate == "$PWD/runs/$2/$1/docs/adr" ]]; then
        graph=$candidate
    fi
done
if [[ -z $graph ]]; then
    echo "No saved graph for $1 in ${2:-any run}." >&2
    exit 1
fi
printf 'Graph: %s\n' "$graph" >&2
exec go run ./inspect "$graph"
