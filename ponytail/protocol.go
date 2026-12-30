package main

import (
	"encoding/json"
	"strings"
)

// JSON-RPC 2.0 error codes.
const (
	codeParseError     = -32700
	codeInvalidRequest = -32600
	codeMethodNotFound = -32601
	codeInvalidParams  = -32602
	codeInternalError  = -32603
)

// request — входящее сообщение: запрос (ID != nil) или уведомление (ID == nil).
type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// jsonNull — "id": null для ошибок, где id запроса не определён (parse error).
var jsonNull = json.RawMessage("null")

// server — обработчик запросов без ввода-вывода: тестируется напрямую.
type server struct {
	logf func(format string, args ...any)
	// dispatchFn — подмена dispatch в тестах (паника); nil = s.dispatch.
	dispatchFn func(req request) (any, *rpcError)
}

func (s *server) log(format string, args ...any) {
	if s.logf != nil {
		s.logf(format, args...)
	}
}

// handleLine обрабатывает одну строку stdin: возвращает ответ ("" — отвечать не нужно)
// и признак остановки (уведомление shutdown). Паника в обработчике не роняет процесс:
// она логируется в stderr и превращается в ошибку -32603.
func (s *server) handleLine(line string) (out string, stop bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return "", false
	}
	if !json.Valid([]byte(trimmed)) {
		return encode(response{JSONRPC: "2.0", ID: jsonNull, Error: &rpcError{Code: codeParseError, Message: "parse error: invalid JSON"}}), false
	}
	var req request
	if err := json.Unmarshal([]byte(trimmed), &req); err != nil {
		return encode(response{JSONRPC: "2.0", ID: jsonNull, Error: &rpcError{Code: codeInvalidRequest, Message: "invalid request: " + err.Error()}}), false
	}
	if req.Method == "shutdown" {
		return "", true
	}
	if req.ID == nil {
		return "", false // уведомление — ответа нет
	}
	if req.Method == "" {
		return encode(response{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: codeInvalidRequest, Message: "invalid request: missing method"}}), false
	}
	result, rpcErr := s.safeDispatch(req)
	if rpcErr != nil {
		return encode(response{JSONRPC: "2.0", ID: req.ID, Error: rpcErr}), false
	}
	return encode(response{JSONRPC: "2.0", ID: req.ID, Result: result}), false
}

// safeDispatch вызывает dispatch с перехватом паники: ошибка -32603, процесс жив.
func (s *server) safeDispatch(req request) (result any, rpcErr *rpcError) {
	defer func() {
		if r := recover(); r != nil {
			s.log("panic in %s: %v", req.Method, r)
			result, rpcErr = nil, &rpcError{Code: codeInternalError, Message: "internal error"}
		}
	}()
	if s.dispatchFn != nil {
		return s.dispatchFn(req)
	}
	return s.dispatch(req)
}

func (s *server) dispatch(req request) (any, *rpcError) {
	switch req.Method {
	case "initialize":
		return initializeResult{Name: pluginName, Version: pluginVersion, Description: pluginDesc}, nil
	case "tools/list":
		return []toolDef{{Name: "ponytail", Description: toolDescription, Parameters: toolSchema}}, nil
	case "tools/call":
		return s.callTool(req.Params)
	case "prompt":
		return promptResult{Text: promptText}, nil
	default:
		return nil, &rpcError{Code: codeMethodNotFound, Message: "method not found: " + req.Method}
	}
}

// encode сериализует ответ в одну JSON-строку (без перевода строки).
func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return `{"jsonrpc":"2.0","id":null,"error":{"code":-32603,"message":"internal error: encode"}}`
	}
	return string(b)
}
