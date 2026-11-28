package testtable_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/bilus/skills/personal/test-tables/tools/testtable"
)

const cases = `# Values in attributes.

- name: a title
  state: |
    var at = 1
  body: <p title={ at }>x</p>
  kind: value
  want: <p title="1">x</p>
- name: a link
  body: <a href={ link }>x</a>
  kind: url
  error: "page.templ:6:12: undefined: link"
`

func TestParse_Columns(t *testing.T) {
	f := parse(t, cases, "")
	if f.NameKey != "name" || f.Summary != "Values in attributes." {
		t.Errorf("got the name key %q and the summary %q", f.NameKey, f.Summary)
	}
	got := make([]string, 0, len(f.Columns))
	for _, c := range f.Columns {
		got = append(got, describe(c))
	}
	want := "state, body, kind short, want expect, error short expect"
	if strings.Join(got, ", ") != want {
		t.Errorf("got the columns %q, want %q", strings.Join(got, ", "), want)
	}
	if len(f.Cases) != 2 || f.Cases[1].Name != "a link" || f.Cases[1].Line != 9 || f.Cases[1].Index != 2 {
		t.Errorf("got the cases %+v", f.Cases)
	}
}

func TestParse_NameKey(t *testing.T) {
	f := parse(t, "- description: a standard package\n  name: strconv\n", "")
	if f.NameKey != "description" || f.Cases[0].Name != "a standard package" {
		t.Errorf("got the name key %q and the name %q, want description", f.NameKey, f.Cases[0].Name)
	}
	if f = parse(t, "- description: a standard package\n  name: strconv\n", "name"); f.Cases[0].Name != "strconv" {
		t.Errorf("with the name key name, got the name %q", f.Cases[0].Name)
	}
}

func TestParse_NotCases(t *testing.T) {
	for _, src := range []string{"name: x\n", "- a\n- b\n"} {
		if _, err := testtable.Parse("x.yaml", []byte(src), ""); !errors.Is(err, testtable.ErrNotCases) {
			t.Errorf("%q: got %v, want ErrNotCases", src, err)
		}
	}
}

func TestCompare(t *testing.T) {
	older := parse(t, "- name: kept\n  want: 1\n- name: edited\n  want: 1\n- name: gone\n  want: 1\n", "")
	now := parse(t, "# a new comment\n- name: kept # a note\n  want: 1\n- name: edited\n  want: 2\n- name: new\n  want: 1\n", "")
	got := testtable.Compare(now, older)
	states := map[string]testtable.Status{}
	for _, c := range got.Cases {
		states[c.Name] = c.Status
	}
	if states["kept"] != testtable.Unchanged || states["edited"] != testtable.Changed || states["new"] != testtable.Added {
		t.Errorf("got the states %v", states)
	}
	if strings.Join(got.Removed, ",") != "gone" {
		t.Errorf("got the removed cases %v, want gone", got.Removed)
	}
	if touched := testtable.Touched(got); len(touched.Cases) != 2 || len(got.Cases) != 3 {
		t.Errorf("Touched kept %d cases of %d, want 2 of 3", len(touched.Cases), len(got.Cases))
	}
}

func TestRender(t *testing.T) {
	f := testtable.AllAdded(parse(t, cases, ""))
	var b bytes.Buffer
	if err := testtable.Render(&b, "Cases", []testtable.File{f}); err != nil {
		t.Fatal(err)
	}
	page := b.String()
	for _, want := range []string{"a title", "2 added", "undefined: link", "<th>Given</th>"} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
	if strings.Contains(page, `<p title={ at }>`) {
		t.Error("the page holds a case's markup unescaped")
	}
}

// parse reads the YAML text as a file of cases, or fails the test.
func parse(t *testing.T, src, nameKey string) testtable.File {
	t.Helper()
	f, err := testtable.Parse("cases.yaml", []byte(src), nameKey)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// describe names a column with its marks.
func describe(c testtable.Column) string {
	s := c.Key
	if c.Short {
		s += " short"
	}
	if c.Expect {
		s += " expect"
	}
	return s
}
