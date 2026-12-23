#!/bin/bash
# Устанавливает зависимости приложения и подготавливает базу данных.
# Рассчитан на Ubuntu/Debian. Повторный запуск безопасен.
set -euo pipefail

cd "$(dirname "$0")/.."

export POSTGRES_HOST="${POSTGRES_HOST:-localhost}"
export POSTGRES_PORT="${POSTGRES_PORT:-5432}"
export POSTGRES_DB="${POSTGRES_DB:-project-sem-1}"
export POSTGRES_USER="${POSTGRES_USER:-validator}"
export POSTGRES_PASSWORD="${POSTGRES_PASSWORD:-val1dat0r}"

GO_VERSION="1.23.12"
export PATH="$PATH:/usr/local/go/bin"

as_root() {
    if [ "$(id -u)" -eq 0 ]; then "$@"; else sudo "$@"; fi
}

as_postgres() {
    if [ "$(id -u)" -eq 0 ]; then runuser -u postgres -- "$@"; else sudo -u postgres "$@"; fi
}

app_psql() {
    PGPASSWORD="$POSTGRES_PASSWORD" psql -v ON_ERROR_STOP=1 \
        -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d "$POSTGRES_DB" "$@"
}

install_packages() {
    as_root apt-get update -qq
    as_root env DEBIAN_FRONTEND=noninteractive apt-get install -y -qq "$@"
}

install_go() {
    if command -v go >/dev/null 2>&1; then
        return
    fi

    local arch
    arch="$(dpkg --print-architecture)"
    echo "Установка Go ${GO_VERSION} (${arch})"
    curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-${arch}.tar.gz" -o /tmp/go.tar.gz
    as_root rm -rf /usr/local/go
    as_root tar -C /usr/local -xzf /tmp/go.tar.gz
    rm /tmp/go.tar.gz
}

# Поднимает локальный PostgreSQL, создаёт пользователя и базу данных.
setup_postgres() {
    if [ "$POSTGRES_HOST" != "localhost" ] && [ "$POSTGRES_HOST" != "127.0.0.1" ]; then
        echo "База данных на ${POSTGRES_HOST}:${POSTGRES_PORT} недоступна" >&2
        exit 1
    fi

    echo "Установка PostgreSQL"
    install_packages postgresql postgresql-client
    as_root systemctl enable --now postgresql || as_root service postgresql start

    until as_postgres pg_isready -q -p "$POSTGRES_PORT"; do
        sleep 1
    done

    as_postgres psql -v ON_ERROR_STOP=1 -p "$POSTGRES_PORT" \
        -v user="$POSTGRES_USER" -v password="$POSTGRES_PASSWORD" -v db="$POSTGRES_DB" <<'SQL'
SELECT format('CREATE ROLE %I LOGIN', :'user')
WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = :'user') \gexec
ALTER ROLE :"user" WITH LOGIN PASSWORD :'password';
SELECT format('CREATE DATABASE %I OWNER %I', :'db', :'user')
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = :'db') \gexec
SQL
}

command -v curl >/dev/null 2>&1 || install_packages curl ca-certificates

install_go

# В CI база уже запущена отдельным сервисом, тогда устанавливать её не нужно.
if ! command -v psql >/dev/null 2>&1 || ! app_psql -c 'SELECT 1' >/dev/null 2>&1; then
    setup_postgres
fi

app_psql <<'SQL'
CREATE TABLE IF NOT EXISTS prices (
    row_id      BIGSERIAL PRIMARY KEY,
    id          BIGINT         NOT NULL,
    name        TEXT           NOT NULL,
    category    TEXT           NOT NULL,
    price       NUMERIC(12, 2) NOT NULL,
    create_date DATE           NOT NULL
);
SQL

go mod download

echo "Окружение готово"
