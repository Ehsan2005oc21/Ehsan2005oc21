#!/usr/bin/env bash
set -u

usage() {
  echo "Usage: $0 <url> [url...]" >&2
  exit 2
}

[ "$#" -ge 1 ] || usage

failed=0

for url in "$@"; do
  code=$(curl -s -o /dev/null -w '%{http_code}' --max-time 5 "$url" || true)
  if [[ "$code" =~ ^[23] ]]; then
    echo "OK    $url ($code)"
  else
    echo "FAIL  $url ($code)"
    failed=1
  fi
done

exit "$failed"
