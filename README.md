# Wallet

REST API для пополнения, списания и получения баланса кошелька. Сервис написан на Go и использует PostgreSQL.

## Запуск

```sh
docker compose --env-file config.env up --build
```

API доступен на `http://localhost:8080`. Настройки находятся в [`config.env`](config.env), миграции применяются при запуске.

## Остановка

```sh
docker compose --env-file config.env down
```

## Остановка с удалением хранилища

```sh
docker compose --env-file config.env --profile test down -v
```

Флаг `-v` удаляет том PostgreSQL со всеми данными базы.

## Тесты

Юнит-тесты

```sh
go test ./...
```

HTTP-сценарии и нагрузочный тест с PostgreSQL

```sh
docker compose --env-file config.env --profile test up --build
```

Отчёт записывается в `test-results/wallet-tests.txt`. Параметр `WALLET_TEST_SEED_COUNT` задаёт количество случайных кошельков, которые добавляются перед тестами. Значение `0` пропускает заполнение.

## Примеры curl

Пополнение на 100

```sh
curl -i http://localhost:8080/api/v1/wallet \
  -H 'Content-Type: application/json' \
  -d '{"valletId":"7d2d05b7-f7dd-44e2-8b5f-405028121e12","operationType":"DEPOSIT","amount":100}'
```

Списание 40 с того же кошелька

```sh
curl -i http://localhost:8080/api/v1/wallet \
  -H 'Content-Type: application/json' \
  -d '{"valletId":"7d2d05b7-f7dd-44e2-8b5f-405028121e12","operationType":"WITHDRAW","amount":40}'
```

При успешном пополнении или списании API возвращает `200` и `{"message":"OK"}`.

Получение баланса

```sh
curl -i http://localhost:8080/api/v1/wallets/7d2d05b7-f7dd-44e2-8b5f-405028121e12
```

Проверка доступности HTTP-сервера

```sh
curl -i http://localhost:8080/ready
```
