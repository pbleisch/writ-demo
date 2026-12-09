// Package search finds text in the markdown files of a docs directory.
package search

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Result is one line that matches a query.
type Result struct {
	Path string // file path, beginning with the directory given to Search
	Line int    // line number, starting at 1
	Text string // the matching line, without its line ending
}

// Link returns the source line of the result in "path:line" form.
func (r Result) Link() string {
	return fmt.Sprintf("%s:%d", r.Path, r.Line)
}

// Search returns every line containing query in the .md files under dir,
// including subdirectories. Matching ignores case. A line appears once even
// if it contains the query several times. Results are in file walk order,
// then line order. An empty query is an error.
//
// Files are read on each call, so results reflect their current contents.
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
		if !d.Type().IsRegular() || filepath.Ext(path) != ".md" {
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
