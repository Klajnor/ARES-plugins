// Command ponytail is an ARES plugin: lazy senior dev mode ("the best code is
// the code never written"). It speaks JSON-RPC 2.0 over stdin/stdout, one JSON
// object per line (see docs/en/plugins.md in the ARES repository).
//
// Methods: initialize, tools/list, tools/call (the single tool "ponytail") and
// prompt; the shutdown notification or stdin EOF ends the process. stdout
// carries only JSON-RPC lines; diagnostics go to stderr.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

const (
	pluginName    = "Ponytail"
	pluginVersion = "1.0.0"
	pluginDesc    = "Lazy senior dev mode (ponytail)"
)

// maxLineBytes — предел строки stdin (ARES шлёт до 4 MiB на строку).
const maxLineBytes = 4 << 20

func main() {
	os.Exit(run(os.Stdin, os.Stdout, os.Stderr))
}

// run читает строки JSON-RPC из stdin и пишет ответы в stdout; возвращает код выхода.
func run(stdin io.Reader, stdout, stderr io.Writer) int {
	logf := func(format string, args ...any) {
		fmt.Fprintf(stderr, "ponytail: "+format+"\n", args...)
	}
	sc := bufio.NewScanner(stdin)
	sc.Buffer(make([]byte, 0, 64*1024), maxLineBytes)
	w := bufio.NewWriter(stdout)
	srv := &server{logf: logf}
	for sc.Scan() {
		out, stop := srv.handleLine(sc.Text())
		if out != "" {
			if _, err := w.WriteString(out + "\n"); err != nil {
				logf("write: %v", err)
				return 1
			}
			if err := w.Flush(); err != nil {
				logf("flush: %v", err)
				return 1
			}
		}
		if stop {
			return 0
		}
	}
	if err := sc.Err(); err != nil {
		logf("read: %v", err)
		return 1
	}
	return 0
}
