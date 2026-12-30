---
name: ponytail-help
description: 'Quick reference for ponytail levels, skills and usage. One-shot display. Use for "ponytail help", "how do I use ponytail", "ponytail levels".'
---

# Ponytail Help

Display this reference card when invoked. One-shot, do NOT change mode
or persist anything.

## Levels

| Level | How to switch | What changes |
|-------|---------------|--------------|
| **Lite** | `plugin_ponytail_ponytail` tool with `level: "lite"` | Build what was asked, name the smaller option in one line. |
| **Full** | `plugin_ponytail_ponytail` tool (no level, default) | The smallest complete change, a check where the logic needs one, and a reply that names what was skipped and any risk. Default. |
| **Ultra** | `plugin_ponytail_ponytail` tool with `level: "ultra"` | Also questions the request and pushes back before building. |

The level sticks for the session until changed or until the user says
"stop ponytail" / "normal mode".

## Skills

| Skill | How to trigger | What it does |
|-------|----------------|--------------|
| **ponytail** | `skill_read` name `ponytail`; user says "ponytail", "be lazy", "самый простой способ", "меньше кода" | Lazy mode itself: least new code, clear replies that name skipped work and risks. |
| **ponytail-review** | `skill_read` name `ponytail-review`; "review this", "code review", "review the last commit" | Quality review of a diff: bugs, security, load, missing tests, speed, what to cut. Each finding says what goes wrong and how to fix it. |
| **ponytail-audit** | `skill_read` name `ponytail-audit`; "audit this codebase", "review the whole repo" | The same quality review for the whole repo, ranked. |
| **ponytail-debt** | `skill_read` name `ponytail-debt`; "ponytail debt", "list the shortcuts" | Harvest `shortcut:` comments into a tracked ledger. |
| **ponytail-gain** | `skill_read` name `ponytail-gain`; "what does ponytail save" | Measured-impact scoreboard: less code, less cost, more speed. |
| **ponytail-help** | `skill_read` name `ponytail-help`; "ponytail help" | This card. |

In ARES skills are loaded with the `skill_read` tool; the six names above are
the plugin skills. The plugin also adds a short fragment to the system prompt
and the `plugin_ponytail_ponytail` tool (mode activation and level switch).

## Deactivate

Say "stop ponytail" or "normal mode". Resume anytime by reading the `ponytail`
skill again.

## Not in ARES

The upstream ponytail (Claude Code / OpenCode) has a status band, default-mode
environment/config switches and auto-update. Those host features are not part
of the ARES plugin: the default level is always `full` and levels are chosen
per call with the tool.

## More

Upstream docs + examples: https://github.com/DietrichGebert/ponytail
