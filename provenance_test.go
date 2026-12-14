package locales_test

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"

	"github.com/bowerbird-si/laravel-go-locales"
	"github.com/bowerbird-si/laravel-go-locales/attributes"
	"github.com/bowerbird-si/laravel-go-locales/httpstatuses"
	"github.com/bowerbird-si/laravel-go-locales/internal/fixtures"
)

// The bundle in the binary is the one internal/gen recorded: the embedded record is the file on
// disk, the hashes and the counts in it are the bundle's, and the packages it names are the ones
// the PHP fixtures were generated with.
func TestTheBundleIsWhatItsRecordSays(t *testing.T) {
	record, err := os.ReadFile("data/PROVENANCE.json")
	if err != nil {
		t.Fatal(err)
	}
	if embedded := locales.Provenance(); embedded != string(record) {
		t.Error("Provenance() differs from data/PROVENANCE.json: the module was built with another record")
	}
	var doc struct {
		Source struct {
			Package string            `json:"package"`
			Version string            `json:"version"`
			Commit  string            `json:"commit"`
			License string            `json:"license"`
			Files   map[string]string `json:"files"`
		} `json:"source"`
		Enum struct {
			Package string `json:"package"`
			Version string `json:"version"`
			Commit  string `json:"commit"`
			License string `json:"license"`
		} `json:"enum"`
		Bundle struct {
			Path           string `json:"path"`
			SHA256         string `json:"sha256"`
			TextSHA256     string `json:"text_sha256"`
			Bytes          int    `json:"bytes"`
			DisplayLocales int    `json:"display_locales"`
			Rows           int    `json:"rows"`
		} `json:"bundle"`
	}
	if err := json.Unmarshal(record, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Bundle.Path != "data/native-names.json.gz" {
		t.Fatalf("the record names the bundle %q", doc.Bundle.Path)
	}
	compressed, err := os.ReadFile(doc.Bundle.Path)
	if err != nil {
		t.Fatal(err)
	}
	if sum := sha256.Sum256(compressed); hex.EncodeToString(sum[:]) != doc.Bundle.SHA256 {
		t.Error("the bundle on disk isn't the one the record hashed: regenerate both with internal/gen")
	}
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		t.Fatal(err)
	}
	text := &bytes.Buffer{}
	if _, err := text.ReadFrom(reader); err != nil {
		t.Fatal(err)
	}
	if sum := sha256.Sum256(text.Bytes()); hex.EncodeToString(sum[:]) != doc.Bundle.TextSHA256 || text.Len() != doc.Bundle.Bytes {
		t.Error("the bundle's text isn't the one the record hashed")
	}
	var bundle map[string][][]string
	if err := json.Unmarshal(text.Bytes(), &bundle); err != nil {
		t.Fatal(err)
	}
	rows := 0
	for _, pairs := range bundle {
		rows += len(pairs)
	}
	if len(bundle) != doc.Bundle.DisplayLocales || len(bundle) != len(doc.Source.Files) {
		t.Errorf("the bundle holds %d display locales, the record %d and %d files", len(bundle), doc.Bundle.DisplayLocales, len(doc.Source.Files))
	}
	if rows != doc.Bundle.Rows {
		t.Errorf("the bundle holds %d names, the record says %d", rows, doc.Bundle.Rows)
	}

	// The packages the bundle comes from are the ones the fixtures were generated with.
	manifest := fixtures.Object(fixtures.Decode(t, fixtures.Read(t, fixturesDir, "manifest.json"), "manifest.json"))
	packages := fixtures.Object(manifest["packages"])
	commits := fixtures.Object(manifest["upstream_commits"])
	if doc.Source.License != "MIT" || doc.Enum.License != "MIT" {
		t.Errorf("the record says %s and %s; both packages are MIT", doc.Source.License, doc.Enum.License)
	}
	if packages[doc.Source.Package] != doc.Source.Version || commits[doc.Source.Package] != doc.Source.Commit {
		t.Errorf("the names come from %s %s at %s; the fixtures were generated with %v at %v",
			doc.Source.Package, doc.Source.Version, doc.Source.Commit, packages[doc.Source.Package], commits[doc.Source.Package])
	}
	if packages[doc.Enum.Package] != doc.Enum.Version || commits[doc.Enum.Package] != doc.Enum.Commit {
		t.Errorf("the Locale table comes from %s %s at %s; the fixtures were generated with %v at %v",
			doc.Enum.Package, doc.Enum.Version, doc.Enum.Commit, packages[doc.Enum.Package], commits[doc.Enum.Package])
	}
	if natives := len(bundle[locales.NativeDisplay]); len(locales.Values()) != natives {
		t.Errorf("the Locale table has %d locales and the bundle's native file has %d", len(locales.Values()), natives)
	}

	// Verify the httpstatuses and attributes bundles also match manifest.json.
	for name, rawProv := range map[string]string{
		"httpstatuses": httpstatuses.Provenance(),
		"attributes":   attributes.Provenance(),
	} {
		var prov struct {
			Sources []struct {
				Package string `json:"package"`
				Version string `json:"version"`
				Commit  string `json:"commit"`
				License string `json:"license"`
			} `json:"sources"`
		}
		if err := json.Unmarshal([]byte(rawProv), &prov); err != nil {
			t.Fatalf("%s provenance: %v", name, err)
		}
		for _, src := range prov.Sources {
			if src.License != "MIT" {
				t.Errorf("%s source %s says license %q, want MIT", name, src.Package, src.License)
			}
			if packages[src.Package] != src.Version || commits[src.Package] != src.Commit {
				t.Errorf("%s comes from %s %s at %s; manifest.json has %v at %v",
					name, src.Package, src.Version, src.Commit, packages[src.Package], commits[src.Package])
			}
		}
	}
}
