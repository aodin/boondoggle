package boondoggle

import (
	"cmp"
	"html"
	"html/template"
	"io"
	"net/url"
	"strconv"
	"strings"

	"github.com/russross/blackfriday/v2"
)

// MarkdownToHTML converts Markdown to HTML with links to each section.
func MarkdownToHTML(article *Article) (err error) {
	renderer := headingRenderer{blackfriday.NewHTMLRenderer(blackfriday.HTMLRendererParameters{
		Flags: blackfriday.CommonHTMLFlags,
	})}
	article.HTML = template.HTML(blackfriday.Run(article.Raw, blackfriday.WithRenderer(renderer)))
	return nil
}

// MarkdownToHTML must have the Transformer function signature
var _ = Transformer(MarkdownToHTML)

type headingRenderer struct {
	*blackfriday.HTMLRenderer
}

// Reserve explicit {#ids} before generating links, even when they appear
// after a heading with the same text.
func (r headingRenderer) RenderHeader(w io.Writer, doc *blackfriday.Node) {
	var headings []*blackfriday.Node
	ids := make(headingIDs)
	doc.Walk(func(n *blackfriday.Node, entering bool) blackfriday.WalkStatus {
		if entering && n.Type == blackfriday.Heading {
			headings = append(headings, n)
			if n.HeadingID != "" {
				n.HeadingID = ids.claim(n.HeadingID)
			}
			return blackfriday.SkipChildren
		}
		return blackfriday.GoToNext
	})
	for _, heading := range headings {
		ids.link(heading)
	}
	r.HTMLRenderer.RenderHeader(w, doc)
}

// Each entry holds the next suffix to try for an ID already in use.
type headingIDs map[string]int

func (ids headingIDs) claim(base string) string {
	id := base
	for ids[id] != 0 {
		id = base + "-" + strconv.Itoa(ids[base])
		ids[base]++
	}
	ids[id] = 1
	return id
}

func (ids headingIDs) link(heading *blackfriday.Node) {
	var text strings.Builder
	var separate bool
	heading.Walk(func(n *blackfriday.Node, entering bool) blackfriday.WalkStatus {
		switch n.Type {
		case blackfriday.Text, blackfriday.Code:
			text.Write(n.Literal)
		case blackfriday.Link, blackfriday.HTMLSpan:
			// Inline HTML may also contain a link. Avoid nesting anchors.
			separate = true
		}
		return blackfriday.GoToNext
	})

	id := heading.HeadingID
	if id == "" {
		id = ids.claim(cmp.Or(blackfriday.SanitizedAnchorName(text.String()), "section"))
	}
	heading.HeadingID = html.EscapeString(id)
	link := blackfriday.NewNode(blackfriday.Link)
	link.Destination = []byte("#" + url.PathEscape(id))
	if separate {
		link.Title = []byte("Permalink")
		label := blackfriday.NewNode(blackfriday.Text)
		label.Literal = []byte(" ¶")
		link.AppendChild(label)
	} else {
		for heading.FirstChild != nil {
			link.AppendChild(heading.FirstChild)
		}
	}
	heading.AppendChild(link)
}
