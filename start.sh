#!/bin/bash

set -e

docker rm -f rabbitmq postgres 2>/dev/null || true

docker run -d \
  --hostname rabbit \
  --name rabbitmq \
  -p 5672:5672 \
  -p 15672:15672 \
  rabbitmq:3-management

docker run -d \
  --name postgres \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=jobsdb \
  -p 5432:5432 \
  postgres:15

# wait a moment for postgres to be ready
echo "Waiting for Postgres to be ready..."

until docker exec postgres pg_isready -U postgres -d jobsdb >/dev/null 2>&1; do
  sleep 1
done

echo "Postgres is ready"

#insert db schema
docker exec -i postgres psql -U postgres -d jobsdb < database/schema.sql


echo "RabbitMQ and Postgres are running"
echo "AMQP     : localhost:5672"
echo "Postgres : localhost:5432"
