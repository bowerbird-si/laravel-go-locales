package locales

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/bowerbird-si/laravel-go-locales/internal/fspath"
)

// discovered returns the names the language directory gives its entries, in the order PHP's
// glob() reads them: the entries directly in the directory by name, then the *.json files one
// level below its vendor directory.
//
// An entry whose name starts with a dot is skipped, as glob() skips it, and so is one whose name
// can't be a locale: it isn't resolved. The vendor directory and every entry are used only where
// they lead inside the boundary, and a directory is read through the path the system resolved it
// to, never through a link. PHP throws a SourcePathException for an entry that leads out of the
// project root, a link included, because its filesystem helper writes there too; the port leaves
// it out and never follows it. A directory that can't be read has no entries.
func (s *Service) discovered() []string {
	lang, boundary := s.directories()
	if lang == "" {
		return nil
	}
	var names []string
	for _, entry := range entries(lang, boundary, s.counts) {
		names = append(names, stem(entry.name))
	}
	// PHP checks the vendor directory as it checks an entry before it looks inside.
	if vendor, ok := resolved(filepath.Join(lang, "vendor"), boundary); ok {
		for _, pkg := range entries(vendor, boundary, nil) {
			for _, file := range entries(pkg.target, boundary, s.jsonFile) {
				names = append(names, stem(file.name))
			}
		}
	}
	return names
}

// counts says whether an entry of the language directory can give an installed locale: the value
// its name stands for, without its last extension, is published by code or by alias, as
// installed() keeps it. The value is a code an alias is configured for, where the name is an
// alias of an alias.
func (s *Service) counts(name string) bool {
	name = stem(name)
	return s.publishes(s.format(name, false)) || s.publishes(s.format(name, true))
}

// jsonFile says whether a file of a vendor package can give a locale: its name ends in .json
// and counts.
func (s *Service) jsonFile(name string) bool {
	return strings.HasSuffix(name, ".json") && s.counts(name)
}

// directories is the language directory as the system resolves it, and the directory it and its
// entries may lead to: the project root when there is one, and the language directory itself
// otherwise, so that an application can keep its translations anywhere.
//
// Both are empty when the service reads no directory: the language path is empty, it doesn't
// resolve (a missing directory, a file, or a `..` that follows a missing component), or it leads
// out of the project root. PHP throws a SourcePathException for a path that leaves the project
// and for a file, and gives no entries for a missing directory; the port finds nothing installed
// for each.
func (s *Service) directories() (lang, boundary string) {
	if s.app.LangPath == "" {
		return "", ""
	}
	var err error
	if lang, err = fspath.Resolve(s.app.LangPath); err != nil {
		return "", ""
	}
	if s.app.ProjectRoot == "" {
		return lang, lang
	}
	root, err := fspath.Resolve(s.app.ProjectRoot)
	if err != nil || !within(root, lang) {
		return "", ""
	}
	return lang, root
}

// entry is one entry of a directory: its name, and the path it leads to once the system has
// resolved its links.
type entry struct {
	name   string
	target string
}

// entries lists the entries of a directory, by name, whose name doesn't start with a dot, that
// keep accepts and that lead inside boundary. keep is nil for a directory whose entries are all
// wanted. A name that can't give a locale isn't resolved, and a directory that can't be read has
// no entries.
func entries(directory, boundary string, keep func(name string) bool) []entry {
	dir, err := readDir(directory)
	if err != nil {
		return nil
	}
	var entries []entry
	for _, dir := range dir {
		if strings.HasPrefix(dir.Name(), ".") || keep != nil && !keep(dir.Name()) {
			continue
		}
		if target, ok := resolved(filepath.Join(directory, dir.Name()), boundary); ok {
			entries = append(entries, entry{name: dir.Name(), target: target})
		}
	}
	return entries
}

// readDir lists a directory. The tests count the directories the service reads.
var readDir = os.ReadDir

// resolved is the path as the system resolves it, links included, when it leads inside boundary.
func resolved(path, boundary string) (string, bool) {
	target, err := fspath.Resolve(path)
	if err != nil || !within(boundary, target) {
		return "", false
	}
	return target, true
}

// within says whether path is root or lies below it. Both are resolved paths.
func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false // another volume
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// stem is a name without its last extension. PHP: pathinfo($path, PATHINFO_FILENAME), where
// en.json is en, en.json.bak is en.json and .hidden is empty.
func stem(name string) string {
	if dot := strings.LastIndexByte(name, '.'); dot >= 0 {
		return name[:dot]
	}
	return name
}
