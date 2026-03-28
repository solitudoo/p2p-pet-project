# Minex MVP (Foundation)

Стартовый репозиторий MVP-платформы **Minex** для аренды распределённой вычислительной сети и координации майнинг-сессий.

## Что реализовано в этом коммите

- Базовая архитектура монорепозитория.
- Прототип координационного сервиса на **Go** (`coordinator-go`).
- Прототип API-шлюза на **Node.js/Express** (`api-node`).
- `docker-compose` с инфраструктурой: PostgreSQL, IPFS, Prometheus.
- Первичные модели данных и API-контракты.

## Архитектура MVP

- **api-node** — HTTP API для веб/моб. клиентов (заказчик/исполнитель).
- **coordinator-go** — реестр воркеров и сессий (in-memory прототип), health/metrics.
- **PostgreSQL** — хранение пользователей, заказов, выплат и телеметрии (следующий шаг: миграции).
- **IPFS** — хранение конфигураций сессий и служебных артефактов.
- **Prometheus** — мониторинг.

## Быстрый старт

```bash
docker compose up --build
```

После запуска:
- API Node: `http://localhost:8080/health`
- Coordinator Go: `http://localhost:8081/healthz`
- Prometheus: `http://localhost:9090`
- IPFS API: `http://localhost:5001`

## Первичные API

### API Node

- `GET /health`
- `GET /v1/sessions`
- `POST /v1/sessions`

Пример создания сессии:

```json
{
  "coin": "XMR",
  "wallet": "49...",
  "workersRequired": 10,
  "pricePerWorkerUsd": 10,
  "durationHours": 24
}
```

### Coordinator Go

- `GET /healthz`
- `GET /v1/workers`
- `POST /v1/workers/register`
- `POST /v1/workers/heartbeat`
- `GET /v1/sessions`
- `POST /v1/sessions`

## Дальнейшие шаги

1. Миграции PostgreSQL и слой репозиториев.
2. JWT auth + роли customer/worker/admin.
3. Подпись конфигураций (ECDSA) и верификация воркеров.
4. Оркестрация Docker-задач майнера и sandbox-профили.
5. Интеграция Stripe Connect (равномерные выплаты).
6. React/Flutter клиенты.

## Важно

Этот прототип **не запускает реальный майнинг** и предназначен для безопасной разработки MVP-потока управления сессиями, выплатами и верификацией воркеров.
