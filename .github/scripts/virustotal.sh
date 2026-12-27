#!/usr/bin/env bash
set -euo pipefail

file=$1
if [ -z "${VT_API_KEY:-}" ]; then
  echo "::warning::There is no secret VIRUSTOTAL, so the file isn't scanned." >&2
  exit 0
fi

curl --fail --silent --show-error --max-time 300 \
  --header @- \
  --form "file=@$file" \
  https://www.virustotal.com/api/v3/files > /dev/null <<< "x-apikey: $VT_API_KEY"

sum=$(sha256sum "$file" | cut -d ' ' -f 1)
printf '\nVirusTotal: [scan of %s](https://www.virustotal.com/gui/file/%s)\n' "$(basename "$file")" "$sum"
