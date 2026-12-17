# Прототип интерфейса

Ветка-образец для задачи о новом облике и каркасе. **В main не вливается**: шаги переносятся отдельными PR.

- `git diff 79d08a6 ba744f6` — только облик: цвета, иконки, темы редактора и таблиц.
- `git diff ba744f6 435ee38` — каркас: одна полоса вкладок, строка состояния, стартовый экран.
- `shots/before`, `shots/after` — снимки 1440×900, `*-small-*` — 800×500. Данные выдуманные.

## Посмотреть вживую

Бэкенд заменён заглушкой `mock.js`, к базам ничего не подключается.

    cd frontend && npm ci
    npx vite --config vite.mock.config.ts --port 5199 --strictPort

`http://localhost:5199/` — тёмная тема, `/?theme=light` — светлая, `/?dirty` — после запуска запроса есть незакоммиченные изменения.

## Снимки и сценарии

Нужен запущенный сервер из раздела выше.

    cd design && npm i --no-save --no-package-lock playwright-core
    npx playwright-core install chromium-headless-shell
    EXE=<путь к chrome-headless-shell> URL=http://localhost:5199 node shot.mjs
    EXE=<путь к chrome-headless-shell> URL=http://localhost:5199 node behave.mjs

`behave.mjs` печатает `ok` или `FAIL` по 17 проверкам: клавиши, вкладки, транзакция, переподключение.
