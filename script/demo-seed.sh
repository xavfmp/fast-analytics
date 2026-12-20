#!/bin/sh
# Remplit un site avec des visites fictives (démo publique).
# Usage : script/demo-seed.sh SITE_ID
# À lancer dans le dossier du docker-compose. EFFACE toutes les données du
# site indiqué avant de les régénérer : ne l'utilisez jamais sur un vrai site.
set -eu
site="${1:?usage: script/demo-seed.sh SITE_ID}"
case "$site" in ''|*[!0-9]*) echo "SITE_ID doit être un entier" >&2; exit 2;; esac
cd "$(dirname "$0")/.."
docker compose exec -T clickhouse sh -c \
  "clickhouse-client -u \"\$CLICKHOUSE_USER\" --password \"\$CLICKHOUSE_PASSWORD\" -d \"\$CLICKHOUSE_DB\" --param_site=$site --multiquery" \
  < script/demo-seed.sql
echo "site $site : données de démonstration régénérées"
