# Subscription Aggregator

REST-сервис для учета онлайн-подписок пользователей. Проект был сделан как тестовое задание: сервис позволяет хранить данные о подписках, редактировать их, получать список записей и считать общую стоимость подписок за заданный период.
Основная идея: у пользователя может быть несколько подписок на разные сервисы, у каждой подписки есть цена, дата начала и, при необходимости, дата окончания. На основе этих данных можно получить сумму расходов за выбранный промежуток времени.

## Используемый стек

В проекте используются:
- Go - основной язык разработки;
- PostgreSQL - база данных;
- chi - HTTP-роутер;
- pgx - работа с PostgreSQL;
- slog - логирование;
- golang-migrate - миграции базы данных;
- swaggo/swag - генерация Swagger-документации;
- Docker Compose - запуск приложения и базы данных.

## Запуск проекта

Для запуска достаточно выполнить команду из корня проекта:

```bash
docker compose up --build
```

После сборки и запуска контейнеров API будет доступно по адресу:

```text
http://localhost:8080
```

Swagger UI доступен здесь:

```text
http://localhost:8080/swagger/index.html
```

## Миграции базы данных

Для инициализации базы используется `golang-migrate`. В `docker-compose.yml` добавлен отдельный сервис `migrate`, который применяет SQL-миграции после запуска PostgreSQL.
Файлы миграций находятся в папке:

```text
migrations/
```

При необходимости миграции можно применить вручную:

```bash
migrate -path migrations \
  -database "postgres://postgres:postgres@localhost:5432/subscriptions_db?sslmode=disable" \
  up
```

## Переменные окружения

Пример файла с настройками находится в `.env.example`.

| Переменная | Описание |
| --- | --- |
| `APP_PORT` | порт, на котором запускается HTTP-сервер |
| `DB_HOST` | хост PostgreSQL |
| `DB_PORT` | порт PostgreSQL |
| `DB_USER` | пользователь базы данных |
| `DB_PASSWORD` | пароль пользователя базы данных |
| `DB_NAME` | название базы данных |
| `DB_SSLMODE` | режим SSL для подключения к базе |
| `LOG_LEVEL` | уровень логирования: `debug`, `info`, `warn`, `error` |

В docker compose для подключения приложения к базе используется имя сервиса PostgreSQL, поэтому обычно значения выглядят так:

```env
DB_HOST=postgres
DB_PORT=5432
```

## API

Сервис реализует CRUD-операции для подписок, получение списка с фильтрами и отдельный метод для подсчета общей суммы.

### Создание подписки

```bash
curl -X POST http://localhost:8080/api/v1/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

### Получение подписки по ID

```bash
curl http://localhost:8080/api/v1/subscriptions/{id}
```

### Обновление подписки

```bash
curl -X PUT http://localhost:8080/api/v1/subscriptions/{id} \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 500,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025",
    "end_date": "12-2025"
  }'
```

### Удаление подписки

```bash
curl -X DELETE http://localhost:8080/api/v1/subscriptions/{id}
```

### Получение списка подписок

```bash
curl "http://localhost:8080/api/v1/subscriptions?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&service_name=Yandex&limit=10&offset=0"
```

В списке поддерживаются фильтры по пользователю и названию сервиса, а также простая пагинация через `limit` и `offset`.

### Подсчет суммы за период

```bash
curl "http://localhost:8080/api/v1/subscriptions/total?from=01-2025&to=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&service_name=Yandex%20Plus"
```

Параметры `from` и `to` обязательны. Они передаются в формате `MM-YYYY`. Фильтры `user_id` и `service_name` можно не указывать, тогда сумма будет считаться по всем подходящим подпискам.

## Формат дат

В API даты передаются в формате:

```text
MM-YYYY
```

Например:

```text
07-2025
```

В базе данных такие значения хранятся как обычная дата первого дня месяца. Например, `07-2025` преобразуется в `2025-07-01`. Это сделано для того, чтобы проще работать с периодами и считать количество активных месяцев.
