#!/bin/sh

set -e

echo "⏳ Ожидание базы данных..."
 while ! pg_isready -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" > /dev/null 2>&1; do
   sleep 1
 done

echo "🚀 Запуск миграций..."
migrate -path /app/migrations -database "postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=disable" up

echo "✅ Миграции выполнены. Запуск приложения..."
exec "$@"