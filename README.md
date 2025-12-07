# D&D Battle helper 
![Go](https://img.shields.io/badge/Go-1.25.3-00ADD8?logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-v1.11+-00ADD8)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-18.1-336791?logo=postgresql)
![Redis](https://img.shields.io/badge/Redis-8.4-DC382D?logo=redis)
![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?logo=docker)
<p align="center">
  <img src="web/static/image/dnd-logo.jpg" width="95%"  alt="dnd-logo"/>
</p>

Это микросервис для создания листов персонажей и монстров по D&D.
Здесь можно добавлять своих существ, сохранять их в базе и либо держать всё в личном кабинете, либо делиться листами с
другими игроками.

Также есть возможность собирать поля битвы из любых существ, менять их характеристики и здоровье прямо на лету. 
Можно создавать своих мобов, а ещё искать то, что выкладывают другие пользователи.

## Проект позволяет:
 - Создание и редактирование листов монстров и NPC
 - Хранение собственных существ в личной базе
 - Публикация листов для общего доступа (в планах)
 - Мгновенное добавление монстров на поле боя
 - Создавать поля битвы из любых существ.
 - Изменение HP, состояний и характеристик «на лету»
 - Поиск монстров, созданных другими мастерами (в разработке)
 - Полностью офлайн-работоспособен после загрузки

## Установка и запуск

1. Клонируйте репозиторий:

```bash
git clone https://gitlab.crja72.ru/team-31/dnd-battle-helper
cd dnd-battle-helper
```

2. Создайте .env файлы для каждого сервиса в services/ < service > /config/<br>
Пример для api-gateway:

.env - параметры сервиса
```bash
HTTP_PORT=8080
```
postgres.env - конфигурация для PostgreSQL
```bash
POSTGRES_USER=postgres
POSTGRES_PASSWORD=secret
POSTGRES_DB=gateway
DATABASE_URL=postgres://postgres:secret@postgres-gateway:5432/gateway?sslmode=disable
```
3. Запустите все сервисы через Docker Compose:
```bash
docker compose up --build
```

4. Проверка работы:<br>

```bash
curl http://localhost/api/status

# успешный ответ 

StatusCode        : 200
StatusDescription : OK
Content           : {"api_gateway":"ok","battle":"ok","sheet":"ok"}
```
Метрики 
```bash
curl http://localhost/api/metrics
```

После запуска проект доступен по адресам:

- **Фронтенд**: http://localhost
- **Редактор монстров**: http://localhost/pages/sheet-edit.html



# Микросервисы

### Порты и сервисы

| Сервис            | Порт внутри контейнера | Внешний порт | База данных                   | Описание                                      |
|-------------------|:----------------------:|:------------:|-------------------------------|-----------------------------------------------|
| **nginx**         | 80                     | **80**       | —                             | Реверс-прокси + отдача фронтенда              |
| **frontend**      | 80                     | —            | —                             | Статический HTML/JS (отдаётся через nginx)    |
| **api-gateway**   | 8080                   | —            | PostgreSQL (`gateway`)        | Маршрутизация, CORS, будущая аутентификация   |
| **sheet-service** | 8082                   | —            | PostgreSQL (`sheet`)          | Хранилище и логика монстров/монстров             |
| **battle-service**| 8081                   | —            | PostgreSQL (`battle`) + Redis | Поле боя, инициатива, состояние сражения      |
| **postgres-***    | 5432                   | —            | —                             | Отдельные БД для каждого сервиса              |
| **redis**         | 6379                   | —            | —                             | Кеш и хранение активных сражений              |

Все сервисы запускаются через Docker Compose.

## API 
Все запросы идут через nginx -> api-gateway -> сервисы.
```bash
# Создать монстра
curl -X POST http://localhost/api/v1/monsters \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Goblin Raider",
    "max_hp": 24,
    "ac": 15,
    "str": 10, "dex": 14, "con": 12,
    "int": 8,  "wis": 10, "cha": 8,
    "description": "Злой гоблин с кривым мечом",
    "created_by": "Мастер"
  }'

# Получить всех монстров
curl http://localhost/api/v1/monsters
```

## Архитектура  

┌──────────────┐
│   Nginx +    │
│  Frontend    │
└──────┬───────┘
│
┌───────▼───────┐
│  API Gateway  │ ← CORS, Auth, Routing
└───────┬───────┘
┌─────────────┴─────────────┐
▼                           ▼
┌─────────────────┐         ┌─────────────────┐
│  Sheet Service  │         │ Battle Service  │
│ (монстры, листы)│         │ (битвы, инициатива)│
└───────┬─────────┘         └───────┬─────────┘
│                           │
PostgreSQL                   PostgreSQL + Redis

- Полная изоляция БД
- Проксирование через gateway () безопасность и единая точка входа)

## API Документация
Сваггер будет доступен по адресу: http://localhost/api/swagger/index.html (в планах)

## Мониторинг
- Prometheus: http://localhost/api/metrics
- Grafana Dashboard (в разработке)

## Тестирование

Тест sheet
```bash
go test ./services/sheet-service/... -v
```

Пока только один сервис, но остальное планируется
## Стек технологий
- Go 1.25.3 (каждый сервис)<br>
- GIN<br>
- PostgreSQL 18.1, Redis 8.4<br>
- Docker, Docker Compose<br>
- Prometheus<br>
- Nginx<br>
- REST API<br>

## Разработчики 

Шпорт Евгений <br>
Tg: @Hi0Im0mister0big0boots

Алуханян Аркадий <br>
Tg: @arkadi_alukhanyan

Абашин Ярослав <br>
Tg: @Kabashin

## Планы на ближайшее будущее
- Аутентификация и личный кабинет
- Публичные листы монстров (по ссылке)
- Поиск и фильтры по CR, типу, источнику
- Трекер инициативы в battle-service
- Экспорт/импорт листов в JSON/PDF
- Поддержка кастомных способностей

Спасибо, что используете наш инструмент на своих сессиях!
Если понравилось — ставьте звёздочку.
Если нашли баг — пишите в Issues или в телегу любому из нас.
Удачных бросков!