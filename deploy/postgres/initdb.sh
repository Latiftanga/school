#!/bin/sh
# Runs once, when the PostgreSQL container starts with an empty data volume
# (the official postgres image executes scripts in /docker-entrypoint-initdb.d).
#
# It creates:
#   school_app   the role the web app connects as. It is NOT a superuser,
#                does NOT own the tables, and cannot bypass row-level
#                security, so tenant isolation always applies to it.
#                Table privileges are granted by the migrations.
#   school_test  a separate database for the storage integration tests.
#
# The admin role is POSTGRES_USER, created by the image itself. In
# development it is a superuser, which bypasses row-level security as
# onboarding requires. In production, use a dedicated owner role with
# BYPASSRLS instead of a superuser.
#
# To re-run this script, delete the data volume: docker compose down -v
set -eu

psql -v ON_ERROR_STOP=1 \
     -v app_password="$APP_DB_PASSWORD" \
     --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<'EOSQL'
CREATE ROLE school_app LOGIN PASSWORD :'app_password' NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE;
CREATE DATABASE school_test;
EOSQL
