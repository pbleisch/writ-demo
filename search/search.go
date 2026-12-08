// Package search provides full-text search over the markdown files in a
// docs directory.
package search

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Result is a single line that matches a query.
type Result struct {
	Path string // file path, beginning with the searched directory
	Line int    // line number, starting at 1
	Text string // the matching line, without its line ending
}

// Link returns the source location of the result in path:line form.
func (r Result) Link() string {
	return fmt.Sprintf("%s:%d", r.Path, r.Line)
}

// Search returns every line containing query, ignoring case, in the .md files
// under dir and its subdirectories. Results are in lexical path order, then
// line order, with one result per matching line. It reads the files on each
// call and returns an error if query is empty or a file cannot be read.
func Search(dir, query string) ([]Result, error) {
	if query == "" {
		return nil, errors.New("search: empty query")
	}
	needle := strings.ToLower(query)
	var results []Result
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() || !strings.EqualFold(filepath.Ext(path), ".md") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		n := 0
		for line := range strings.Lines(string(data)) {
			n++
			line = strings.TrimRight(line, "\r\n")
			if strings.Contains(strings.ToLower(line), needle) {
				results = append(results, Result{Path: path, Line: n, Text: line})
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	return results, nil
}
