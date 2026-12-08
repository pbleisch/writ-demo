// Package search finds text in the markdown files of a docs directory.
package search

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Result is a line that matches a query.
type Result struct {
	Path string // file path, including the searched directory
	Line int    // line number, starting at 1
	Text string // the matching line, without its line ending
}

// Link returns a reference to the source line in the form "path#L12".
// The path uses forward slashes and is not URL-escaped.
func (r Result) Link() string {
	return fmt.Sprintf("%s#L%d", filepath.ToSlash(r.Path), r.Line)
}

// Search returns every line containing query in the ".md" files under dir,
// ignoring case. Results are ordered by file in lexical walk order, then by
// line. A line with several matches is returned once. An empty query matches
// nothing. Symbolic links are skipped. Any read error stops the search.
func Search(dir, query string) ([]Result, error) {
	if query == "" {
		return nil, nil
	}
	query = strings.ToLower(query)
	var results []Result
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() || filepath.Ext(path) != ".md" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		number := 0
		for line := range strings.Lines(string(data)) {
			number++
			line = strings.TrimRight(line, "\r\n")
			if strings.Contains(strings.ToLower(line), query) {
				results = append(results, Result{Path: path, Line: number, Text: line})
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("search %s: %w", dir, err)
	}
	return results, nil
}
