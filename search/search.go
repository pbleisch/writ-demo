// Package search finds text in the markdown files under a docs directory.
package search

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Result is a single match. Path and Line identify the source line.
type Result struct {
	Path string // file path, as walked from the docs directory
	Line int    // 1-based line number
	Text string // the matching line
}

// Link returns the result as "path:line", a reference to its source line.
func (r Result) Link() string {
	return r.Path + ":" + itoa(r.Line)
}

// Search walks dir for .md files and returns every line containing query
// (case-insensitive), in file and line order. An empty query matches nothing.
func Search(dir, query string) ([]Result, error) {
	if query == "" {
		return nil, nil
	}
	q := strings.ToLower(query)
	var results []Result
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".md" {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		for n := 1; sc.Scan(); n++ {
			if strings.Contains(strings.ToLower(sc.Text()), q) {
				results = append(results, Result{Path: path, Line: n, Text: sc.Text()})
			}
		}
		return sc.Err()
	})
	return results, err
}

// itoa formats a non-negative int without importing strconv.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}
