# 004. DDL для старых UDF

- Этап: не назначен
- Тип: функциональность
- Источник: M2

Для функций с `RDB$MODULE_NAME` (legacy UDF) «Скрипт CREATE» выдаёт комментарий вместо `DECLARE EXTERNAL FUNCTION`. Типы аргументов UDF хранятся прямо в `RDB$FUNCTION_ARGUMENTS` (без `RDB$FIELD_SOURCE`) и сейчас не загружаются.

Нужно ли это вообще — зависит от того, есть ли UDF в рабочих базах (в FB 4+ UDF устарели).

## Готово, когда

- [ ] Решено, нужны ли UDF. Если нет — закрыть.
- [ ] Типы аргументов UDF загружаются из `RDB$FUNCTION_ARGUMENTS`, механизм передачи (BY VALUE / BY DESCRIPTOR / ссылка) учтён.
- [ ] DDL — `DECLARE EXTERNAL FUNCTION … ENTRY_POINT … MODULE_NAME …`, round-trip тест на стенде с UDF-библиотекой.
