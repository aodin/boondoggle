package boondoggle

import (
	"bytes"
	"os/exec"
	"testing"

	"github.com/alecthomas/chroma/v2/quick"
)

var chromaInput = "```sql\n" +
	"SELECT * FROM TABLE;\n" +
	"```\n"

var chromaOutput = `<pre class="chroma dark"><code><span class="line"><span class="cl"><span class="k">SELECT</span><span class="w"> </span><span class="o">*</span><span class="w"> </span><span class="k">FROM</span><span class="w"> </span><span class="k">TABLE</span><span class="p">;</span><span class="w">
</span></span></span></code></pre>` + "\n"

func TestChroma(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // Test highlighting without an installed SQL formatter.
	var example Article
	example.Raw = []byte(chromaInput)

	if err := ChromaCode(&example); err != nil {
		t.Fatal(err)
	}

	if string(example.Raw) != chromaOutput {
		t.Errorf("unexpected chroma output: %s", example.Raw)
	}
}

func TestFormatBeforeHighlighting(t *testing.T) {
	for _, tc := range []struct {
		lang, tool, source, want string
	}{
		{"go", "", "x:=1", "x := 1"},
		{"go", "", "x:=", "x:="},
		{"python", "black", "x=1+2", "x = 1 + 2"},
		{"py", "black", "def (", "def ("},
		{"sql", "sqlformat", "SELECT * FROM books;", "SELECT *\nFROM books;"},
		{"js", "prettier", "const x=42", "const x = 42;"},
		{"javascript", "prettier", "const x=", "const x="},
		{"css", "prettier", "p{color:red}", "p {\n  color: red;\n}"},
		{"text", "", "x:=1", "x:=1"},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			if tc.tool != "" {
				if _, err := exec.LookPath(tc.tool); err != nil {
					t.Skipf("%s not installed", tc.tool)
				}
			}
			var want bytes.Buffer
			if err := quick.Highlight(&want, tc.want+"\n", tc.lang, "pre", "monokai"); err != nil {
				t.Fatal(err)
			}
			want.WriteByte('\n')
			var article Article
			article.Raw = []byte(CodeFence + tc.lang + "\n" + tc.source + "\n" + CodeFence + "\n")
			if err := ChromaCode(&article); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(article.Raw, want.Bytes()) {
				t.Errorf("expected highlighted %q, got %s", tc.want, article.Raw)
			}
		})
	}
}
