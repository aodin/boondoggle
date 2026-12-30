package boondoggle

import (
	"bytes"
	"context"
	"go/format"
	"os/exec"
	"strings"
	"time"
)

// formatCode is best effort: examples of invalid syntax can be intentional.
func formatCode(lang, source string) string {
	if strings.TrimSpace(source) == "" {
		return source
	}

	var args []string
	switch lang {
	case "go", "golang":
		formatted, err := format.Source([]byte(source))
		if err != nil {
			return source
		}
		return string(formatted)
	case "py", "python":
		args = []string{"black", "--quiet", "-"}
	case "sql":
		args = []string{"sqlformat", "--reindent", "-"}
	case "js", "javascript":
		args = []string{"prettier", "--no-config", "--no-editorconfig", "--parser", "babel"}
	case "css":
		args = []string{"prettier", "--no-config", "--no-editorconfig", "--parser", "css"}
	default:
		return source
	}

	// Only fixed commands and arguments reach exec. The example is always stdin.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdin = strings.NewReader(source)
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if err != nil || len(bytes.TrimSpace(out)) == 0 {
		return source
	}

	// sqlformat can omit the final newline of a fenced block.
	formatted := strings.ReplaceAll(string(out), "\r\n", "\n")
	if !strings.HasSuffix(formatted, "\n") {
		formatted += "\n"
	}
	return formatted
}
