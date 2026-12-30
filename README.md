# ARES plugins

Плагины для [ARES](https://github.com/Klajnor/ARES). Плагин — отдельный исполняемый файл, который ARES запускает как дочерний процесс и вызывает по stdio (JSON-RPC 2.0, одна JSON-строка на сообщение). Ядро ARES остаётся одним бинарником; формат манифеста и протокол описаны в ARES: `docs/ru/plugins.md` (EN: `docs/en/plugins.md`).

## ponytail — lazy senior dev mode

«Лучший код — тот, который не пришлось писать». Плагин переносит в ARES режим ленивого сеньора: минимальное изменение, которое полностью решает задачу, и короткий отчёт в конце ответа (что пропущено/не проверено и какой риск). Адаптация [ponytail](https://github.com/DietrichGebert/ponytail) (MIT, Copyright (c) 2026 DietrichGebert): тексты навыков — из `skills/` исходного репозитория, подогнаны под ARES (команды `/ponytail ...` заменены на инструмент плагина и `skill_read`, убраны несуществующие в ARES сущности); лицензия — `ponytail/LICENSE`.

Что даёт плагин в ARES:

- **навыки (skills)**: `ponytail`, `ponytail-review`, `ponytail-audit`, `ponytail-debt`, `ponytail-gain`, `ponytail-help` — видны в списке навыков (системный промпт) и читаются через `skill_read`;
- **тул `plugin_ponytail_ponytail`**: включает режим и возвращает инструкции для уровня `lite` / `full` (по умолчанию) / `ultra`: `{"level": "lite"|"full"|"ultra"}` (без аргументов — `full`);
- **фрагмент системного промпта** (`prompt`): при фразах «ponytail», «be lazy», «yagni», «самый простой способ», «меньше кода» и жалобах на переусложнение агент читает навык `ponytail` через `skill_read` и следует ему до конца сессии.

Протокол: `initialize`, `tools/list`, `tools/call` (тул `ponytail`), `prompt`, уведомление `shutdown`; неизвестный метод — ошибка `-32601`, битый JSON — `-32700`, неверные параметры — `-32602`, паника в обработчике — `-32603` (процесс остаётся жив). stdout — только строки JSON-RPC, диагностика — в stderr.

### Сборка

Нужен Go 1.27+ (только стандартная библиотека, без зависимостей):

```powershell
go build -o ponytail\ponytail.exe .\ponytail
go test ./...
```

Бинарник `ponytail.exe` в git не хранится (`.gitignore`: `*.exe`) — соберите его перед установкой.

### Установка

Скопировать каталог плагина в каталог плагинов ARES (`%USERPROFILE%\.ares\plugins\ponytail\`; `ARES_HOME` переопределяет каталог настроек):

```powershell
New-Item -ItemType Directory -Force "$env:USERPROFILE\.ares\plugins\ponytail" | Out-Null
Copy-Item -Recurse -Force ponytail\* "$env:USERPROFILE\.ares\plugins\ponytail\"
```

В каталоге плагина должны оказаться `plugin.json`, `ponytail.exe` и `skills\...` (лишние `main.go`/`*_test.go` не мешают: ARES читает только `plugin.json`, команду и `skills\**\SKILL.md`). Проверка:

```powershell
ares plugins list
```

Ожидаемый вывод:

```
Plugins (1):
- ponytail — Ponytail 1.0.0: Lazy senior dev mode (ponytail)
  tools (1): plugin_ponytail_ponytail
  prompt: yes
```

### Использование в ARES

- Скажите «ponytail» / «be lazy» / «самый простой способ» / попросите меньше кода — агент прочитает навык `ponytail` через `skill_read` и будет следовать ему до конца сессии; «stop ponytail» / «normal mode» выключает режим.
- Уровень: тул `plugin_ponytail_ponytail` с `{"level": "lite" | "full" | "ultra"}` (без уровня — `full`); тул возвращает текст инструкций режима (≤ 6000 символов).
- Обзор и остальные навыки: `skill_read` с именем `ponytail-review`, `ponytail-audit`, `ponytail-debt`, `ponytail-gain`, `ponytail-help`.

---

# ARES plugins (EN)

Plugins for [ARES](https://github.com/Klajnor/ARES). A plugin is a standalone executable that ARES starts as a child process and talks to over stdio (JSON-RPC 2.0, one JSON object per line). The ARES core stays a single binary; the manifest format and the protocol are documented in ARES: `docs/en/plugins.md`.

## ponytail — lazy senior dev mode

"The best code is the code never written." The plugin brings the lazy senior developer mode into ARES: the smallest change that fully solves the task, plus a short closing report (what was skipped or not checked, and any risk). Adapted from [ponytail](https://github.com/DietrichGebert/ponytail) (MIT, Copyright (c) 2026 DietrichGebert): the skill texts come from `skills/` of the upstream repository and are adjusted for ARES (`/ponytail ...` commands replaced by the plugin tool and `skill_read`, host-only features removed); see `ponytail/LICENSE`.

What the plugin adds to ARES:

- **skills**: `ponytail`, `ponytail-review`, `ponytail-audit`, `ponytail-debt`, `ponytail-gain`, `ponytail-help` — listed in the system prompt and loaded via `skill_read`;
- **tool `plugin_ponytail_ponytail`**: activates the mode and returns the mode instructions for level `lite` / `full` (default) / `ultra`: `{"level": "lite"|"full"|"ultra"}` (no arguments — `full`);
- **system prompt fragment** (`prompt`): on "ponytail", "be lazy", "yagni", "самый простой способ", "меньше кода" or complaints about over-engineering the agent reads the `ponytail` skill via `skill_read` and follows it for the rest of the session.

Protocol: `initialize`, `tools/list`, `tools/call` (tool `ponytail`), `prompt`, `shutdown` notification; unknown method → `-32601`, broken JSON → `-32700`, invalid params → `-32602`, handler panic → `-32603` (the process stays alive). stdout carries only JSON-RPC lines; diagnostics go to stderr.

### Build

Go 1.27+ is required (standard library only, no dependencies):

```powershell
go build -o ponytail\ponytail.exe .\ponytail
go test ./...
```

The `ponytail.exe` binary is not tracked in git (`.gitignore`: `*.exe`) — build it before installing.

### Install

Copy the plugin directory into the ARES plugins directory (`%USERPROFILE%\.ares\plugins\ponytail\`; `ARES_HOME` overrides the settings directory):

```powershell
New-Item -ItemType Directory -Force "$env:USERPROFILE\.ares\plugins\ponytail" | Out-Null
Copy-Item -Recurse -Force ponytail\* "$env:USERPROFILE\.ares\plugins\ponytail\"
```

The plugin directory must contain `plugin.json`, `ponytail.exe` and `skills\...` (extra `main.go`/`*_test.go` files are harmless: ARES reads only `plugin.json`, the command and `skills\**\SKILL.md`). Check with:

```powershell
ares plugins list
```

### Usage in ARES

- Say "ponytail" / "be lazy" / "самый простой способ" / ask for less code — the agent reads the `ponytail` skill via `skill_read` and follows it for the rest of the session; "stop ponytail" / "normal mode" turns it off.
- Level: call `plugin_ponytail_ponytail` with `{"level": "lite" | "full" | "ultra"}` (no level — `full`); it returns the mode instructions (≤ 6000 characters).
- Other skills: `skill_read` with name `ponytail-review`, `ponytail-audit`, `ponytail-debt`, `ponytail-gain`, `ponytail-help`.

## License and attribution

- `ponytail/skills/` and adapted texts — from [DietrichGebert/ponytail](https://github.com/DietrichGebert/ponytail), MIT, Copyright (c) 2026 DietrichGebert; the license text is in `ponytail/LICENSE`.
