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

// Result is a single match. Path and Line identify the source line.
type Result struct {
	Path string // file path, including the docs directory
	Line int    // 1-based line number
	Text string // the matching line
}

// Link returns the result as "path:line", pointing at its source line.
func (r Result) Link() string {
	return r.Path + ":" + strconv.Itoa(r.Line)
}

// Search walks dir for .md files and returns every line that contains query,
// compared case-insensitively. An empty query matches nothing.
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
		found, err := searchFile(path, q)
		results = append(results, found...)
		return err
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}

// searchFile returns the lines of one file that contain the lowercase query q.
func searchFile(path, q string) ([]Result, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var results []Result
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		if line := sc.Text(); strings.Contains(strings.ToLower(line), q) {
			results = append(results, Result{Path: path, Line: n, Text: line})
		}
	}
	return results, sc.Err()
}
