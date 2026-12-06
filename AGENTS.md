# AGENTS.md — WordPicker

Руководство и справочник по проекту **WordPicker** для ИИ-агентов и разработчиков.

## 1. О проекте

**WordPicker** — минималистичное веб-приложение (PWA) для интервального запоминания слов и предложений с помощью карточек, оптимизированное для **iPhone (Safari / экран «Домой»)** и **ПК**.

Ключевые особенности:
- **Научный алгоритм повторений**: **FSRS-5** (Free Spaced Repetition Scheduler v5, модель DSR: Difficulty, Stability, Retrievability) с 3 кнопками оценки (`Неправильно`, `Почти правильно`, `Правильно`) и предпросмотром следующего интервала под каждой кнопкой.
- **Аккаунты**: регистрация/вход по email и паролю, изоляция данных по `user_id`, серверные сессии в `HttpOnly`-cookie.
- **Стопки (колоды) карточек**: выбор стопки на главном экране после входа, счётчики карточек к повторению/новых/освоенных, статистика за день и серия дней, управление карточками.
- **Импорт и экспорт CSV**: работает с iPhone («Файлы»/iCloud) и ПК (drag-and-drop, выбор файла, вставка текста), автоопределение разделителя (`,`, `;`, `Tab`), поддержка UTF-8 BOM и кириллицы, предпросмотр, маппинг колонок, дедупликация.
- **Дизайн**: минималистичный современный интерфейс в серых тонах (светлая серая и тёмная графитовая темы), 3D-переворот карточки, интерфейс полностью на русском языке.
- **Хостинг**: единый лёгкий Docker-контейнер (`alpine:3.21` + статический Go-бинарник `CGO_ENABLED=0`, ~25 МБ образ, ~15 МБ RAM), рассчитанный на приватный деплой на **AWS EC2 / Lightsail + Tailscale** (HTTPS через `tailscale serve` без открытия публичных портов).

---

## 2. Стек и системные требования

- **Backend (`server/`)**: **Go 1.24+** (стандартный `net/http` `ServeMux` с method/path-роутингом), pure-Go SQLite (`modernc.org/sqlite`, **`CGO_ENABLED=0`** — не добавлять CGo-драйверы вроде `mattn/go-sqlite3`), `golang.org/x/crypto/scrypt`.
- **Frontend (`client/`)**: React 19, TypeScript (ESM), Vite 6, Tailwind CSS v4 (`@tailwindcss/vite`), `lucide-react` (требуется Node.js 20+ для сборки фронтенда).
- **БД**: SQLite (`wordpicker.db`) в WAL-режиме (`PRAGMA journal_mode = WAL; PRAGMA foreign_keys = ON; PRAGMA busy_timeout = 5000;`, `SetMaxOpenConns(1)`).

---

## 3. Структура репозитория

