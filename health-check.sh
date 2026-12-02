#!/usr/bin/env bash
set -u

if [ "$#" -eq 0 ]; then
  echo "No target given" >&2
  exit 2
fi

echo "OK: $1"
