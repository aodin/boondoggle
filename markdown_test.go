package boondoggle

import (
	"strings"
	"testing"
)

func TestHeadingAnchors(t *testing.T) {
	article := Article{Raw: []byte(`## Getting *started*

Getting started
---------------

### Custom {#getting-started}

## !!!

    ## Not a heading
`)}

	if err := MarkdownToHTML(&article); err != nil {
		t.Fatal(err)
	}
	html := string(article.HTML)
	for _, want := range []string{
		`<h2 id="getting-started-1"><a href="#getting-started-1">Getting <em>started</em></a></h2>`,
		`<h2 id="getting-started-2"><a href="#getting-started-2">Getting started</a></h2>`,
		`<h3 id="getting-started"><a href="#getting-started">Custom</a></h3>`,
		`<h2 id="section"><a href="#section">!!!</a></h2>`,
		`<pre><code>## Not a heading`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in %s", want, html)
		}
	}
}

func TestHeadingWithLink(t *testing.T) {
	for _, link := range []string{"[the guide](/guide)", `<a href="/guide">the guide</a>`} {
		article := Article{Raw: []byte("## Read " + link + "\n")}
		if err := MarkdownToHTML(&article); err != nil {
			t.Fatal(err)
		}
		html := string(article.HTML)
		if !strings.Contains(html, `<h2 id="read-the-guide">Read <a href="/guide">the guide</a>`) ||
			!strings.Contains(html, `href="#read-the-guide"`) {
			t.Errorf("expected separate links to the guide and the heading: %s", html)
		}
	}
}

func TestUnicodeHeading(t *testing.T) {
	article := Article{Raw: []byte("# Title\n\n## 你好\n")}
	if err := article.Transform(DefaultProcessor...); err != nil {
		t.Fatal(err)
	}
	page, err := article.RenderWith(ExampleArticleTemplate)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), `<meta charset="utf-8">`) ||
		!strings.Contains(string(page), `<h2 id="你好"><a href="#%E4%BD%A0%E5%A5%BD">你好</a></h2>`) {
		t.Errorf("expected a UTF-8 page with a link to the Unicode heading: %s", page)
	}
}