```text
WordPicker/
├── package.json                  # Корневые npm-скрипты (install:all, dev:*, build*, test, start)
├── tsconfig.base.json            # Общие настройки TypeScript для клиента
├── .env.example                  # Шаблон переменных окружения
├── Dockerfile                    # Multi-stage сборка (client-builder -> Go server-builder -> alpine runner)
├── docker-compose.yml            # Запуск приложения + опциональный профиль tailscale sidecar
├── deploy/
│   └── tailscale-serve.json      # Конфиг HTTPS-прокси для Tailscale sidecar
├── examples/
│   └── english_sample.csv        # Пример CSV (UTF-8 BOM, 15 карточек)
├── DEPLOY_AWS_TAILSCALE.md       # Пошаговая инструкция деплоя на AWS + Tailscale + iPhone
├── README.md                     # Общая документация
├── server/                       # Go backend (module wordpicker/server)
│   ├── go.mod
│   ├── go.sum
│   ├── cmd/
│   │   └── wordpicker/
│   │       └── main.go           # Точка входа HTTP-сервера, graceful shutdown
│   └── internal/
│       ├── config/
│       │   ├── config.go         # Загрузка .env и AppConfig
│       │   └── config_test.go
│       ├── db/
│       │   ├── db.go             # modernc.org/sqlite, WAL, схема таблиц, WithTx()
│       │   └── db_test.go
│       ├── fsrs/
│       │   ├── fsrs.go           # Движок FSRS-5, 3-кнопочный маппинг, FormatIntervalRu, PreviewRatings
│       │   └── fsrs_test.go
│       ├── csvutil/
│       │   ├── csv.go            # RFC 4180 парсер, автоопределение разделителя/заголовков, Generate
│       │   └── csv_test.go
│       ├── auth/
│       │   ├── auth.go           # scrypt (совместим с форматом scrypt$salt$hash), сессии, cookie
│       │   └── auth_test.go
│       └── api/
│           ├── types.go          # JSON DTO (держать в синхроне с client/src/types.ts)
│           ├── queries.go        # SQL-агрегации колод и сканеры карточек
│           ├── server.go         # NewHandler, middleware безопасности, attachUser/requireAuth, SPA fallback
│           ├── handlers_auth.go  # /api/auth/*
│           ├── handlers_decks.go # /api/decks/*, /api/import-csv/preview, import/export CSV
│           ├── handlers_cards.go # /api/decks/{id}/cards, /api/cards/{id}
│           ├── handlers_study.go # /api/decks/{id}/study, /api/cards/{id}/review, /api/stats
│           └── api_test.go       # Интеграционные HTTP-тесты (httptest)
└── client/
    ├── package.json
    ├── tsconfig.json
    ├── vite.config.ts            # Dev-прокси /api -> http://localhost:3000
    ├── index.html                # iOS PWA мета-теги, viewport-fit=cover, анти-FOUC темы
    ├── public/
    │   ├── manifest.webmanifest  # PWA-манифест (display: standalone)
    │   ├── icon.svg
    │   ├── apple-touch-icon.png  # 180x180
    │   ├── icon-192.png
    │   └── icon-512.png
    └── src/
        ├── main.tsx
        ├── App.tsx               # Корневой роутинг состояний (Auth -> DeckList <-> StudyView)
        ├── index.css             # CSS-токены светлой/тёмной серых тем, 3D-переворот, safe-area
        ├── api.ts                # Типизированный fetch-клиент с credentials: 'include'
        ├── types.ts              # Клиентские типы API (держать в синхроне с server/internal/api/types.go)
        ├── hooks/
        │   └── useTheme.ts       # Переключение light/dark + обновление meta theme-color
        ├── utils/
        │   └── format.ts         # Русская плюрализация, форматирование дат, генерация примера CSV
        └── components/
            ├── Header.tsx        # Шапка, ? FSRS-5, переключение темы, выход
            ├── AuthScreen.tsx    # Экран входа и регистрации
            ├── DeckList.tsx      # Выбор стопки, статистика, создание стопки, стартовая колода
            ├── StudyView.tsx     # Карточка с 3D-переворотом, 3 кнопки оценки, хоткеи ПК
            ├── CsvImportModal.tsx# Импорт CSV (файл/drag&drop/текст), превью, маппинг колонок
            ├── DeckDetailModal.tsx# Просмотр/поиск/добавление/правка/удаление карточек, экспорт CSV
            └── MethodModal.tsx   # Справка о научном методе FSRS-5
```

---

## 4. Команды разработки, сборки и тестирования

Выполнять из корня репозитория (`D:\Zeron\WordPicker`):

```bash
# Установка зависимостей (client npm + server Go modules)
npm run install:all

# Разработка (в двух терминалах; Vite проксирует /api на localhost:3000)
npm run dev:server
npm run dev:client

# Сборка фронтенда (client/dist) и Go-бинарника (server/bin/wordpicker)
npm run build

# Запуск всех Go unit- и интеграционных тестов с покрытием
npm test

# Локальный запуск production-сервера (раздаёт API + client/dist на :3000)
npm start
```

Локальные команды внутри пакетов:
- Сервер (Go): `cd server && go test -v -cover ./...`, `cd server && go build -o bin/wordpicker ./cmd/wordpicker`
- Клиент (React): `npm --prefix client run build` (`tsc && vite build`), `npm --prefix client run dev`
- Docker: `docker compose up -d --build` (или с Tailscale sidecar: `docker compose --profile tailscale up -d --build`)

---

## 5. Переменные окружения (`server/internal/config/config.go`)

Загружаются из `.env` в корне репозитория (и/или `os.Getwd()`) без перезаписи уже заданных системных env-переменных:

| Переменная | По умолчанию | Назначение |
| --- | --- | --- |
| `PORT` | `3000` | Порт HTTP-сервера |
| `DATA_DIR` | `./data` | Папка хранения `wordpicker.db` (в Docker `/app/data`) |
| `STATIC_DIR` | `./client/dist` | Папка собранного фронтенда для SPA-раздачи |
| `TRUST_PROXY` | `true` | Доверие заголовкам `X-Forwarded-*` (нужно для Tailscale Serve / reverse proxy) |
| `COOKIE_SECURE` | `auto` | `auto` (ставит `Secure` при `r.TLS != nil` или `X-Forwarded-Proto: https`), `true`, `false` |
| `SESSION_TTL_DAYS` | `30` | Срок жизни сессии в днях |
| `ALLOW_REGISTRATION` | `true` | Разрешить регистрацию новых аккаунтов (`false` — закрыть после создания своих) |

