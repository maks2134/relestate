# 🏠 RealEstate Rental Platform — Backend (Golang + Microservices)

RealEstate Rental Platform — это микросервисный бэкенд для сервиса аренды недвижимости, написанный на Go 1.25+ с использованием:

## Tech:
- 🧩 Fiber — скоростной HTTP-фреймворк;
- ⚙️ gRPC — для связи между микросервисами;
-  💾 PostgreSQL + sqlx — база данных и удобный слой работы с SQL;
-  JWT + Refresh Tokens — аутентификация и авторизация;

## 🚀 Быстрый старт (локально)
1) Установи зависимости:
    ``go mod tidy``


2) Настрой окружение:
`` POSTGRES_USER=postgres
   POSTGRES_PASSWORD=password
   POSTGRES_DB=authdb
   POSTGRES_HOST=db
   POSTGRES_PORT=5432
   JWT_SECRET=super_secret_key
   ACCESS_TOKEN_EXP_MIN=60
   REFRESH_TOKEN_EXP_DAYS=30
``


3) Запусти через Docker Compose: ``docker-compose up --build``


4) Применение миграций: ``migrate -path internal/db/migrations \
  -database "postgres://postgres:password@localhost:5432/authdb?sslmode=disable" up
``# relestate
