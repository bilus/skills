package testtable

import (
	_ "embed"
	"fmt"
	"html"
	"html/template"
	"io"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Render writes the files as one HTML page with the title.
func Render(w io.Writer, title string, files []File) error {
	views := make([]fileView, 0, len(files))
	for i, f := range files {
		views = append(views, newFileView(i, f))
	}
	data := pageData{Title: title, Files: views, CodeCSS: highlightCSS(), Multi: len(files) > 1}
	if err := page.Execute(w, data); err != nil {
		return fmt.Errorf("render the page: %w", err)
	}
	return nil
}

//go:embed page.html
var pageSource string

// page is the template of the whole page.
var page = template.Must(template.New("page").Parse(pageSource))

// maxInline is the longest one-line value, in bytes, that stays inline
// rather than in a code block.
const maxInline = 80

// pageData is what the page's template reads.
type pageData struct {
	Title   string
	Files   []fileView
	CodeCSS template.CSS
	Multi   bool
}

// fileView is a file with its columns split by where they show.
type fileView struct {
	File
	ID      string
	Stem    string   // the file's name without its extension, as Go's subtests name it
	Short   []Column // keys with their own column
	Given   []Column // long inputs, stacked in one column
	Expect  []Column // long expected results, stacked in one column
	Rows    []rowView
	Added   int
	Changed int
}

// rowView is a case with its values as HTML, in the file view's columns.
type rowView struct {
	Case
	Short  []cell
	Given  []cell
	Expect []cell
	Search string // the case's text in lower case, for the page's filter
	State  string // added, changed or the empty string
}

// cell is one value of a case; Missing marks a key that the case leaves out.
type cell struct {
	Key     string
	Expect  bool
	HTML    template.HTML
	Missing bool
}

// nonID matches the runs of characters that an element id leaves out.
var nonID = regexp.MustCompile(`[^a-zA-Z0-9]+`)

// newFileView splits the file's columns and renders its cases.
func newFileView(index int, f File) fileView {
	v := fileView{
		File:    f,
		ID:      fmt.Sprintf("f%d-%s", index, strings.Trim(nonID.ReplaceAllString(f.Path, "-"), "-")),
		Stem:    strings.TrimSuffix(filepath.Base(f.Path), filepath.Ext(f.Path)),
		Short:   nil,
		Given:   nil,
		Expect:  nil,
		Rows:    nil,
		Added:   0,
		Changed: 0,
	}
	for _, c := range f.Columns {
		switch {
		case c.Short:
			v.Short = append(v.Short, c)
		case c.Expect:
			v.Expect = append(v.Expect, c)
		default:
			v.Given = append(v.Given, c)
		}
	}
	for _, c := range f.Cases {
		switch c.Status {
		case Added:
			v.Added++
		case Changed:
			v.Changed++
		case Unchanged:
		}
		v.Rows = append(v.Rows, rowView{
			Case:   c,
			Short:  cells(c, v.Short),
			Given:  cells(c, v.Given),
			Expect: cells(c, v.Expect),
			Search: strings.ToLower(c.Name + "\n" + c.text()),
			State:  stateName(c.Status),
		})
	}
	return v
}

// cells returns the case's values in the columns' order.
func cells(c Case, cols []Column) []cell {
	out := make([]cell, 0, len(cols))
	for _, col := range cols {
		n, ok := c.Values[col.Key]
		if !ok {
			out = append(out, cell{Key: col.Key, Expect: col.Expect, HTML: "", Missing: true})
			continue
		}
		out = append(out, cell{Key: col.Key, Expect: col.Expect, HTML: value(col.Key, n), Missing: false})
	}
	return out
}

// stateName is the name of a status in the page's markup.
func stateName(s Status) string {
	switch s {
	case Added:
		return "added"
	case Changed:
		return "changed"
	case Unchanged:
	}
	return ""
}

// value returns a YAML value as HTML: a code block, inline text, a list,
// a table of a list of mappings, or labeled entries of a mapping.
func value(key string, n *yaml.Node) template.HTML {
	switch n.Kind {
	case yaml.AliasNode:
		return value(key, n.Alias)
	case yaml.ScalarNode:
		return scalar(key, n.Value)
	case yaml.MappingNode:
		var b strings.Builder
		b.WriteString(`<div class="map">`)
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i].Value
			fmt.Fprintf(&b, `<div class="entry"><div class="entry-key">%s</div>%s</div>`, html.EscapeString(k), value(k, n.Content[i+1]))
		}
		b.WriteString(`</div>`)
		return template.HTML(b.String()) //nolint:gosec // Every part is escaped.
	case yaml.SequenceNode:
		return sequence(key, n.Content)
	case yaml.DocumentNode:
	}
	return ""
}

// scalar returns a scalar as inline text, a code block, or a mark for an
// empty value.
func scalar(key, text string) template.HTML {
	text = strings.TrimRight(text, "\n")
	switch {
	case text == "":
		return `<span class="empty">empty</span>`
	case !strings.Contains(text, "\n") && len(text) <= maxInline && lexerFor(key, text) == nil:
		return template.HTML(`<code class="inline">` + html.EscapeString(text) + `</code>`) //nolint:gosec // The text is escaped.
	}
	return code(key, text)
}

// sequence returns a list of mappings as a table, and any other list as a
// numbered list.
func sequence(key string, items []*yaml.Node) template.HTML {
	var b strings.Builder
	if len(items) == 0 {
		return `<span class="empty">none</span>`
	}
	if !allMappings(items) {
		b.WriteString(`<ol class="list">`)
		for _, item := range items {
			fmt.Fprintf(&b, `<li>%s</li>`, value(key, item))
		}
		b.WriteString(`</ol>`)
		return template.HTML(b.String()) //nolint:gosec // Every part is escaped.
	}
	keys := mappingKeys(items)
	b.WriteString(`<table class="steps"><thead><tr><th>#</th>`)
	for _, k := range keys {
		fmt.Fprintf(&b, `<th>%s</th>`, html.EscapeString(k))
	}
	b.WriteString(`</tr></thead><tbody>`)
	for i, item := range items {
		fmt.Fprintf(&b, `<tr><td class="step-n">%d</td>`, i+1)
		for _, k := range keys {
			b.WriteString(`<td>`)
			if v := lookup(item, k); v != nil {
				b.WriteString(string(value(k, v)))
			}
			b.WriteString(`</td>`)
		}
		b.WriteString(`</tr>`)
	}
	b.WriteString(`</tbody></table>`)
	return template.HTML(b.String()) //nolint:gosec // Every part is escaped.
}

// allMappings reports whether every item is a mapping.
func allMappings(items []*yaml.Node) bool {
	for _, item := range items {
		if item.Kind != yaml.MappingNode {
			return false
		}
	}
	return true
}

// mappingKeys returns the keys of the mappings, in the order of first use.
func mappingKeys(items []*yaml.Node) []string {
	var keys []string
	seen := map[string]bool{}
	for _, item := range items {
		for i := 0; i+1 < len(item.Content); i += 2 {
			if k := item.Content[i].Value; !seen[k] {
				seen[k] = true
				keys = append(keys, k)
			}
		}
	}
	return keys
}

// lookup returns the mapping's value for the key, or nil for none.
func lookup(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}
