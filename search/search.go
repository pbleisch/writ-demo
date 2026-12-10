// Package search finds text in the markdown files under a docs directory.
package search

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Result is a single match, pointing at its source line.
type Result struct {
	Path string // file path, including the docs directory prefix
	Line int    // 1-based line number
	Text string // the matching line
}

// Link returns the result as "path:line", which links to the source line.
func (r Result) Link() string {
	return r.Path + ":" + strconv.Itoa(r.Line)
}

// Search walks dir for .md files and returns every line that contains
// query, ignoring case. An empty query matches nothing.
func Search(dir, query string) ([]Result, error) {
	if query == "" {
		return nil, nil
	}
	needle := strings.ToLower(query)
	var results []Result
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".md" {
			return nil
		}
		found, err := searchFile(path, needle)
		results = append(results, found...)
		return err
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}

// searchFile returns the lines of one file that contain needle, which
// must already be lower case.
func searchFile(path, needle string) ([]Result, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var results []Result
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for n := 1; sc.Scan(); n++ {
		if strings.Contains(strings.ToLower(sc.Text()), needle) {
			results = append(results, Result{Path: path, Line: n, Text: sc.Text()})
		}
	}
	return results, sc.Err()
}
