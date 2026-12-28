package boondoggle

import (
	"html/template"
	"os"
	"path/filepath"
	"strings"
)

// Example Templates
var ExampleArticleTemplate = template.Must(template.New("article").Parse(`<!DOCTYPE html>
<html>
  <head>
    <meta charset="utf-8">
    <title>{{ .Title }}</title>
  </head>
  <body>
    <h1>{{ .Title }}</h1>
    {{ if not .Date.IsZero }}<h4>{{ .Date.Format "Monday, January 2, 2006" }}</h4>{{ end }}
    {{ .HTML }}{{ .CopyCodeButtons }}
  </body>
</html>
`))

var ExampleIndexTemplate = template.Must(template.New("index").Parse(`<!DOCTYPE html>
<html>
  <head>
    <title>My Site</title>
  </head>
  <body>
    {{ range $article := .Articles }}
    <article>
      <h1>{{ $article.Title }}</h1>
    </article>
    {{ end }}
  </body>
</html>
`))

var ExampleTagsTemplate = template.Must(template.New("tags").Parse(`<!DOCTYPE html>
<html>
  <head>
    <title>Tags</title>
  </head>
  <body>
    <ul>
    {{ range $tag := .Tags }}
      <li>{{ $tag }}</li>
	  {{ end }}
	</ul>
  </body>
</html>
`))

// CopyCodeButtons adds a copy button before each code block. Custom article
// templates can include {{ .CopyCodeButtons }} once after {{ .HTML }}.
func (article Article) CopyCodeButtons() template.HTML {
	if !strings.Contains(string(article.HTML), "<pre") {
		return ""
	}
	return `<script>
    for (const pre of document.querySelectorAll('pre')) {
      // Pygments puts its spans directly in the pre, without a code element.
      const code = pre.matches('.highlight > pre') ? pre : pre.querySelector(':scope > code');
      if (!code) continue;

      const button = document.createElement('button');
      button.type = 'button';
      button.className = 'copy-code';
      button.setAttribute('aria-live', 'polite');
      const label = '📋 Copy code';
      button.textContent = label;

      let reset;
      button.addEventListener('click', async () => {
        try {
          await navigator.clipboard.writeText(code.textContent);
          button.textContent = 'Copied!';
        } catch {
          window.getSelection().selectAllChildren(code);
          button.textContent = 'Code selected. Copy manually.';
        }
        clearTimeout(reset);
        reset = setTimeout(() => { button.textContent = label; }, 2000);
      });
      pre.before(button);
    }
    </script>`
}

type Templates map[string]*template.Template

func ParseTemplates(path string) (Templates, error) {
	parsed := Templates{}

	files, err := os.ReadDir(path)
	if err != nil {
		return parsed, err
	}

	layout := filepath.Join(path, "_layout.html")

	for _, file := range files {
		filename := strings.ToLower(file.Name())
		extension := filepath.Ext(filename)

		if extension != HTMLExt {
			continue
		}

		fullpath := filepath.Join(path, filename)
		name := strings.TrimSuffix(filename, HTMLExt)

		if parsed[name], err = template.ParseFiles(layout, fullpath); err != nil {
			return parsed, err
		}
	}
	return parsed, nil
}
