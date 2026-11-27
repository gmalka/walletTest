# Wallet

REST API для пополнения, списания и получения баланса кошелька. Сервис написан на Go и использует PostgreSQL.

## Запуск

```sh
docker compose up --build
```

API доступен на `http://localhost:8080`. Настройки находятся в [`config.env`](config.env), миграции применяются при запуске.

## Остановка

```sh
docker compose down
```

## Остановка с удалением хранилища

```sh
docker compose --profile test down -v
```

Флаг `-v` удаляет том PostgreSQL со всеми данными базы.

## API

Пополнение на 100. Для списания укажи `WITHDRAW` в поле `operationType`.

```sh
curl -i http://localhost:8080/api/v1/wallet \
  -H 'Content-Type: application/json' \
  -d '{"valletId":"7d2d05b7-f7dd-44e2-8b5f-405028121e12","operationType":"DEPOSIT","amount":100}'
```

При успешной операции API возвращает `200` и `{"message":"OK"}`.

Получение баланса того же кошелька

```sh
curl -i http://localhost:8080/api/v1/wallets/7d2d05b7-f7dd-44e2-8b5f-405028121e12
```

## Тесты

Юнит-тесты

```sh
go test ./...
```

HTTP-сценарии и нагрузочный тест с PostgreSQL

```sh
docker compose --profile test up --build
```

Отчёт записывается в `test-results/wallet-tests.txt`. Параметр `WALLET_TEST_SEED_COUNT` задаёт количество случайных кошельков, которые добавляются перед тестами. Значение `0` пропускает заполнение.
