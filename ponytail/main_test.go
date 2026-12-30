package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

type rpcResp struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// call прогоняет одну строку через handleLine и разбирает ответ как JSON-RPC.
func call(t *testing.T, line string) rpcResp {
	t.Helper()
	out, stop := (&server{}).handleLine(line)
	if stop {
		t.Fatalf("unexpected stop for %s", line)
	}
	if out == "" {
		t.Fatalf("no output for %s", line)
	}
	if strings.Contains(out, "\n") {
		t.Fatalf("output must be a single line: %q", out)
	}
	return parseResp(t, out)
}

func parseResp(t *testing.T, out string) rpcResp {
	t.Helper()
	var r rpcResp
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatalf("output is not JSON (%v): %s", err, out)
	}
	if r.JSONRPC != "2.0" {
		t.Fatalf("jsonrpc = %q, want 2.0", r.JSONRPC)
	}
	return r
}

func TestInitialize(t *testing.T) {
	r := call(t, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`)
	if r.Error != nil {
		t.Fatalf("unexpected error: %+v", r.Error)
	}
	if string(r.ID) != "1" {
		t.Fatalf("id = %s, want 1", r.ID)
	}
	var res initializeResult
	if err := json.Unmarshal(r.Result, &res); err != nil {
		t.Fatalf("result: %v", err)
	}
	if res.Name != pluginName || res.Version != pluginVersion || res.Description != pluginDesc {
		t.Fatalf("initialize result = %+v", res)
	}
}

func TestStringID(t *testing.T) {
	r := call(t, `{"jsonrpc":"2.0","id":"abc","method":"initialize","params":{}}`)
	if string(r.ID) != `"abc"` {
		t.Fatalf("id = %s, want \"abc\"", r.ID)
	}
}

func TestToolsList(t *testing.T) {
	r := call(t, `{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`)
	if r.Error != nil {
		t.Fatalf("unexpected error: %+v", r.Error)
	}
	var tools []toolDef
	if err := json.Unmarshal(r.Result, &tools); err != nil {
		t.Fatalf("result: %v", err)
	}
	if len(tools) != 1 || tools[0].Name != "ponytail" {
		t.Fatalf("tools = %+v", tools)
	}
	if tools[0].Description == "" {
		t.Fatal("empty tool description")
	}
	var schema struct {
		Type       string `json:"type"`
		Properties map[string]struct {
			Type string   `json:"type"`
			Enum []string `json:"enum"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(tools[0].Parameters, &schema); err != nil {
		t.Fatalf("parameters schema: %v", err)
	}
	if schema.Type != "object" {
		t.Fatalf("schema type = %q", schema.Type)
	}
	level, ok := schema.Properties["level"]
	if !ok || level.Type != "string" {
		t.Fatalf("level property = %+v", level)
	}
	if strings.Join(level.Enum, ",") != "lite,full,ultra" {
		t.Fatalf("level enum = %v", level.Enum)
	}
}

func toolContent(t *testing.T, r rpcResp) toolResult {
	t.Helper()
	if r.Error != nil {
		t.Fatalf("unexpected error: %+v", r.Error)
	}
	var res toolResult
	if err := json.Unmarshal(r.Result, &res); err != nil {
		t.Fatalf("result: %v", err)
	}
	return res
}

func TestToolsCallPonytailDefault(t *testing.T) {
	r := call(t, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"ponytail"}}`)
	res := toolContent(t, r)
	if res.IsError {
		t.Fatalf("unexpected isError: %s", res.Content)
	}
	for _, want := range []string{
		"level: full",
		"# Ponytail",
		"## The smallest complete change",
		"Current level: full",
		"| **lite** |",
		"| **ultra** |",
		"what you skipped or did not check",
		"plugin_ponytail_ponytail",
	} {
		if !strings.Contains(res.Content, want) {
			t.Errorf("content missing %q", want)
		}
	}
	if strings.HasPrefix(strings.TrimSpace(res.Content), "---") || strings.Contains(res.Content, "name: ponytail") {
		t.Errorf("frontmatter leaked into mode text: %q", res.Content[:80])
	}
	if n := utf8.RuneCountInString(res.Content); n > maxModeRunes {
		t.Errorf("mode text is %d runes, limit %d", n, maxModeRunes)
	}
}

func TestToolsCallPonytailLevels(t *testing.T) {
	cases := []struct {
		args  string
		level string
	}{
		{`{"level":"lite"}`, "lite"},
		{`{"level":"full"}`, "full"},
		{`{"level":"ultra"}`, "ultra"},
		{`{"level":" ULTRA "}`, "ultra"},
		{`{}`, "full"},
		{`null`, "full"},
	}
	for _, tc := range cases {
		line := `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"ponytail","arguments":` + tc.args + `}}`
		res := toolContent(t, call(t, line))
		if res.IsError {
			t.Fatalf("args %s: unexpected isError: %s", tc.args, res.Content)
		}
		if !strings.Contains(res.Content, "level: "+tc.level) || !strings.Contains(res.Content, "Current level: "+tc.level) {
			t.Errorf("args %s: content does not name level %s", tc.args, tc.level)
		}
	}
}

func TestToolsCallInvalidLevel(t *testing.T) {
	r := call(t, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"ponytail","arguments":{"level":"turbo"}}}`)
	res := toolContent(t, r)
	if !res.IsError {
		t.Fatalf("expected isError for unknown level, got %+v", res)
	}
	if !strings.Contains(res.Content, "invalid level") || !strings.Contains(res.Content, "lite, full, ultra") {
		t.Errorf("error text = %q", res.Content)
	}
}

