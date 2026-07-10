ENV_FILE = .env
ifneq ($(wildcard $(ENV_FILE)),)
include .env
export $(shell sed 's/=.*//' .env)
endif

DB_DEFAULT=postgres://${DB_USERNAME}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?${DB_QUERY_STRING}
DB := $(if $(url),$(url),$(DB_DEFAULT))

CUR_DIR := $(shell pwd)
UNAME := $(shell uname)

MIGRATION_TOOL_EXISTS = 0
ifneq ("$(wildcard $(CUR_DIR)/bin/migrate)","")
    MIGRATION_TOOL_EXISTS = 1
endif

run:
	go run cmd/main.go

bin:
	@mkdir -p bin

tool-migrate: bin
ifeq ($(MIGRATION_TOOL_EXISTS), 1)
	@echo "Migration tool has been existed."
else ifeq ($(UNAME), Linux)
	@curl -sSfL https://github.com/golang-migrate/migrate/releases/download/v4.15.1/migrate.linux-amd64.tar.gz | tar zxf - --directory /tmp \
	&& cp /tmp/migrate bin/
else ifeq ($(UNAME), Darwin)
	@curl -sSfL https://github.com/golang-migrate/migrate/releases/download/v4.15.1/migrate.darwin-amd64.tar.gz | tar zxf - --directory /tmp \
	&& cp /tmp/migrate bin/
else
	@echo "Your OS is not supported."
endif

migration: tool-migrate
	${CUR_DIR}/bin/migrate create -ext sql -dir ${CUR_DIR}/migrations/ $(name)

migrate: tool-migrate
	${CUR_DIR}/bin/migrate -path ${CUR_DIR}/migrations/ -database "$(DB)" -verbose up

mockgen:
	./generate_mock_unix.sh