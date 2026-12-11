// Package fspath resolves a path as PHP's realpath() does.
package fspath

import (
	"os"
	"path/filepath"
)

// Resolve returns path as the system resolves it, links included, as an absolute path. A relative
// path is relative to the working directory.
//
// `..` counts after the links before it were resolved, as PHP's realpath() applies it, and not
// before: where `in` is a link to `actual/child`, `in/..` is `actual`. A component that doesn't
// exist makes the path fail, `missing/../lang` included. The path is made absolute without
// collapsing it first, because filepath.Abs and filepath.Join apply `..` before any link is read.
func Resolve(path string) (string, error) {
	if !filepath.IsAbs(path) {
		wd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		path = wd + string(filepath.Separator) + path
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	return filepath.Clean(resolved), nil
}
