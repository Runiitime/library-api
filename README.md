# Library API

REST API для управления библиотекой книг. Проект выполнен в рамках домашнего задания с YouTube-канала [@nilchanpub](https://www.youtube.com/@nilchanpub) для закрепления темы REST API.

## 📋 Содержание

- [Технологии](#-технологии)
- [Возможности](#-возможности)
- [Требования](#-требования)
- [Установка и запуск](#-установка-и-запуск)
- [Переменные окружения](#-переменные-окружения)
- [API Эндпоинты](#-api-эндпоинты)
- [Swagger документация](#-swagger-документация)
- [Структура проекта](#-структура-проекта)
- [Тестирование](#-тестирование)

## 🛠 Технологии

| Технология | Назначение |
|---|---|
| **Go 1.26.4** | Язык программирования |
| **PostgreSQL** | База данных |
| **slog** | Структурированное логирование |
| [github.com/cloudresty/go-env](https://github.com/cloudresty/go-env) | Загрузка переменных окружения |
| [Swagger](https://github.com/swaggo/swag) | Документация API |
| [github.com/gorilla/mux](https://github.com/gorilla/mux) | HTTP-роутер |
| [github.com/jackc/pgx/v5](https://github.com/jackc/pgx) | Драйвер PostgreSQL |
| [github.com/invopop/validation](https://github.com/invopop/validation) | Валидация входных данных |
| [github.com/stretchr/testify](https://github.com/stretchr/testify) | Тестирование |

## ✨ Возможности

- ➕ **Добавление книги** — создание новой записи в библиотеке
- 🗑 **Удаление книги** — удаление книги по её ID
- 🔄 **Изменение статуса `completed`** — отметка книги как прочитанной/непрочитанной
- 🔍 **Получение книги по ID** — поиск конкретной книги
- 📚 **Получение списка всех книг** — с возможностью фильтрации
- 🎯 **Фильтрация** — по флагу `completed` и/или по автору (`author`)

## 📦 Требования

- [Go](https://go.dev/dl/) 1.26.4 или выше
- [PostgreSQL](https://www.postgresql.org/download/) 16+
- [Docker](https://docs.docker.com/get-docker/) и [Docker Compose](https://docs.docker.com/compose/install/) (опционально, для контейнеризованного запуска)
- [golang-migrate](https://github.com/golang-migrate/migrate) (для ручного применения миграций)

## 🚀 Установка и запуск

### Вариант 1: Локальный запуск

1. **Клонируйте репозиторий:**

   ```bash
   git clone https://github.com/Runiitime/library-api.git
   cd library-api
   ```

2. **Установите зависимости:**

   ```bash
   go mod download
   ```

3. **Запустите PostgreSQL** и создайте базу данных (или используйте существующую).

4. **Настройте переменные окружения** (см. раздел [Переменные окружения](#-переменные-окружения)). Можно создать файл `.env` в корне проекта:

   ```env
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=admin
   DB_NAME=postgres
   ```

5. **Примените миграции** (если таблица `library` ещё не создана):

   ```bash
   migrate -path db/migrations -database "postgres://postgres:admin@localhost:5432/postgres?sslmode=disable" up
   ```

6. **Запустите приложение:**

   ```bash
   go run main.go
   ```

   Сервер будет доступен по адресу `http://localhost:9091`.

### Вариант 2: Запуск через Docker Compose

1. **Клонируйте репозиторий** (см. шаг 1 выше).

2. **Создайте файл `.env`** в корне проекта:

   ```env
   DB_HOST=db
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=admin
   DB_NAME=postgres
   ```

3. **Запустите контейнеры:**

   ```bash
   docker compose up --build
   ```

   Docker Compose поднимет два сервиса: `db` (PostgreSQL) и `api` (приложение). Миграции применяются автоматически через `entrypoint.sh` перед запуском сервера. API будет доступен по адресу `http://localhost:9091`.

## 🔧 Переменные окружения

| Переменная | Описание | Значение по умолчанию |
|---|---|---|
| `DB_HOST` | Хост базы данных | `localhost` |
| `DB_PORT` | Порт базы данных | `5432` |
| `DB_USER` | Имя пользователя БД | `postgres` |
| `DB_PASSWORD` | Пароль пользователя БД | `admin` |
| `DB_NAME` | Имя базы данных | `postgres` |

Значения по умолчанию заданы в `config/config.go` и используются, если переменная не установлена.

## 📡 API Эндпоинты

Базовый URL: `http://localhost:9091`

### Модель книги

```json
{
  "id": 1,
  "title": "Название книги",
  "review": "Рецензия или заметка",
  "author": "Автор",
  "pages": 320,
  "published_year": "2023",
  "completed": false,
  "created_at": "2026-01-15T10:30:00Z",
  "completed_at": null
}
```

> **Примечание:** в базе данных поле `published_year` хранится в колонке `published`, а в JSON-представлении используется `published_year`.

### 1. Создать книгу

**`POST /books`**

Тело запроса (поля `title`, `author`, `pages`, `published_year`, `completed`, `created_at` обязательны):

```json
{
  "title": "Мастер и Маргарита",
  "review": "Классика русской литературы",
  "author": "Михаил Булгаков",
  "pages": 480,
  "published_year": "1967",
  "completed": false,
  "created_at": "2026-01-15T10:30:00Z"
}
```

**Ответ:** `201 Created` с объектом книги, включая присвоенный `id`.

### 2. Получить книгу по ID

**`GET /books/{id}`**

**Ответ:** `200 OK` с объектом книги. Если книга не найдена — `404 Not Found`.

### 3. Получить список всех книг (с фильтрацией)

**`GET /books`**

Поддерживаются query-параметры:

| Параметр | Тип | Описание |
|---|---|---|
| `completed` | `bool` | Фильтр по статусу прочтения (`true` / `false`) |
| `author` | `string` | Фильтр по автору (от 3 до 50 символов, только буквы) |

Примеры:

```
GET /books
GET /books?completed=true
GET /books?author=Булгаков
GET /books?completed=false&author=Толстой
```

**Ответ:** `200 OK` с массивом книг.

### 4. Изменить статус `completed`

**`PATCH /books/{id}`**

Тело запроса:

```json
{
  "completed": true
}
```

**Ответ:** `204 No Content`. Если книга не найдена — `404 Not Found`.

### 5. Удалить книгу

**`DELETE /books/{id}`**

**Ответ:** `204 No Content`. Если книга не найдена — `404 Not Found`.

## 📖 Swagger документация

После запуска сервера интерактивная документация Swagger доступна по адресу:

```
http://localhost:9091/swagger/index.html
```

Спецификация в формате JSON доступна по пути `/swagger/doc.json`.

## 📁 Структура проекта

```
library-api/
├── .github/workflows/                      # CI/CD пайплайны
├── config/                                 # Загрузка конфигурации (переменные окружения)
│   └── config.go
├── db/migrations/                          # SQL-миграции для создания таблицы library
│   ├── 000001_create_library_table.up.sql
│   └── 000001_create_library_table.down.sql
├── docs/                                   # Сгенерированная Swagger-документация
├── handlers/                               # HTTP-обработчики и маршрутизация
│   ├── handlers.go
│   ├── handlers_test.go
│   └── server.go
├── logger/                                 # Инициализация slog
├── models/                                 # Модели данных и DTO
│   ├── book.go
│   └── dto.go
├── storage/                                # Работа с PostgreSQL (запросы, подключение)
│   ├── book.go
│   ├── postgres.go
│   ├── table.go
│   └── ...
├── Dockerfile                              # Многоступенчатая сборка образа
├── compose.yaml                            # Docker Compose (db + api)
├── entrypoint.sh                           # Ожидание БД и применение миграций
├── go.mod / go.sum                         # Зависимости Go
└── main.go                                 # Точка входа в приложение
```

## 🧪 Тестирование

Для запуска тестов выполните:

```bash
go test ./...
```

В проекте есть unit-тесты для HTTP-обработчиков (`handlers/handlers_test.go`), использующие моки хранилища и библиотеку `testify`.
