#!/usr/bin/env bash
# Loads the memory and evaluation releases of docs/evaluation-protocol.md
# into an empty registry and builds the index from memory releases only.
set -euo pipefail
cd "$(dirname "$0")/../.."
./scripts/reset-db.sh
./bin/lexicon load -q -manifest datasets/manifests/keepassxc.json -project keepassxc-eval \
  -releases 2.7.6,2.7.7,2.7.8,2.7.9,2.7.10,2.8.0 -holdout 2.8.0 -locales de,fr,ja,ru,es,zh_CN > results/raw/load-keepassxc-eval.jsonl
./bin/lexicon load -q -manifest datasets/manifests/firefox-ios.json -project firefox-ios-eval \
  -releases 2026-09-24,2026-10-23,2026-12-14 -holdout 2026-12-14 -locales de,fr,ja,ru,es-ES,zh-CN > results/raw/load-firefox-ios-eval.jsonl
(cd worker && WORKER_TOKEN=${WORKER_TOKEN:-change-me} .venv/bin/python -m lexicon_worker reconcile)