---

## 6. Схема базы данных (`server/internal/db/db.go`)

5 таблиц в SQLite (все внешние ключи с `ON DELETE CASCADE`):
1. `users` (`id`, `email UNIQUE`, `name`, `password_hash`, `created_at`)
2. `sessions` (`id`, `user_id`, `token_hash UNIQUE`, `expires_at`, `created_at`)
3. `decks` (`id`, `user_id`, `name`, `description`, `created_at`, `updated_at`)
4. `cards` (`id`, `deck_id`, `user_id`, `front`, `back`, `note`, `state CHECK('new'|'learning'|'review'|'relearning')`, `stability`, `difficulty`, `reps`, `lapses`, `due_at`, `last_review_at`, `created_at`)
5. `review_logs` (`id`, `card_id`, `user_id`, `deck_id`, `rating CHECK(1|2|3)`, `state_before`, `state_after`, `stability_after`, `difficulty_after`, `elapsed_days`, `scheduled_days`, `duration_ms`, `reviewed_at`)

Правила работы с БД:
- Всегда использовать параметризованные запросы (`?`).
- Многошаговые изменения (импорт CSV, сохранение ревью + лога, создание примерной колоды) оборачивать в `db.WithTx(database, func(tx *sql.Tx) ...)`.
- Во всех запросах к колодам и карточкам обязательно фильтровать по `user_id` авторизованного пользователя.
- Все даты хранятся в ISO-8601 UTC с миллисекундами (`fsrs.FormatISO`, формат `2006-01-02T15:04:05.000Z`), чтобы лексикографическое сравнение `due_at <= ?` в SQLite было точным.
- JSON-срезы в ответах API всегда инициализировать через `make([]T, 0)`, чтобы в JSON уходил `[]`, а не `null`.

---

## 7. Алгоритм FSRS-5 (`server/internal/fsrs/fsrs.go`)

- Официальные 19 весов FSRS-5 (`W[0..18]`), целевое удержание `RTarget = 0.90`, `Decay = -0.5`, `Factor = 19.0 / 81.0`.
- Кривая забывания: $R(t, S) = (1 + \frac{19}{81} \cdot \frac{t}{S})^{-0.5}$ (при $t = S$ даёт ровно $0.90$).
- Интервал: $I(S) = \frac{S}{19/81} \cdot (R_{\text{target}}^{-2} - 1)$, максимум `36500` дней.
- Оценки (3 кнопки):
  - `1` (**Неправильно** / Again): для новых/изучаемых -> `learning` (`1 мин`), для `review` -> `lapses += 1`, пост-забывание `ForgetStability`, `relearning` (`5 мин`).
  - `2` (**Почти правильно** / Hard): для новых/изучаемых -> `learning` (`10 мин`), для `review` -> `RecallStability` с коэффициентом `W[15]`, гарантия `Hard interval <= Good interval`.
  - `3` (**Правильно** / Good): переводит в `review` с расчётным интервалом FSRS-5 (для новой карточки `S0(3) = 3.173` -> `3 дн`).
- Очередь изучения (`GET /api/decks/{id}/study`):
  1. Просроченные `learning`/`relearning` (`due_at <= now`)
  2. Просроченные `review` (`due_at <= now`)
  3. Новые (`state = 'new'`)
  4. Learn-ahead: `learning`/`relearning` с `due_at <= now + 15 мин`, чтобы пользователь мог завершить сессию, не застревая на коротком шаге.

---

## 8. Контракт REST API

### Auth (`server/internal/api/handlers_auth.go`)
- `GET /api/health` -> `{ ok: true, algorithm: "FSRS-5" }`
- `GET /api/auth/me` -> `200 { user: User | null }` (без 401, чтобы не шуметь в консоли)
- `POST /api/auth/register` (`{ email, password, name? }`) -> `201 { user }` + `Set-Cookie: wp_session`
- `POST /api/auth/login` (`{ email, password }`) -> `200 { user }` + `Set-Cookie: wp_session`
- `POST /api/auth/logout` -> `200 { ok: true }`

