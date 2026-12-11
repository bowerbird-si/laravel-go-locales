package locales

import (
	"os"
	"path/filepath"
	"strings"
)

// discovered returns the names the language directory gives its entries, in the order PHP's
// glob() reads them: the entries directly in the directory by name, then the *.json files one
// level below its vendor directory.
//
// An entry whose name starts with a dot is skipped, as glob() skips it. An entry that leads out
// of the project root, a link included, is left out and never followed: PHP throws a
// SourcePathException for it, because its filesystem helper writes there too. A directory that
// can't be read has no entries.
func (s *Service) discovered() []string {
	lang, boundary := s.directories()
	if lang == "" {
		return nil
	}
	var names []string
	for _, path := range entries(lang, boundary) {
		names = append(names, stem(path))
	}
	for _, pkg := range entries(filepath.Join(lang, "vendor"), boundary) {
		for _, path := range entries(pkg, boundary) {
			if strings.HasSuffix(path, ".json") {
				names = append(names, stem(path))
			}
		}
	}
	return names
}

// directories is the language directory as the system resolves it, and the directory its entries
// may lead to: the project root when the language directory is inside it, and the language
// directory itself otherwise. Both are empty when the language directory doesn't resolve.
func (s *Service) directories() (lang, boundary string) {
	var err error
	if lang, err = resolve(s.app.LangPath); err != nil {
		return "", ""
	}
	boundary = lang
	if s.app.ProjectRoot == "" {
		return lang, boundary
	}
	if root, err := resolve(s.app.ProjectRoot); err == nil && within(root, lang) {
		boundary = root
	}
	return lang, boundary
}

// entries lists the paths of a directory whose names don't start with a dot and that resolve
// inside boundary, by name. A directory that can't be read has none.
func entries(directory, boundary string) []string {
	dir, err := os.ReadDir(directory)
	if err != nil {
		return nil
	}
	var paths []string
	for _, entry := range dir {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		path := filepath.Join(directory, entry.Name())
		if target, err := resolve(path); err == nil && within(boundary, target) {
			paths = append(paths, path)
		}
	}
	return paths
}

// resolve is a path as the system resolves it, links included.
func resolve(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(absolute)
}

// within says whether path is root or lies below it.
func within(root, path string) bool {
	return path == root || strings.HasPrefix(path, root+string(filepath.Separator))
}

// stem is a path's name without its last extension. PHP: pathinfo($path, PATHINFO_FILENAME), where
// en.json is en, en.json.bak is en.json and .hidden is empty.
func stem(path string) string {
	name := filepath.Base(path)
	if dot := strings.LastIndexByte(name, '.'); dot >= 0 {
		return name[:dot]
	}
	return name
}
