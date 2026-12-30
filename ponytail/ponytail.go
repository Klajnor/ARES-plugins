package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

// ponytailSkill — текст навыка ponytail (тот же файл, что виден в skill_read):
// из него собирается ответ тула ponytail.
//
//go:embed skills/ponytail/SKILL.md
var ponytailSkill string

// maxModeRunes — предел текста инструкций режима в ответе tools/call.
const maxModeRunes = 6000

type initializeResult struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
}

type toolDef struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

// toolResult — результат tools/call (формат ARES: content + isError).
type toolResult struct {
	Content string `json:"content"`
	IsError bool   `json:"isError,omitempty"`
}

type promptResult struct {
	Text string `json:"text"`
}

const toolDescription = "Activate ponytail lazy senior dev mode (lazy senior developer: the best code is the code never written) and return the mode instructions for this session. Optional level: lite, full (default) or ultra."

var toolSchema = json.RawMessage(`{"type":"object","properties":{"level":{"type":"string","enum":["lite","full","ultra"],"description":"Ponytail level: lite (build what was asked, name the smaller option), full (default: the smallest complete change), ultra (also question the request)"}}}`)

// promptText — короткий фрагмент системного промпта (≤ 1500 символов).
const promptText = `Ponytail plugin (lazy senior dev mode) is installed. Skills: ponytail, ponytail-review, ponytail-audit, ponytail-debt, ponytail-gain, ponytail-help — read them with skill_read. When the user says "ponytail", "be lazy", "yagni", "simplest solution", "самый простой способ", "меньше кода", or complains about over-engineering or bloat — read the ponytail skill via skill_read and follow it for the rest of the session. Levels: lite, full (default), ultra: call the plugin_ponytail_ponytail tool to activate the mode (it returns the mode instructions) or to switch the level. The level sticks until the user says "stop ponytail" or "normal mode".`

// levelLines — строка текущего уровня в тексте инструкций modeText.
var levelLines = map[string]string{
	"lite":  "Current level: lite — build what was asked; name the smaller option in one line and let the user pick.",
	"full":  "Current level: full (default) — the rules above: the smallest complete change, a check where the logic needs one, a reply that names what was skipped and any risk.",
	"ultra": "Current level: ultra — the rules above, and also question the request: before building, push back on any part the need does not justify.",
}

const modeReminder = "End your reply with one or two lines: what you skipped or did not check, and any risk the user must know."

// toolCallParams — params метода tools/call.
type toolCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type ponytailArgs struct {
	Level string `json:"level"`
}

// callTool выполняет tools/call: известен один инструмент — ponytail.
func (s *server) callTool(raw json.RawMessage) (any, *rpcError) {
	var p toolCallParams
	if trimmed := bytes.TrimSpace(raw); len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		if err := json.Unmarshal(trimmed, &p); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "invalid params: " + err.Error()}
		}
	}
	switch p.Name {
	case "ponytail":
		return ponytailTool(p.Arguments), nil
	case "":
		return nil, &rpcError{Code: codeInvalidParams, Message: "invalid params: tool name is required"}
	default:
		return nil, &rpcError{Code: codeInvalidParams, Message: "unknown tool: " + p.Name}
	}
}

// ponytailTool возвращает инструкции режима для уровня из arguments (по умолчанию full).
// Неверный уровень/аргументы — результат с isError: модель видит текст ошибки и может исправиться.
func ponytailTool(raw json.RawMessage) toolResult {
	level := "full"
	if trimmed := bytes.TrimSpace(raw); len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		var args ponytailArgs
		if err := json.Unmarshal(trimmed, &args); err != nil {
			return toolResult{Content: `Error: invalid arguments: expected an object like {"level":"lite|full|ultra"}`, IsError: true}
		}
		if lv := strings.ToLower(strings.TrimSpace(args.Level)); lv != "" {
			level = lv
		}
	}
	text, ok := modeText(level)
	if !ok {
		return toolResult{Content: fmt.Sprintf("Error: invalid level %q (allowed: lite, full, ultra)", level), IsError: true}
	}
	return toolResult{Content: text}
}

// modeText собирает текст инструкций режима: шапка с уровнем, тело навыка ponytail
// (встроенный SKILL.md без frontmatter), строка уровня и напоминание о конце ответа.
func modeText(level string) (string, bool) {
	line, ok := levelLines[level]
	if !ok {
		return "", false
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Ponytail mode is active for this session — level: %s. Follow the rules below on every coding task until the user says \"stop ponytail\" or \"normal mode\".\n\n", level)
	b.WriteString(skillBody(ponytailSkill))
	b.WriteString("\n\n")
	b.WriteString(line)
	b.WriteString("\n")
	b.WriteString(modeReminder)
	return cutRunes(b.String(), maxModeRunes), true
}

// skillBody отрезает YAML frontmatter (--- ... ---) от текста SKILL.md.
func skillBody(md string) string {
	lines := strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n")
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for i := 1; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) == "---" {
				return strings.TrimSpace(strings.Join(lines[i+1:], "\n"))
			}
		}
	}
	return strings.TrimSpace(md)
}

// cutRunes обрезает строку до max рун (по границе рун).
func cutRunes(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	runes := 0
	for i := range s {
		if runes == max {
			return s[:i]
		}
		runes++
	}
	return s
}
