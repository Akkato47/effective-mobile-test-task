# Subscription Service

Построен на основе [go-rest-starter](https://github.com/Akkato47/go-rest-starter).

## Запуск

```bash
docker compose up --build
```

Сервис поднимается на `http://localhost:8080`.
Swagger UI: `http://localhost:8080/swagger/`

### применить миграции
```
make migrate-up
```

### запустить сервер
```
make dev
```

### сгенерировать swagger-документацию
```
make swagger
```

## Миграции

```bash
migrate create -ext sql -dir ./migrations -seq <name>

make migrate-up
make migrate-down
```
