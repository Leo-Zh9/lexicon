#!/usr/bin/env bash
# Imports the fixtures through a running API, then checks:
# - re-importing the same file writes nothing,
# - two draft exports of the same state are byte-identical,
# - a release export of an incomplete release is refused with a report.
set -euo pipefail
API=${API:-http://127.0.0.1:8080}
FIX=$(cd "$(dirname "$0")/../fixtures" && pwd)
p="ci-$(date +%s)"
field() { grep -o "\"$1\":[^,}]*" | head -1 | cut -d: -f2; }
sum256() { if command -v sha256sum >/dev/null; then sha256sum; else shasum -a 256; fi | cut -d' ' -f1; }
curl -sf -X POST "$API/api/projects" -H 'Content-Type: application/json' -d "{\"slug\":\"$p\",\"name\":\"$p\"}" >/dev/null
curl -sf -X POST "$API/api/projects/$p/releases" -H 'Content-Type: application/json' -d '{"name":"1"}' >/dev/null
imp() { curl -sf -X POST "$API/api/projects/$p/releases/1/files?resource=demo.ts&locale=$2" --data-binary @"$FIX/ts/$1"; }
imp demo_en.ts en >/dev/null
imp demo_de.ts de >/dev/null
again=$(imp demo_de.ts de)
writes=$(echo "$again" | field writes_total)
skipped=$(echo "$again" | field skipped)
[ "$writes" = 0 ] && [ "$skipped" = true ] || { echo "re-import wrote $writes rows"; exit 1; }
a=$(curl -sf "$API/api/projects/$p/releases/1/export?resource=demo.ts&locale=de&mode=draft" | sum256)
b=$(curl -sf "$API/api/projects/$p/releases/1/export?resource=demo.ts&locale=de&mode=draft" | sum256)
[ "$a" = "$b" ] || { echo "draft exports differ: $a $b"; exit 1; }
code=$(curl -s -o release-report.json -w '%{http_code}' "$API/api/projects/$p/releases/1/export?resource=demo.ts&locale=de")
[ "$code" = 422 ] || { echo "incomplete release export returned $code"; exit 1; }
echo "re-import writes=0, draft sha256=$a (twice), release export blocked with $(field errors < release-report.json) errors"
