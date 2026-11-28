package testtable

import (
	"bytes"
	"encoding/json"
	"html"
	"html/template"
	"path"
	"strings"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

// formatter writes highlighted code with class names, so one style sheet
// serves the light and the dark theme.
var formatter = chromahtml.New(chromahtml.WithClasses(true), chromahtml.TabWidth(4))

// highlightCSS returns the style sheet of the code colors, one theme for
// each color scheme.
func highlightCSS() template.CSS {
	var light, dark bytes.Buffer
	_ = formatter.WriteCSS(&light, styles.Get("github"))
	_ = formatter.WriteCSS(&dark, styles.Get("github-dark"))
	return template.CSS("@media (prefers-color-scheme: light) {\n" + light.String() + "\n}\n" +
		"@media (prefers-color-scheme: dark) {\n" + dark.String() + "\n}\n")
}

// code returns the text as a highlighted block, with the language that its
// key and its text suggest, or as plain text for none.
func code(key, text string) template.HTML {
	lexer := lexerFor(key, text)
	if lexer == nil {
		return template.HTML(`<pre class="chroma plain">` + html.EscapeString(text) + `</pre>`) //nolint:gosec // The text is escaped.
	}
	it, err := lexer.Tokenise(nil, text)
	if err != nil {
		return template.HTML(`<pre class="chroma plain">` + html.EscapeString(text) + `</pre>`) //nolint:gosec // The text is escaped.
	}
	var b bytes.Buffer
	if err := formatter.Format(&b, styles.Get("github"), it); err != nil {
		return template.HTML(`<pre class="chroma plain">` + html.EscapeString(text) + `</pre>`) //nolint:gosec // The text is escaped.
	}
	return template.HTML(b.String()) //nolint:gosec // chroma escapes the tokens.
}

// lexerFor returns the lexer that the key, a file name, or the text's
// first line suggests.
func lexerFor(key, text string) chroma.Lexer {
	switch path.Ext(key) {
	case ".templ":
		return lexers.Get("templ")
	case ".go":
		return lexers.Get("go")
	case ".json":
		return lexers.Get("json")
	case ".yaml", ".yml":
		return lexers.Get("yaml")
	}
	trimmed := strings.TrimSpace(text)
	switch k := strings.ToLower(key); {
	case k == "templ" || k == "template" || k == "body":
		return lexers.Get("templ")
	case k == "state" || k == "go" || k == "source":
		return lexers.Get("go")
	case strings.HasPrefix(trimmed, "<"):
		return lexers.Get("html")
	case startsWithAny(trimmed, "package ", "import ", "func ", "type ", "var ", "const "):
		return lexers.Get("go")
	case (strings.HasPrefix(trimmed, "[") || strings.HasPrefix(trimmed, "{")) && json.Valid([]byte(trimmed)):
		return lexers.Get("json")
	}
	return nil
}

// startsWithAny reports whether s starts with one of the prefixes.
func startsWithAny(s string, prefixes ...string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}
