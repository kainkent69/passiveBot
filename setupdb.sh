#!/bin/bash

# 1. Database Config
export DB_USER="postgres"
export DB_PASS="Password1"
export DB_NAME="app"
export DB_PORT="4444"
export DB_TEST_URL="postgres://$DB_USER:$DB_PASS@localhost:$DB_PORT/$DB_NAME?sslmode=disable"
export TEST="TEST"

# 2. Reset the Container
docker rm -f my-postgres || true

# 3. Start Container
docker run --name my-postgres \
  -e POSTGRES_PASSWORD=$DB_PASS \
  --network  my-db-net   \
  -e POSTGRES_DB=$DB_NAME \
  -p $DB_PORT:5432 \
  -d postgres


# 4. Wait for it to be ready
echo "Waiting for database..."
until docker exec my-postgres pg_isready -U $DB_USER > /dev/null 2>&1; do
  sleep 1
done

# CRITICAL: Give the network bridge a moment to stabilize
sleep 2 

echo "Running migrations..."
goose -dir ./sql/migrations  postgres "$DB_TEST_URL" up

"$@"
