#!/bin/bash
# Разворачивает приложение и выводит в stdout IP-адрес сервера.
#
# С адресом сервера — развёртывание приложения и базы данных по ssh:
#   ./scripts/run.sh <IP> <путь к ключу>
#   SERVER_IP=<IP> SSH_KEY_PATH=<путь к ключу> ./scripts/run.sh
# Без адреса — запуск на текущей машине (так работает CI).
set -euo pipefail

cd "$(dirname "$0")/.."

SERVER_IP="${1:-${SERVER_IP:-}}"
SSH_KEY_PATH="${2:-${SSH_KEY_PATH:-}}"
SSH_USER="${SSH_USER:-ubuntu}"
REMOTE_DIR="price-service"
APP_PORT="${APP_PORT:-8080}"

run_local() {
    export PATH="$PATH:/usr/local/go/bin"
    export APP_PORT

    mkdir -p build
    go build -o build/app . >&2

    if [ -f build/app.pid ] && kill "$(cat build/app.pid)" 2>/dev/null; then
        sleep 1
    fi

    nohup ./build/app >build/app.log 2>&1 </dev/null &
    local pid=$!
    echo "$pid" >build/app.pid

    for _ in $(seq 1 30); do
        if ! kill -0 "$pid" 2>/dev/null; then
            break
        fi
        if curl -fs -o /dev/null "http://localhost:${APP_PORT}/api/v0/prices"; then
            echo "Приложение запущено на порту ${APP_PORT}" >&2
            echo "127.0.0.1"
            return
        fi
        sleep 1
    done

    echo "Приложение не запустилось:" >&2
    cat build/app.log >&2
    exit 1
}

deploy_remote() {
    if [ ! -f "$SSH_KEY_PATH" ]; then
        echo "Укажите путь к приватному ключу: SSH_KEY_PATH или второй аргумент" >&2
        exit 1
    fi

    local ssh_cmd=(ssh -i "$SSH_KEY_PATH" -o StrictHostKeyChecking=accept-new -o ConnectTimeout=10
        "${SSH_USER}@${SERVER_IP}")

    echo "Копирование проекта на ${SERVER_IP}" >&2
    tar -czf - go.mod go.sum ./*.go scripts |
        "${ssh_cmd[@]}" "mkdir -p ${REMOTE_DIR} && rm -f ${REMOTE_DIR}/*.go && tar -xzf - -C ${REMOTE_DIR}"

    echo "Подготовка окружения и запуск" >&2
    "${ssh_cmd[@]}" "cd ${REMOTE_DIR} && bash scripts/prepare.sh >&2 && APP_PORT=${APP_PORT} bash scripts/run.sh >/dev/null" </dev/null

    if ! curl -fs -o /dev/null --max-time 10 "http://${SERVER_IP}:${APP_PORT}/api/v0/prices"; then
        echo "Предупреждение: порт ${APP_PORT} недоступен снаружи, проверьте настройки файрвола" >&2
    fi

    echo "$SERVER_IP"
}

if [ -z "$SERVER_IP" ]; then
    run_local
else
    deploy_remote
fi
