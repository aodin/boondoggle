package boondoggle

import (
	"strings"
	"testing"
)

func TestArticleCopyCodeButtons(t *testing.T) {
	for _, test := range []struct {
		name, markdown string
		wantScripts    int
	}{
		{"highlighted blocks", chromaInput + "\n" + chromaInput, 1},
		{"indented block", "    a < b && b > c\n", 1},
		{"inline only", "Use `go test` to run the tests.\n", 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			article := Article{Raw: []byte(test.markdown)}
			if err := article.Transform(ChromaCode, MarkdownToHTML); err != nil {
				t.Fatal(err)
			}
			page, err := article.RenderWith(ExampleArticleTemplate)
			if err != nil {
				t.Fatal(err)
			}

			body := string(article.HTML)
			if strings.Contains(body, "<script") || !strings.Contains(string(page), body) {
				t.Fatal("the article body shared with feeds should stay unchanged")
			}
			const copyText = "navigator.clipboard.writeText(code.textContent)"
			if n := strings.Count(string(page), copyText); n != test.wantScripts {
				t.Errorf("got %d copy scripts, want %d", n, test.wantScripts)
			}
		})
	}
}
