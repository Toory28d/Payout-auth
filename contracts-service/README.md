# contracts-service

Go-сервис для управления ГПХ контрактами. Работает совместно с **auth-service** (FastAPI/Django) — все запросы авторизуются через `/api/auth/me/`.

## Стек
- **Go 1.21+**, Gin, GORM, PostgreSQL

## Быстрый старт

```bash
cp .env.example .env
# отредактируй .env

go mod tidy
go run .
```

Или через Docker:
```bash
docker compose up --build
```

## Переменные окружения

| Переменная       | По умолчанию                                     | Описание                        |
|-----------------|--------------------------------------------------|---------------------------------|
| `DATABASE_URL`   | `postgres://postgres:password@localhost:5432/...`| PostgreSQL DSN                  |
| `PORT`           | `8001`                                           | Порт сервиса                    |
| `AUTH_SERVICE_URL` | `http://localhost:8000`                        | URL auth-сервиса                |

---

## Эндпоинты

Все защищены Bearer-токеном (`Authorization: Bearer <access_token>`).

### Шаблоны контрактов — только `admin`

| Метод  | URL                              | Описание                  |
|--------|----------------------------------|---------------------------|
| `POST` | `/api/contracts/templates/`      | Создать шаблон            |
| `GET`  | `/api/contracts/templates/`      | Список шаблонов компании  |
| `GET`  | `/api/contracts/templates/:id/`  | Получить шаблон           |

**POST** тело:
```json
{
  "name": "Стандартный ГПХ",
  "body_template": "Договор №{{contract_number}} между {{company_name}} и {{contractor_name}} на сумму {{amount}} тенге. Предмет: {{subject}}"
}
```

---

### Контракты

| Метод   | URL                            | Роль         | Описание                     |
|---------|--------------------------------|--------------|------------------------------|
| `POST`  | `/api/contracts/`              | admin        | Создать контракт             |
| `GET`   | `/api/contracts/`              | admin / cont | Список (admin = все, cont = свои) |
| `GET`   | `/api/contracts/:id/`          | admin / cont | Детали контракта             |
| `PATCH` | `/api/contracts/:id/sign/`     | contractor   | Подписать (статус sent→signed) |
| `PATCH` | `/api/contracts/:id/status/`   | admin        | Сменить статус               |

**POST** `/api/contracts/` тело:
```json
{
  "contractor_id": 3,
  "subject": "Разработка landing page на React",
  "amount": 150000.00,
  "template_id": 1
}
```

Ответ включает автогенерированный `contract_number`:
```json
{
  "id": 1,
  "contract_number": "CMP1-2026-0001",
  "subject": "Разработка landing page на React",
  "amount": 150000,
  "status": "draft",
  ...
}
```

**PATCH** `/api/contracts/:id/status/` тело:
```json
{ "status": "sent" }
```

---

## Статусы и переходы

```
draft → sent → signed → active → closed
  ↓       ↓       ↓        ↓
cancelled (из любого состояния)
```

| Статус      | Кто меняет         |
|-------------|-------------------|
| `draft`     | создаётся авто    |
| `sent`      | admin             |
| `signed`    | contractor (sign) / admin |
| `active`    | admin             |
| `closed`    | admin             |
| `cancelled` | admin             |

---

## Структура проекта

```
contracts-service/
├── main.go              # точка входа, AutoMigrate
├── config/config.go     # ENV
├── db/db.go             # подключение к PostgreSQL
├── models/
│   ├── contract_template.go
│   └── contract.go      # модель + GenerateContractNumber + CanTransitionTo
├── middleware/auth.go   # Auth (вызывает /api/auth/me/) + AdminOnly
├── handlers/
│   ├── template.go
│   └── contract.go
├── router/router.go     # регистрация маршрутов
├── Dockerfile
└── docker-compose.yml
```
