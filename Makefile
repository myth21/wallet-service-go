rs:
	docker compose --env-file config.env restart app

# Запустить приложение и PostgreSQL, предварительно собрав образ
run:
	docker compose --env-file config.env up -d
	
# Запустить приложение и PostgreSQL, предварительно собрав образ
up:
	docker compose --env-file config.env up --build

# Запустить контейнеры в фоновом режиме
up-d:
	docker compose --env-file config.env up --build -d

# Остановить контейнеры
stop:
	docker compose --env-file config.env stop

# Остановить контейнеры
down:
	docker compose --env-file config.env down

# Остановить контейнеры и удалить данные PostgreSQL
clean:
	docker compose --env-file config.env down -v

# Посмотреть логи
logs:
	docker compose --env-file config.env logs -f

# Посмотреть состояние контейнеров
ps:
	docker compose --env-file config.env ps


.PHONY: dev

dev:
	docker compose --env-file config.env up -d db
	# Иначе порт 8080 занят контейнером wallet_app.
	docker compose --env-file config.env stop app
	set -a && . ./config.env && set +a && \
	DB_HOST=localhost DB_PORT=$${POSTGRES_PORT} go run ./cmd/wallet