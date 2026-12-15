#!/usr/bin/env bash
# Triggers the lexicon job on the local Jenkins and waits for its result.
# Needs JENKINS_ADMIN_PASSWORD (from .env).
set -euo pipefail
cd "$(dirname "$0")/../.."
[ -f .env ] && set -a && . ./.env && set +a
J=${JENKINS_URL:-http://127.0.0.1:8081}
auth=(-u "admin:${JENKINS_ADMIN_PASSWORD:?}")
jar=$(mktemp)
crumb=$(curl -sf -c "$jar" "${auth[@]}" "$J/crumbIssuer/api/json" | sed -E 's/.*"crumbRequestField":"([^"]+)".*"crumb":"([^"]+)".*/\1:\2/; s/.*"crumb":"([^"]+)".*"crumbRequestField":"([^"]+)".*/\2:\1/')
next=$(curl -sf "${auth[@]}" "$J/job/lexicon/api/json?tree=nextBuildNumber" | sed -E 's/.*"nextBuildNumber":([0-9]+).*/\1/')
curl -sf -b "$jar" "${auth[@]}" -H "$crumb" -X POST "$J/job/lexicon/build" >/dev/null
rm -f "$jar"
echo "build #$next queued"
until r=$(curl -sf "${auth[@]}" "$J/job/lexicon/$next/api/json?tree=result,building" 2>/dev/null) && [[ $r == *'"building":false'* ]]; do sleep 5; done
curl -sf "${auth[@]}" "$J/job/lexicon/$next/consoleText" > "ci-build-$next.log"
echo "$r"
[[ $r == *'"result":"SUCCESS"'* ]]
