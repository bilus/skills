// Package testtable reads YAML files of table-driven test cases and
// renders them as HTML tables.
package testtable

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// File is one YAML file that holds a list of test cases.
type File struct {
	Path    string
	Summary string   // the comment above the first case, without its # marks
	NameKey string   // the key that names a case, such as name or description
	Columns []Column // the keys of the cases, in the order of first use
	Cases   []Case
	Removed []string // names of cases that the older version held and this one lacks
}

// Column is a key that at least one case of a file sets.
type Column struct {
	Key    string
	Expect bool // the key holds an expected result, such as want or error
	Short  bool // every value is one short line, so the key gets its own column
}

// Case is one mapping of a file's list.
type Case struct {
	Index  int // 1 for the first case of the file
	Line   int
	Name   string
	Values map[string]*yaml.Node
	Status Status
}

// Status tells a case's state against an older version of its file.
type Status int

// ErrNotCases reports a YAML document that is no list of mappings.
var ErrNotCases = errors.New("the document is no list of mappings")

// The states of a case against an older version of its file.
const (
	Unchanged Status = iota
	Added
	Changed
)

// Parse reads the cases of a YAML file. nameKey empty picks one.
func Parse(path string, src []byte, nameKey string) (File, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return File{}, fmt.Errorf("%s: %w", path, err)
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.SequenceNode {
		return File{}, fmt.Errorf("%s: %w", path, ErrNotCases)
	}
	list := doc.Content[0]
	for _, item := range list.Content {
		if item.Kind != yaml.MappingNode {
			return File{}, fmt.Errorf("%s:%d: %w", path, item.Line, ErrNotCases)
		}
	}
	if nameKey == "" {
		nameKey = chooseNameKey(list.Content)
	}
	cases := make([]Case, 0, len(list.Content))
	for i, item := range list.Content {
		cases = append(cases, newCase(i+1, item, nameKey))
	}
	return File{
		Path:    path,
		Summary: summary(doc.HeadComment, list.HeadComment, firstHeadComment(list)),
		NameKey: nameKey,
		Columns: columns(list.Content, nameKey),
		Cases:   cases,
		Removed: nil,
	}, nil
}

// Compare returns the file with each case's status against older, an
// older version of the same file.
func Compare(f File, older File) File {
	before := map[string]string{}
	for _, c := range older.Cases {
		before[c.Name] = c.text()
	}
	marked := slices.Clone(f.Cases)
	now := map[string]bool{}
	for i, c := range marked {
		now[c.Name] = true
		text, ok := before[c.Name]
		switch {
		case !ok:
			marked[i].Status = Added
		case text != c.text():
			marked[i].Status = Changed
		default:
			marked[i].Status = Unchanged
		}
	}
	var removed []string
	for _, c := range older.Cases {
		if !now[c.Name] {
			removed = append(removed, c.Name)
		}
	}
	f.Cases = marked
	f.Removed = removed
	return f
}

// AllAdded returns the file with every case marked as added.
func AllAdded(f File) File {
	return Compare(f, File{Path: f.Path, Summary: "", NameKey: f.NameKey, Columns: nil, Cases: nil, Removed: nil})
}

// Touched returns the file with only its added and changed cases.
func Touched(f File) File {
	f.Cases = slices.DeleteFunc(slices.Clone(f.Cases), func(c Case) bool { return c.Status == Unchanged })
	return f
}

// nameKeys are the keys that may name a case. The first key of the first
// case among them wins.
var nameKeys = []string{"name", "description", "title", "case"}

// expectKey matches a key that holds an expected result.
var expectKey = regexp.MustCompile(`(?i)want|expect|error|reject|panic|fail|^steps$|^absent$|^result|^output`)

// maxShort is the longest value, in bytes, that a short column holds.
const maxShort = 40

// newCase reads one mapping as a case.
func newCase(index int, item *yaml.Node, nameKey string) Case {
	values := map[string]*yaml.Node{}
	for i := 0; i+1 < len(item.Content); i += 2 {
		values[item.Content[i].Value] = item.Content[i+1]
	}
	name := ""
	if n, ok := values[nameKey]; ok && n.Kind == yaml.ScalarNode {
		name = strings.TrimSpace(n.Value)
	}
	if name == "" {
		name = fmt.Sprintf("case %d", index)
	}
	return Case{Index: index, Line: item.Line, Name: name, Values: values, Status: Unchanged}
}

// text is the case's YAML without comments, so two versions compare by
// content.
func (c Case) text() string {
	var b strings.Builder
	keys := make([]string, 0, len(c.Values))
	for k := range c.Values {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		out, err := yaml.Marshal(stripComments(c.Values[k]))
		if err != nil {
			out = []byte(c.Values[k].Value)
		}
		fmt.Fprintf(&b, "%s: %s\n", k, out)
	}
	return b.String()
}

// stripComments returns a copy of the node without comments.
func stripComments(n *yaml.Node) *yaml.Node {
	c := *n
	c.HeadComment, c.LineComment, c.FootComment = "", "", ""
	c.Content = make([]*yaml.Node, len(n.Content))
	for i, child := range n.Content {
		c.Content[i] = stripComments(child)
	}
	return &c
}

// chooseNameKey returns the first key of the first case that may name a
// case, or the empty key for none.
func chooseNameKey(items []*yaml.Node) string {
	if len(items) == 0 {
		return ""
	}
	first := items[0]
	for i := 0; i+1 < len(first.Content); i += 2 {
		if slices.Contains(nameKeys, first.Content[i].Value) {
			return first.Content[i].Value
		}
	}
	return ""
}

// columns returns the keys of the cases except the name key, in the
// order of first use.
func columns(items []*yaml.Node, nameKey string) []Column {
	var keys []string
	short := map[string]bool{}
	for _, item := range items {
		for i := 0; i+1 < len(item.Content); i += 2 {
			key, value := item.Content[i].Value, item.Content[i+1]
			if key == nameKey {
				continue
			}
			if _, seen := short[key]; !seen {
				keys = append(keys, key)
				short[key] = true
			}
			short[key] = short[key] && isShort(key, value)
		}
	}
	cols := make([]Column, 0, len(keys))
	for _, k := range keys {
		cols = append(cols, Column{Key: k, Expect: expectKey.MatchString(k), Short: short[k]})
	}
	return cols
}

// isShort reports whether the node is one short line of text that does
// not look like code.
func isShort(key string, n *yaml.Node) bool {
	v := strings.TrimRight(n.Value, "\n")
	return n.Kind == yaml.ScalarNode && !strings.Contains(v, "\n") && len(v) <= maxShort && lexerFor(key, v) == nil
}

// firstHeadComment returns the comment above the list's first item.
func firstHeadComment(list *yaml.Node) string {
	if len(list.Content) == 0 {
		return ""
	}
	return list.Content[0].HeadComment
}

// summary joins the comments, without # marks and without a line that
// says the file is generated.
func summary(comments ...string) string {
	var lines []string
	for _, c := range comments {
		for line := range strings.SplitSeq(c, "\n") {
			line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "#"))
			if line == "" || strings.HasPrefix(line, "Code generated") {
				continue
			}
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, " ")
}