func TestToolsCallInvalidArguments(t *testing.T) {
	r := call(t, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"ponytail","arguments":"nope"}}`)
	res := toolContent(t, r)
	if !res.IsError || !strings.Contains(res.Content, "invalid arguments") {
		t.Fatalf("result = %+v", res)
	}
}

func TestToolsCallUnknownTool(t *testing.T) {
	r := call(t, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"nope"}}`)
	if r.Error == nil || r.Error.Code != codeInvalidParams || !strings.Contains(r.Error.Message, "unknown tool") {
		t.Fatalf("error = %+v", r.Error)
	}
}

func TestToolsCallMissingName(t *testing.T) {
	r := call(t, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{}}`)
	if r.Error == nil || r.Error.Code != codeInvalidParams || !strings.Contains(r.Error.Message, "tool name is required") {
		t.Fatalf("error = %+v", r.Error)
	}
}

func TestToolsCallInvalidParams(t *testing.T) {
	r := call(t, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":5}`)
	if r.Error == nil || r.Error.Code != codeInvalidParams {
		t.Fatalf("error = %+v", r.Error)
	}
}

func TestPrompt(t *testing.T) {
	r := call(t, `{"jsonrpc":"2.0","id":4,"method":"prompt","params":{}}`)
	if r.Error != nil {
		t.Fatalf("unexpected error: %+v", r.Error)
	}
	var res promptResult
	if err := json.Unmarshal(r.Result, &res); err != nil {
		t.Fatalf("result: %v", err)
	}
	if n := utf8.RuneCountInString(res.Text); n == 0 || n > 1500 {
		t.Fatalf("prompt text is %d runes, want 1..1500", n)
	}
	for _, want := range []string{"skill_read", "ponytail", "ponytail-review", "ponytail-audit", "ponytail-debt", "ponytail-gain", "ponytail-help", "lite", "full", "ultra", "plugin_ponytail_ponytail", "самый простой способ"} {
		if !strings.Contains(res.Text, want) {
			t.Errorf("prompt missing %q", want)
		}
	}
}

func TestUnknownMethod(t *testing.T) {
	r := call(t, `{"jsonrpc":"2.0","id":7,"method":"foo/bar","params":{}}`)
	if r.Error == nil || r.Error.Code != codeMethodNotFound || !strings.Contains(r.Error.Message, "foo/bar") {
		t.Fatalf("error = %+v", r.Error)
	}
	if string(r.ID) != "7" {
		t.Fatalf("id = %s, want 7", r.ID)
	}
}

func TestNotificationsGetNoResponse(t *testing.T) {
	for _, line := range []string{
		`{"jsonrpc":"2.0","method":"tools/list"}`,
		`{"jsonrpc":"2.0","method":"foo"}`,
		`   `,
	} {
		out, stop := (&server{}).handleLine(line)
		if out != "" || stop {
			t.Errorf("line %q: out=%q stop=%v, want no response", line, out, stop)
		}
	}
}

