#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
  echo "usage: $0 <url> [duration]" >&2
  exit 1
fi

URL="$1"
DURATION="${2:-30s}"

CMD=(wrk -t4 -c100 -d"$DURATION" "$URL")
printf 'running:'
printf ' %q' "${CMD[@]}"
printf '\n'
"${CMD[@]}"
