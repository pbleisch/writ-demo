// Package search finds text in the markdown files under a docs directory.
package search

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Result is one line that matches a query.
type Result struct {
	Path string // file path, including the searched directory
	Line int    // line number, starting at 1
	Text string // the matching line, without its line ending
}

// Link returns the source location of the result as "path:line".
func (r Result) Link() string {
	return fmt.Sprintf("%s:%d", r.Path, r.Line)
}

// Search returns every line containing query in the .md files under dir,
// including subdirectories. Matching ignores case. A line is reported once,
// however often it matches. Results are in lexical path order, then line
// order. An empty query matches nothing.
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
		if !d.Type().IsRegular() || !strings.EqualFold(filepath.Ext(path), ".md") {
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
			if strings.Contains(strings.ToLower(text), query) {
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
