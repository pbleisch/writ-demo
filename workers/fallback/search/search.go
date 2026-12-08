// Package search finds text in the docs corpus.
package search

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Match is one line of a doc that contains the query.
type Match struct {
	Path string // the file, relative to the docs root
	Line int    // the line number, counted from 1
	Text string // the line itself
}

// Search returns every line of the markdown files under root that contains
// query, ignoring case, in file order. Path and Line link each match to its
// source line.
func Search(root, query string) ([]Match, error) {
	q := strings.ToLower(query)
	var matches []Match
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".md" {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		lines := bufio.NewScanner(f)
		for n := 1; lines.Scan(); n++ {
			if strings.Contains(strings.ToLower(lines.Text()), q) {
				matches = append(matches, Match{Path: rel, Line: n, Text: lines.Text()})
			}
		}
		return lines.Err()
	})
	return matches, err
}
