# CLAUDE.md

@AGENTS.md

## Краткая памятка для Claude Code

Полная архитектура, схема БД, контракт API, спецификация FSRS-5 и правила UX описаны в [AGENTS.md](./AGENTS.md) (подключён выше через `@AGENTS.md`). Ниже — ключевые ограничения и быстрый рабочий цикл.

### Команды
- Сборка всего проекта: `npm run build` (собирает `client/dist` через `tsc && vite build` и Go-бинарник `server/bin/wordpicker`).
- Тесты: `npm test` (запускает `go test -v -cover ./...` по всем пакетам `server/internal/*`).
- Локальный запуск production: `npm start` (`http://localhost:3000`).
- Dev-режим: `npm run dev:server` и `npm run dev:client` (Vite проксирует `/api` -> `:3000`).

### Критичные инварианты (не нарушать)
1. **Pure-Go SQLite (`modernc.org/sqlite`, `CGO_ENABLED=0`)** — не подключать CGo-драйверы (`mattn/go-sqlite3`), чтобы сборка работала на Windows, Linux amd64/arm64 и в `alpine` без gcc.
2. **Синхронизация типов**: любые правки контракта API нужно синхронно отражать в `server/internal/api/types.go`, `client/src/types.ts` и `client/src/api.ts`. Пустые Go-срезы в JSON всегда отдавать как `[]`, а не `null`.
3. **Изоляция пользователей**: все SQL-запросы к `decks`, `cards`, `review_logs` обязаны проверять `user_id = user.ID`.
4. **Алгоритм FSRS-5**: не подменять упрощённым SM-2; сохранять 3-кнопочную модель (`1 = Неправильно`, `2 = Почти правильно`, `3 = Правильно`), 19 параметров FSRS-5, learn-ahead очередь и предпросмотр интервалов `previews[1|2|3]`.
5. **Дизайн и язык**: весь UI и тексты ошибок — на русском языке; строго минималистичный современный стиль в нейтральных серых тонах (светлая/тёмная темы).
6. **iPhone PWA**: не ломать `viewport-fit=cover`, safe-area отступы, `font-size: 16px` у инпутов, `>= 44px` зоны касания и `manifest.webmanifest`.
7. **Деплой AWS + Tailscale**: сохранять совместимость с `TRUST_PROXY=true`, `COOKIE_SECURE=auto`, `DATA_DIR=/app/data`, `STATIC_DIR=/app/client/dist` и приватным проксированием через `tailscale serve`.

### Проверка после любых правок
Перед завершением задачи обязательно прогнать `npm run build` и `npm test` и убедиться, что оба завершаются без ошибок.
