#!/bin/sh
set -eu
DIR=/opt/ipcard/data
mkdir -p "$DIR"
exec 9>/var/lock/ipcard-update.lock
flock -n 9 || exit 0
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

fetch() {
  out=$1
  shift
  ok=0
  for url in "$@"; do
    if curl -fL --retry 3 --retry-delay 2 --max-time 240 -o "$out.partial" "$url"; then
      if tail -c 1024 "$out.partial" | tr -cd '[:print:]' | grep -q "MaxMind.com"; then
        mv "$out.partial" "$out"
        ok=1
        break
      fi
    fi
    rm -f "$out.partial"
  done
  [ "$ok" = 1 ]
}

fetch "$TMP/GeoLite2-City.mmdb" \
  "https://raw.githubusercontent.com/P3TERX/GeoLite.mmdb/download/GeoLite2-City.mmdb" \
  "https://cdn.jsdelivr.net/gh/P3TERX/GeoLite.mmdb@download/GeoLite2-City.mmdb"
fetch "$TMP/GeoLite2-ASN.mmdb" \
  "https://raw.githubusercontent.com/P3TERX/GeoLite.mmdb/download/GeoLite2-ASN.mmdb" \
  "https://cdn.jsdelivr.net/gh/P3TERX/GeoLite.mmdb@download/GeoLite2-ASN.mmdb"

mv "$TMP/GeoLite2-City.mmdb" "$DIR/GeoLite2-City.mmdb"
mv "$TMP/GeoLite2-ASN.mmdb" "$DIR/GeoLite2-ASN.mmdb"
chmod 644 "$DIR/GeoLite2-City.mmdb" "$DIR/GeoLite2-ASN.mmdb"
if [ "${IPCARD_NO_RESTART:-}" != 1 ]; then
  systemctl restart ipcard
fi
