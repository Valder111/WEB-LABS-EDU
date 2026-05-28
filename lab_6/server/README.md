# Система учёта инвентарного оборудования кафедры ИСиТ

УСТАРЕВШАЯ. НЕОБХОДИМА МОДИФИКАЦИЯ!!!

**Курсовая работа студента 3 курса**
Направление подготовки: "Информационные системы и технологии"
Дисциплина: "Технология создания веб-приложения"

## Описание:

Проект представляет собой систему учёта инвентарного оборудования кафедры ИСиТ, а также заявочную систему для взаимодействия между работниками университета и его лаборантами.

## Структура проекта:

**Основные директории:**

* `cmd/` - точки входа приложения
  * `migrate/` - миграции базы данных
  * `project/` - основной сервер
* `internal/` - внутренняя бизнес-логика
  * `api/` - API слой
  * `app/` - приложение
    * `config/` - конфигурация
    * `ds/` - структуры данных
    * `dsn/` - подключение к БД
    * `handler/` - HTTP обработчики
    * `repository/` - работа с данными
    * `pkg/` - публичные пакеты
* `resources/` - статические ресурсы
  * `img/` - изображения
  * `styles/` - стили
* `templates/` - HTML шаблоны

**Файлы конфигурации:**

* `config.toml` - конфигурация приложения
* `.env` - переменные окружения
* `docker-compose.yml` - Docker конфигурация
* `go.mod` / `go.sum` - зависимости Go

## Технологический стек:

**Backend:**

* **Go 1.25.4** - язык программирования
* **Gin** - веб-фреймворк
* **GORM** - ORM для работы с БД
* **PostgreSQL** - СУБД

**Инфраструктура:**

* **Viper** - управление конфигурацией
* **Logrus** - логирование
* **Prometheus + Grafana** - метрики и дашборды
* **Docker** - контейнеризация
* **golangci-lint** - линтинг кода

## Инструкция по запуску приложения

### 1. Запуск базы данных

```bash
docker-compose up -d
```

Запускает PostgreSQL и Adminer (доступен на `http://localhost:8080`)

Также запускается **Redis** для сессий авторизации.

Также поднимаются:

- Prometheus: `http://localhost:9090`
- Grafana: `http://localhost:3000` (логин/пароль по умолчанию `admin/admin`)

### 2. Установка зависимостей

```bash
go mod download
```

**Опционально - инструменты разработки:**

```bash
# golangci-lint
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# pre-commit hooks
pip install pre-commit
pre-commit install
```

### 3. Миграция базы данных

```bash
go run cmd/migrate/main.go
```

### 4. Запуск сервера

```bash
go run cmd/project/main.go
```

Сервер доступен на `http://localhost:8000` (замените переменные окружения ServiceHost и ServicePort в файле `config/config.toml`)

### Метрики

- Endpoint: `GET /metrics`
- Prometheus настроен на сбор метрик с `host.docker.internal:8000/metrics` (актуально при запуске backend локально через `go run`)

## Авторизация (JWT + Redis sessions + Cookie)

### Переменные окружения

В `.env`:

- `JWT_SECRET` — секрет для подписи JWT (**обязателен**)
- `ACCESS_TOKEN_TTL_SECONDS` — TTL access JWT (по умолчанию 1800)
- `SESSION_TTL_SECONDS` — TTL Redis-сессии (по умолчанию 1800)
- `REDIS_ADDR` — адрес Redis (по умолчанию `localhost:6379`)
- `COOKIE_SECURE` — `true` для HTTPS окружения
- `COOKIE_SAMESITE` — `Lax|Strict|None`

### **Быстрый старт (одной строкой). Работает только в UNIX системах:**

```bash
docker-compose up -d && go mod download && go run cmd/migrate/main.go && go run cmd/project/main.go
```

---

## Общий стиль именования файлов и компонентов в проекте:

1. GoLang-скрипты: используется **camelCase** (`createTicket.go`;`inventObject.go`;`repository.go`)
2. GoLang-таблицы (их структуры): используется **PascalCase** (`Activity.go`;`InventObject.go`)
3. WEB-файлы (HTML, CSS, JS): используется **kebab-case** (`create-ticket.css`;`create-ticket.html`)
4. Названия всех внутрепрограммных переменных соответствуют **camelCase**
5. Названия методов (функций, процедур) соответствуют **PascalCase**
6. Прочие компоненты (изображения, файлы конфигурации) либо соответствуют **общепринятым стандартам** (`.gitignore`;`go.mod`), либо НЕ содержат в себе специфические черты (как в наименовании, так и во внутреннем содержимом)

## Переменные окружения (.env файл):

Содержимое `.env` файла в корне проекта:

```
DB_HOST=your_host_adres
DB_PORT=your_db_port
DB_USER=your_db_user
DB_PASS=your_db_password
DB_NAME=your_db_name

MINIO_ROOT_USER=your_minioadmin_user
MINIO_ROOT_PASSWORD=your_minioadmin_pass

JWT_SECRET=dev-secret-change-me
ACCESS_TOKEN_TTL_SECONDS=1800
SESSION_TTL_SECONDS=1800
REDIS_ADDR=localhost:6379
REDIS_DB=0

COOKIE_SECURE=false
COOKIE_SAMESITE=Lax
```

## Источники:

Работа выполнена, опираясь на методические указания и лекции дисциплины, доступные в репозитории: [https://github.com/IgorSergeevichISIT/WebApp](https://github.com/IgorSergeevichISIT/WebApp)

Прочая документация, использовашаясля в проекте:

* [Gin Documentation](https://gin-gonic.com/en/docs/)
* [GORM Documentation](https://gorm.io/docs/)
* [Viper Documentation](https://github.com/spf13/viper)
