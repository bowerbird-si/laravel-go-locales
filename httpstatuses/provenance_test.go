package httpstatuses

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

func TestTheBundleIsWhatItsRecordSays(t *testing.T) {
	record, err := os.ReadFile("data/PROVENANCE.json")
	if err != nil {
		t.Fatal(err)
	}
	if Provenance() != string(record) {
		t.Error("embedded provenance differs from data/PROVENANCE.json")
	}
	var doc struct {
		Generator string `json:"generator"`
		Sources   []struct {
			Package string            `json:"package"`
			Version string            `json:"version"`
			Commit  string            `json:"commit"`
			License string            `json:"license"`
			URL     string            `json:"url"`
			Files   map[string]string `json:"files"`
		} `json:"sources"`
		Bundle struct {
			Path       string `json:"path"`
			SHA256     string `json:"sha256"`
			TextSHA256 string `json:"text_sha256"`
			Bytes      int    `json:"bytes"`
			Locales    int    `json:"locales"`
			Keys       int    `json:"keys"`
			Messages   int    `json:"messages"`
		} `json:"bundle"`
		Gzip struct {
			Level int `json:"level"`
			MTime int `json:"mtime"`
		} `json:"gzip"`
	}
	if err := json.Unmarshal(record, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Generator != "internal/gen" || doc.Bundle.Path != "httpstatuses/data/http-statuses.json.gz" ||
		doc.Gzip.Level != gzip.BestCompression || doc.Gzip.MTime != 0 {
		t.Fatalf("unexpected provenance metadata: %+v", doc.Bundle)
	}
	compressed, err := os.ReadFile("data/http-statuses.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(compressed, bundle) || digest(compressed) != doc.Bundle.SHA256 {
		t.Error("embedded or recorded bundle differs from the file on disk")
	}
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	text, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if !reader.ModTime.IsZero() || len(text) != doc.Bundle.Bytes || digest(text) != doc.Bundle.TextSHA256 {
		t.Error("uncompressed bundle or gzip timestamp differs from the record")
	}
	if len(Locales()) != doc.Bundle.Locales || len(Keys()) != doc.Bundle.Keys || len(MessageKeys()) != doc.Bundle.Messages {
		t.Errorf("bundle counts differ from the record: %+v", doc.Bundle)
	}
	want := []struct {
		pkg, commit string
		files       int
	}{
		{"laravel-lang/http-statuses", "db2dea20bca4f4d3038152f2df9d9b3ac3e6f0d1", 2},
		{"laravel-lang/library", "1181b800218b37985e338792c71405d5c741f4a6", 129},
	}
	if len(doc.Sources) != len(want) {
		t.Fatalf("got %d provenance sources, want %d", len(doc.Sources), len(want))
	}
	for i, src := range doc.Sources {
		if src.Package != want[i].pkg || src.Commit != want[i].commit || src.Version != "20.3.1" ||
			src.License != "MIT" || !strings.HasPrefix(src.URL, "https://github.com/Laravel-Lang/") || len(src.Files) != want[i].files {
			t.Errorf("unexpected provenance for %q", src.Package)
		}
		for file, hash := range src.Files {
			raw, err := hex.DecodeString(hash)
			if err != nil || len(raw) != sha256.Size {
				t.Errorf("invalid hash for %s", file)
			}
		}
	}
	for _, locale := range Locales() {
		if _, ok := doc.Sources[1].Files["locales/"+locale+"/default.json"]; !ok {
			t.Errorf("provenance lacks the dictionary for %s", locale)
		}
	}
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func compressedText(t *testing.T, data []byte) []byte {
	t.Helper()
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return compressed.Bytes()
}

func TestLoadRejectsCorruptBundles(t *testing.T) {
	for name, compressed := range map[string][]byte{
		"not gzip":       []byte("not gzip"),
		"truncated gzip": bundle[:len(bundle)-1],
		"too large":      compressedText(t, make([]byte, maxText+1)),
		"not JSON":       compressedText(t, []byte("not JSON")),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := loadTables(compressed); err == nil {
				t.Error("loaded a corrupt bundle")
			} else if name == "too large" && !strings.Contains(err.Error(), "larger than") {
				t.Errorf("size limit returned %v", err)
			}
		})
	}
	for name, edit := range map[string]func(*statusTables){
		"missing fallback":       func(t *statusTables) { delete(t.Locales, DefaultLocale) },
		"empty translation":      func(t *statusTables) { t.Locales["fr"][0] = "" },
		"short translation list": func(t *statusTables) { t.Locales["fr"] = t.Locales["fr"][:1] },
		"duplicate key":          func(t *statusTables) { t.Keys[1][0] = t.Keys[0][0] },
		"missing phrase":         func(t *statusTables) { t.Keys[0][1] = "unknown phrase" },
		"duplicate phrase":       func(t *statusTables) { t.MessageKeys[1] = t.MessageKeys[0] },
	} {
		t.Run(name, func(t *testing.T) {
			data, err := loadTables(bundle)
			if err != nil {
				t.Fatal(err)
			}
			edit(data)
			text, err := json.Marshal(data)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := loadTables(compressedText(t, text)); err == nil {
				t.Error("loaded a malformed bundle")
			}
		})
	}
}
