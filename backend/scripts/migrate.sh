#!/usr/bin/env bash
# usage: migrate.sh up|down|status | create <name> sql
set -e
cd "$(dirname "$0")/.."
[ -f .env ] && set -a && . ./.env && set +a
goose -dir internal/database/migrations postgres "$DATABASE_URL" "$@"
