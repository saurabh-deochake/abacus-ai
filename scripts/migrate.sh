#!/bin/sh
set -e

echo "Running database migrations..."

# Wait for database to be ready
until pg_isready -h ${DB_HOST:-postgres} -p ${DB_PORT:-5432} -U ${DB_USER:-abacus}; do
  echo "Waiting for database..."
  sleep 2
done

# Run migrations in order
for migration in migrations/*.up.sql; do
  echo "Applying $migration..."
  psql -h ${DB_HOST:-postgres} -p ${DB_PORT:-5432} -U ${DB_USER:-abacus} -d ${DB_NAME:-abacus} -f "$migration"
done

echo "Migrations complete."
