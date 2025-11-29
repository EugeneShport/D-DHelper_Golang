# D&D Battle helper 

<p align="center">
  <img src="web/static/image/dnd-logo.jpg" width="95%"  alt="dnd-logo"/>
</p>

Это микросервис для создания листов персонажей и монстров по D&D.
Здесь можно добавлять своих существ, сохранять их в базе и либо держать всё в личном кабинете, либо делиться листами с
другими игроками.

Также есть возможность собирать поля битвы из любых существ, менять их характеристики и здоровье прямо на лету. 
Можно создавать своих мобов, а ещё искать то, что выкладывают другие пользователи.

## Установка и запуск

1. Клонируйте репозиторий:

```bash
git clone https://gitlab.crja72.ru/team-31/dnd-battle-helper
cd dnd-battle-helper
```

2. Создайте .env файлы для каждого сервиса в services/ < service > /config/<br>
Пример для api-gateway:

.env
```bash
HTTP_PORT=8080
```
postgres.env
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

4. Проверьте работу API через /health:
```bash
curl http://localhost:8080/health

```

## Тестирование

TODO

# Микросервисы
### API Gateway
Основная задача: маршрутизация запросов к внутренним сервисам.<br>
Порт: 8080<br>
Подключение к PostgreSQL.<br>
Роуты:<br>
    /health — проверка состояния сервиса.<br>


### Battle Service
Основная задача: Обеспечивает создание и управление сражениями, хранение состояния поля битвы.<br>
Порт: 8081<br>
Подключение к PostgreSQL и Redis.<br>
Роуты:<br>
    /health — проверка состояния сервиса.<br>

### Sheet Service
Основная задача: Управление листами персонажей и монстров.<br>
Порт: 8082<br>
Подключение к PostgreSQL.<br>
Роуты:<br>
    /health — проверка состояния сервиса.<br>

### NGINX
Основная задача: Реверс-прокси для API Gateway и фронтенда.<br>
Порт: 80<br>

## Стек технологий
Go 1.25+<br>
PostgreSQL 18<br>
Redis 8.4<br>
Docker Compose<br>
Nginx<br>

## Разработчики 

Шпорт Евгений <br>
Tg: @Hi0Im0mister0big0boots

Алуханян Аркадий <br>
Tg: @arkadi_alukhanyan

Абашин Ярослав <br>
Tg: @Kabashin