### Decks, Cards & CSV (`handlers_decks.go`, `handlers_cards.go`) — требуют авторизации (`401`)
- `GET /api/decks` -> `{ decks: DeckSummary[] }`
- `POST /api/decks` (`{ name, description? }`) -> `201 { deck }`
- `PATCH /api/decks/{id}` (`{ name?, description? }`) -> `{ deck }`
- `DELETE /api/decks/{id}` -> `{ ok: true }`
- `POST /api/decks/sample` -> `201 { deck }` (12 англо-русских карточек)
- `GET /api/decks/{id}/cards?q=...` -> `{ deck, cards: CardItem[] }`
- `POST /api/decks/{id}/cards` (`{ front, back, note? }`) -> `201 { card }`
- `PATCH /api/cards/{id}` (`{ front?, back?, note? }`) -> `{ card }`
- `DELETE /api/cards/{id}` -> `{ ok: true }`
- `POST /api/import-csv/preview` (`{ csvText, delimiter?: "auto" | "," | ";" | "\t" }`) -> `{ detectedDelimiter, rows, totalRows, suggestedHasHeader, suggestedMapping }`
- `POST /api/decks/{id}/import-csv` (`{ csvText, delimiter?, hasHeader?, frontCol?, backCol?, noteCol?, skipDuplicates? }`) -> `{ imported, skipped, errors: string[], totalRows }`
- `GET /api/decks/{id}/export-csv` -> `text/csv; charset=utf-8` с UTF-8 BOM

### Study & Stats (`handlers_study.go`) — требуют авторизации (`401`)
- `GET /api/decks/{id}/study` -> `{ deck, card: StudyCard | null, remaining, nextDueAt }`
- `POST /api/cards/{id}/review` (`{ rating: 1 | 2 | 3, durationMs?: number }`) -> `{ card, intervalLabel, nextDueAt }`
- `GET /api/stats` -> `{ reviewedToday, correctToday, retentionRateToday, streakDays, totalCards, totalDue, masteredCards }`

---

## 9. Инварианты безопасности, дизайна и UX

### Безопасность
- Пароли: `scrypt` (`N=16384, r=8, p=1, keyLen=64`) + случайная 16-байтная соль (`scrypt$<saltHex>$<hashHex>`), проверка только через `subtle.ConstantTimeCompare`.
- Сессии: 32 случайных байта в cookie `wp_session` (`HttpOnly`, `SameSite=Lax`), в SQLite хранится только `SHA-256` токена.
- Ограничения размера: JSON body до `10 MiB` (`http.MaxBytesReader`), поля карточки до `2000` рун, название колоды до `120` рун, описание до `500` рун.

### Дизайн и iPhone PWA
- **Палитра**: строгий нейтральный минимализм в оттенках серого (`#F4F4F5` / `#FFFFFF` / `#18181B` в светлой теме; `#111113` / `#18181B` / `#F4F4F5` в тёмной). Для 3 кнопок оценки использовать только приглушённые спокойные акценты, без ярких неоновых цветов.
- **Язык**: весь пользовательский интерфейс, ошибки API и подписи интервалов — на естественном русском языке.
- **iOS Safari / PWA**:
  - Всегда сохранять `font-size: 16px` на полях ввода (иначе iOS Safari зумит экран при фокусе).
  - Интерактивные элементы и кнопки — не меньше `44px` по высоте/ширине.
  - Использовать `100dvh` и отступы `env(safe-area-inset-top/bottom)` под Dynamic Island и нижнюю полосу iPhone.
  - На ПК сохранять клавиатурные сокращения в `StudyView`: `Space`/`Enter` — перевернуть, `1`/`2`/`3` — оценить, `Esc` — назад.

### CSV-правила
- Обязательно снимать UTF-8 BOM (`\uFEFF`) при импорте и добавлять BOM при экспорте (чтобы Excel на Windows/macOS открывал кириллицу без кракозябр).
- Поддерживать экранированные кавычки `""`, запятые и переносы строк внутри кавычек (RFC 4180).

---

## 10. Чеклист перед завершением изменений

1. При изменении API синхронизировать `server/internal/api/types.go`, `client/src/types.ts` и `client/src/api.ts`.
2. Обновить/добавить Go-тесты в `server/internal/*/*_test.go` при правках в FSRS-5, CSV, БД, авторизации или HTTP-маршрутах.
3. Выполнить из корня проекта и убедиться в коде выхода `0`:
   - `npm run build`
   - `npm test`
4. Не коммитить файлы `data/`, `*.db*`, `.env`, `node_modules/`, `server/bin/`.
