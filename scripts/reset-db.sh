#!/usr/bin/env bash
# Empties every table in the compose databases (schema stays). For local
# benchmark runs only.
set -euo pipefail
cd "$(dirname "$0")/.."
tables=$(docker compose exec -T mysql mysql -N -ulexicon -p"${MYSQL_PASSWORD:-lexicon}" lexicon \
  -e "SELECT table_name FROM information_schema.tables WHERE table_schema='lexicon' AND table_name <> 'schema_migrations'" 2>/dev/null)
sql="SET FOREIGN_KEY_CHECKS=0;"
for t in $tables; do sql="$sql TRUNCATE TABLE $t;"; done
docker compose exec -T mysql mysql -ulexicon -p"${MYSQL_PASSWORD:-lexicon}" lexicon -e "$sql" 2>/dev/null
docker compose exec -T postgres psql -q -U lexicon -d lexicon_tm -c "TRUNCATE tm_entries, tm_sync"
echo "reset"
