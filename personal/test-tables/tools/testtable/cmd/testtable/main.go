// Command testtable renders YAML files of table-driven test cases as an
// HTML page of tables.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bilus/skills/personal/test-tables/tools/testtable"
)

func main() {
	out := flag.String("o", "", "write the page to this file; the default is standard output")
	touched := flag.Bool("changed", false, "show only the cases added or changed since -since")
	since := flag.String("since", "HEAD", "the git revision that -changed and the badges compare with")
	nameKey := flag.String("name", "", "the key that names a case; the default is the first of name, description, title, case")
	title := flag.String("title", "", "the page's title; the default names the files")
	open := flag.Bool("open", false, "open the written page in the default browser")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: testtable [flags] FILE_OR_DIR...")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(flag.Args(), *out, *touched, *since, *nameKey, *title, *open); err != nil {
		fmt.Fprintln(os.Stderr, "testtable:", err)
		os.Exit(1)
	}
}

// run reads the files, compares them with the revision and writes the page.
func run(args []string, out string, touched bool, since, nameKey, title string, open bool) error {
	paths, explicit, err := expand(args)
	if err != nil {
		return err
	}
	var files []testtable.File
	for _, p := range paths {
		f, err := read(p, nameKey, since)
		if errors.Is(err, testtable.ErrNotCases) && !explicit[p] {
			continue
		}
		if err != nil {
			return err
		}
		if touched {
			f = testtable.Touched(f)
			if len(f.Cases) == 0 && len(f.Removed) == 0 {
				continue
			}
		}
		files = append(files, f)
	}
	if len(files) == 0 {
		return errors.New("no file of test cases to show")
	}
	if title == "" {
		title = defaultTitle(files, touched)
	}
	var page bytes.Buffer
	if err := testtable.Render(&page, title, files); err != nil {
		return err
	}
	if out == "" {
		_, err := os.Stdout.Write(page.Bytes())
		return err //nolint:wrapcheck // A failed write to standard output needs no context.
	}
	if err := os.WriteFile(out, page.Bytes(), 0o600); err != nil {
		return err //nolint:wrapcheck // The error names the path.
	}
	if open {
		return exec.Command("open", out).Run() //nolint:wrapcheck,gosec // The user names the page.
	}
	return nil
}

// read parses a file and marks its cases against the file at the revision.
func read(path, nameKey, since string) (testtable.File, error) {
	src, err := os.ReadFile(path) //nolint:gosec // The user names the files.
	if err != nil {
		return testtable.File{}, err //nolint:wrapcheck // The error names the path.
	}
	f, err := testtable.Parse(path, src, nameKey)
	if err != nil {
		return testtable.File{}, err //nolint:wrapcheck // Parse names the path.
	}
	old, ok := atRevision(path, since)
	if !ok {
		return testtable.AllAdded(f), nil
	}
	older, err := testtable.Parse(path, old, f.NameKey)
	if err != nil {
		return testtable.AllAdded(f), nil //nolint:nilerr // An older version that does not parse counts as absent.
	}
	return testtable.Compare(f, older), nil
}

// atRevision returns the file's text at the git revision, or false when
// git does not hold it there.
func atRevision(path, rev string) ([]byte, bool) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, false
	}
	cmd := exec.Command("git", "-C", filepath.Dir(abs), "show", rev+":./"+filepath.Base(abs)) //nolint:gosec // The user names the revision.
	out, err := cmd.Output()
	if err != nil {
		return nil, false
	}
	return out, true
}

// expand returns the YAML files of the arguments, a directory standing
// for the files below it, and marks the files that an argument names.
func expand(args []string) ([]string, map[string]bool, error) {
	var paths []string
	explicit := map[string]bool{}
	for _, a := range args {
		info, err := os.Stat(a)
		if err != nil {
			return nil, nil, err //nolint:wrapcheck // The error names the path.
		}
		if !info.IsDir() {
			paths = append(paths, a)
			explicit[a] = true
			continue
		}
		err = filepath.WalkDir(a, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			name := d.Name()
			if d.IsDir() && p != a && (strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor") {
				return filepath.SkipDir
			}
			if !d.IsDir() && (strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml")) {
				paths = append(paths, p)
			}
			return nil
		})
		if err != nil {
			return nil, nil, fmt.Errorf("walk %s: %w", a, err)
		}
	}
	slices.Sort(paths)
	return slices.Compact(paths), explicit, nil
}

// defaultTitle names one file by its path and several by their count.
func defaultTitle(files []testtable.File, touched bool) string {
	what := "Test cases"
	if touched {
		what = "Added and changed test cases"
	}
	if len(files) == 1 {
		return what + ": " + files[0].Path
	}
	return fmt.Sprintf("%s: %d files", what, len(files))
}
