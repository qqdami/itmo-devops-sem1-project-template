# Финальный проект 1 семестра

REST API сервис для загрузки и выгрузки данных о ценах. Выполнен продвинутый уровень.

Стек: Go, PostgreSQL, bash.

## Требования к системе

- Ubuntu или Debian с `apt-get`, права root или `sudo` без пароля.
- Свободные порты 5432 (PostgreSQL) и 8080 (приложение).
- Доступ в интернет для установки зависимостей.

Go и PostgreSQL устанавливать вручную не нужно: это делает `scripts/prepare.sh`.

Для развёртывания на удалённом сервере на своей машине нужны `bash`, `ssh`, `tar` и `curl`
(в Windows подойдёт Git Bash).

## Установка и запуск

### Локально

```bash
./scripts/prepare.sh   # зависимости, пользователь, база и таблица
./scripts/run.sh       # сборка и запуск в фоне на порту 8080
```

Лог приложения — `build/app.log`, идентификатор процесса — `build/app.pid`.

### На удалённом сервере

```bash
./scripts/run.sh <IP сервера> <путь к приватному SSH-ключу>
```

То же через переменные окружения:

```bash
SERVER_IP=<IP> SSH_KEY_PATH=<путь> SSH_USER=<пользователь> ./scripts/run.sh
```

Скрипт копирует проект в `~/price-service`, запускает там `prepare.sh` и приложение,
после чего выводит IP-адрес сервера. Пользователь по умолчанию — `ubuntu`.

### Настройки

| Переменная          | По умолчанию    |
|---------------------|-----------------|
| `APP_PORT`          | `8080`          |
| `POSTGRES_HOST`     | `localhost`     |
| `POSTGRES_PORT`     | `5432`          |
| `POSTGRES_DB`       | `project-sem-1` |
| `POSTGRES_USER`     | `validator`     |
| `POSTGRES_PASSWORD` | `val1dat0r`     |

## API

### `POST /api/v0/prices?type=zip|tar`

Принимает архив с CSV-файлом (колонки `id,name,category,price,create_date`) в поле `file`
формы `multipart/form-data` или прямо в теле запроса. Тип по умолчанию — `zip`.

```bash
zip sample.zip sample_data/data.csv
curl -F "file=@sample.zip" "http://localhost:8080/api/v0/prices?type=zip"
```

```json
{"total_items": 100, "total_categories": 15, "total_price": 100000}
```

- `total_items` — количество записей, добавленных этим запросом;
- `total_categories` — количество категорий во всей базе;
- `total_price` — суммарная стоимость всех записей в базе.

### `GET /api/v0/prices`

Возвращает zip-архив с файлом `data.csv`, в котором все записи из базы.

```bash
curl -o response.zip http://localhost:8080/api/v0/prices
```

## Тестирование

Директория `sample_data` — это разархивированная версия файла `sample_data.zip`.

При запущенном приложении:

```bash
./scripts/tests.sh 1   # простой уровень
./scripts/tests.sh 2   # продвинутый уровень
```

Тесты проверяют загрузку zip- и tar-архивов, выгрузку данных и состояние таблицы `prices`.
Им нужны `curl`, `zip`, `unzip`, `tar` и `psql`.

В GitHub Actions те же проверки запускаются при каждом push и pull request в `main`.
Проверки сложного уровня там тоже выполняются и ожидаемо не проходят: этот уровень не реализован.

## Контакт

Вопросы можно задать в [Issues](https://github.com/qqdami/itmo-devops-sem1-project-template/issues)
или автору репозитория — [@qqdami](https://github.com/qqdami).
