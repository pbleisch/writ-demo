// Package search finds text in the markdown files under a docs directory.
package search

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Result is a single line that matches a query.
type Result struct {
	Path string // file path, including the searched directory
	Line int    // line number, starting at 1
	Text string // the matching line, without its line ending
}

// Link returns the location of the match in "path:line" form.
func (r Result) Link() string {
	return fmt.Sprintf("%s:%d", r.Path, r.Line)
}

// Search returns every line containing query in the .md files under dir,
// including subdirectories. Matching ignores case. Results are ordered by
// the directory walk (lexical), then by line number. A line appears once,
// even if it contains the query several times. An empty query matches nothing.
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
		// Skip directories, symlinks and other non-regular files.
		if !d.Type().IsRegular() || filepath.Ext(path) != ".md" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		line := 0
		for text := range strings.Lines(string(data)) {
			line++
			text = strings.TrimRight(text, "\r\n")
			if strings.Contains(strings.ToLower(text), needle) {
				results = append(results, Result{Path: path, Line: line, Text: text})
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("search %s: %w", dir, err)
	}
	return results, nil
}