func TestParseError(t *testing.T) {
	r := call(t, `{"jsonrpc":`)
	if r.Error == nil || r.Error.Code != codeParseError {
		t.Fatalf("error = %+v", r.Error)
	}
	if string(r.ID) != "null" {
		t.Fatalf("id = %s, want null", r.ID)
	}
}

func TestInvalidRequest(t *testing.T) {
	r := call(t, `[1,2,3]`)
	if r.Error == nil || r.Error.Code != codeInvalidRequest {
		t.Fatalf("array: error = %+v", r.Error)
	}
	r = call(t, `{"jsonrpc":"2.0","id":9}`)
	if r.Error == nil || r.Error.Code != codeInvalidRequest || string(r.ID) != "9" {
		t.Fatalf("missing method: resp = %+v id=%s", r.Error, r.ID)
	}
}

func TestShutdown(t *testing.T) {
	out, stop := (&server{}).handleLine(`{"jsonrpc":"2.0","method":"shutdown"}`)
	if out != "" || !stop {
		t.Fatalf("shutdown notification: out=%q stop=%v", out, stop)
	}
	out, stop = (&server{}).handleLine(`{"jsonrpc":"2.0","id":8,"method":"shutdown"}`)
	if out != "" || !stop {
		t.Fatalf("shutdown request: out=%q stop=%v", out, stop)
	}
}

func TestPanicRecovery(t *testing.T) {
	srv := &server{dispatchFn: func(request) (any, *rpcError) { panic("boom") }}
	for i := 0; i < 2; i++ {
		out, stop := srv.handleLine(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
		if stop || out == "" {
			t.Fatalf("after panic: out=%q stop=%v", out, stop)
		}
		r := parseResp(t, out)
		if r.Error == nil || r.Error.Code != codeInternalError || string(r.ID) != "1" {
			t.Fatalf("panic response = %+v id=%s", r.Error, r.ID)
		}
	}
}

func TestCutRunes(t *testing.T) {
	if got := cutRunes("abc", 2); got != "ab" {
		t.Errorf("cutRunes(abc, 2) = %q", got)
	}
	if got := cutRunes("привет", 3); got != "при" {
		t.Errorf("cutRunes(привет, 3) = %q", got)
	}
	if got := cutRunes("abc", 5); got != "abc" {
		t.Errorf("cutRunes(abc, 5) = %q", got)
	}
	if got := cutRunes("", 0); got != "" {
		t.Errorf("cutRunes(\"\", 0) = %q", got)
	}
}

func TestRunOverPipes(t *testing.T) {
	lines := []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"ponytail","arguments":{"level":"lite"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"prompt","params":{}}`,
		`not json`,
		`{"jsonrpc":"2.0","id":5,"method":"bogus"}`,
		``,
		`{"jsonrpc":"2.0","method":"shutdown"}`,
		`{"jsonrpc":"2.0","id":6,"method":"initialize","params":{}}`,
	}
	var out, errBuf bytes.Buffer
	code := run(strings.NewReader(strings.Join(lines, "\n")+"\n"), &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr: %s", code, errBuf.String())
	}
	if errBuf.Len() != 0 {
		t.Fatalf("unexpected stderr: %s", errBuf.String())
	}
	got := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(got) != 6 {
		t.Fatalf("got %d response lines, want 6:\n%s", len(got), out.String())
	}
	wantIDs := []string{"1", "2", "3", "4", "null", "5"}
	for i, line := range got {
		if !strings.HasPrefix(line, `{"jsonrpc":"2.0"`) {
			t.Fatalf("line %d is not a JSON-RPC line: %q", i, line)
		}
		r := parseResp(t, line)
		if string(r.ID) != wantIDs[i] {
			t.Errorf("line %d id = %s, want %s", i, r.ID, wantIDs[i])
		}
	}
	if strings.Contains(out.String(), `"id":6`) {
		t.Error("request after shutdown was processed")
	}
}

func TestRunEOF(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run(strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`+"\n"), &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr: %s", code, errBuf.String())
	}
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 1 {
		t.Fatalf("got %d lines, want 1: %q", len(lines), out.String())
	}
	parseResp(t, lines[0])
}

func TestRunEmptyInput(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run(strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	if out.Len() != 0 || errBuf.Len() != 0 {
		t.Fatalf("out=%q stderr=%q, want empty", out.String(), errBuf.String())
	}
}
