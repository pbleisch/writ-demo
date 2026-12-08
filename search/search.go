// Package search finds text in the markdown files under a docs directory.
package search

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Match is one line that contains the query.
type Match struct {
	Path string // file path, including the searched directory
	Line int    // 1-based line number
	Text string // the matching line, without its line ending
}

// Link returns a reference to the source line in the form "path#L12",
// using forward slashes. The path is not URL-escaped.
func (m Match) Link() string {
	return fmt.Sprintf("%s#L%d", filepath.ToSlash(m.Path), m.Line)
}

// Search returns every line containing query in the .md files under dir,
// ignoring case. Matches are ordered by file (in directory walk order) and
// then by line, with one Match per line. An empty query matches nothing.
// Files are read on each call; no index is used.
func Search(dir, query string) ([]Match, error) {
	if query == "" {
		return nil, nil
	}
	needle := strings.ToLower(query)
	var matches []Match
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.EqualFold(filepath.Ext(path), ".md") {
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
				matches = append(matches, Match{Path: path, Line: n, Text: line})
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("search %s: %w", dir, err)
	}
	return matches, nil
}
