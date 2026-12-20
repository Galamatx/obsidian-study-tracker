# Obsidian Study Tracker

[![CI](https://github.com/Galamatx/obsidian-study-tracker/actions/workflows/ci.yml/badge.svg)](https://github.com/Galamatx/obsidian-study-tracker/actions/workflows/ci.yml)

Сервис на Go, который читает daily notes из Obsidian, считает часы учёбы и показывает прогресс на странице с графиком, в Telegram и через REST API. Поправил заметку, и цифры обновились сами.

![Страница с графиком недели, демо-данные](docs/screenshot.png)

## Что пишем в заметке

Файл называется по дате, например `2026-01-15.md`:

```markdown
Go: 2h
French: 30m
System Design: 1h30m

- [x] Прочитать про context
- [ ] Написать парсер
```

Или свойствами в начале заметки, число означает часы:

```markdown
---
go_hours: 1.5
system_design_hours: 1
---
```

Если предмет записан и так и так, часы сложатся. Предметом может быть любое слово или фраза. Форматы времени: `2h`, `30m`, `1.5h`, `1h30m`.

## Как запустить

Нужен Go 1.26+.

```bash
cp .env.example .env   # укажи NOTES_DIR, папку со своими заметками
make run
```

Потом открой http://localhost:8080. Без настройки сервис возьмёт пример из `testdata/vault`, он за январь: http://localhost:8080/?date=2026-01-15.

Или через Docker (в `.env` укажи ещё `DOCKER_TIMEZONE`, например `Europe/Paris`):

```bash
make docker-up
make docker-down
```

На Mac сервис может стартовать сам при входе в систему:

```bash
make autostart-on    # повтори после правок в коде или .env
make autostart-off
```

## Telegram-бот

Необязателен: без токена всё остальное работает.

1. Создай бота у [@BotFather](https://t.me/BotFather) и впиши токен в `.env`: `TELEGRAM_TOKEN=...`
2. Запусти сервис и напиши боту `/start`, он пришлёт номер чата.
3. Впиши номер в `TELEGRAM_CHAT_ID` и перезапусти сервис. Остальным бот не отвечает.

Чтобы записать часы, напиши `go 1.5h` или `french 30m`. Бот прибавит их к свойству `go_hours` в сегодняшней заметке, остальной текст не тронет.

Каждые два часа с 7 до 21 бот напоминает о невыполненных задачах и добавляет фразу для настроя. Пишет он по-английски, фразы лежат в `internal/bot/quotes.go`. Если всё сделано, он молчит. Расписание меняется в `REMINDERS`.

Под списком задач есть кнопки: нажал `✓ 1`, и бот поставил галочку в заметке. Промахнулся — рядом «Undo».

Если нужен только бот, поставь в `.env` `HTTP_ADDR=off`: страница и API не запустятся. Чтобы вернуть их, напиши обратно `localhost:8080` и перезапусти сервис.

Команды: `/today`, `/week`, `/streak`, `/streak french`, `/remind`.

## API

| Запрос | Что вернёт |
|---|---|
| `GET /stats/day?date=2026-01-15` | минуты по предметам за день |
| `GET /stats/week?date=2026-01-15` | неделя с понедельника по воскресенье |
| `GET /streak?subject=french` | сколько дней подряд был предмет |
| `GET /tasks/today` | задачи на сегодня |

Параметры необязательны: без `date` берётся сегодня, без `subject` — предмет из `STREAK_SUBJECT`.

```console
$ curl "localhost:8080/stats/day?date=2026-01-15"
{"date":"2026-01-15","total_minutes":150,"subjects":{"french":30,"go":120}}
```

## Как устроено

```mermaid
flowchart LR
    notes["Заметки .md"] -->|fsnotify| watcher
    watcher --> parser
    watcher --> storage[("SQLite")]
    storage --> stats
    bot -->|go 1.5h| notes
    stats --> api["REST API"]
    stats --> web["Веб-страница"]
    stats --> bot["Telegram-бот"]
    storage -->|задачи| api
    storage -->|задачи| web
    storage -->|задачи| bot
```

Главный источник данных — сами заметки. База нужна для быстрых запросов: её можно удалить, и сервис соберёт её заново.

| Пакет | За что отвечает |
|---|---|
| `internal/config` | настройки из переменных окружения |
| `internal/parser` | текст заметки → часы и задачи |
| `internal/storage` | SQLite и миграции |
| `internal/notes` | запись часов в заметку |
| `internal/watcher` | первый скан и слежение за папкой |
| `internal/stats` | день, неделя, серия |
| `internal/api` | REST API в JSON |
| `internal/web` | страница с графиком (html/template + Chart.js) |
| `internal/bot` | команды Telegram |
| `internal/format` | минуты, дни недели и названия предметов для людей |
| `internal/scheduler` | запуск по расписанию |
| `internal/server` | запуск и остановка HTTP-сервера |

## Разработка

```bash
make test   # тесты с проверкой на гонки
make lint   # нужен golangci-lint v2
```
