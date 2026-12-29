package web

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"go/build"
	"io/fs"
	"strings"
	"testing"
)

func TestEmbeddedInventoryContainsOnlyManifestedCompiledAssets(t *testing.T) {
	pkg, err := build.Default.ImportDir(".", build.IgnoreVendor)
	if err != nil {
		t.Fatal(err)
	}
	for _, pattern := range pkg.EmbedPatterns {
		if strings.ContainsAny(pattern, "*?[") {
			t.Fatalf("asset embed must enumerate reviewed files: %s", pattern)
		}
	}
	data, err := fs.ReadFile(Assets(), "asset-manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest assetManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	entries, err := fs.ReadDir(Assets(), ".")
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.Files) == 0 || len(entries) != len(manifest.Files)+1 {
		t.Fatal("embedded files differ from explicit manifest", len(entries), len(manifest.Files))
	}
	seen := map[string]bool{}
	for _, file := range manifest.Files {
		if !fs.ValidPath(file.Name) || strings.Contains(file.Name, "/") || seen[file.Name] {
			t.Fatal("invalid or duplicate asset", file.Name)
		}
		seen[file.Name] = true
		switch file.Kind {
		case "compiled-javascript", "compiled-css", "notice", "provenance":
		default:
			t.Fatal("unapproved asset classification", file.Name, file.Kind)
		}
		body, err := fs.ReadFile(Assets(), file.Name)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(body)
		if len(body) != file.Size || hex.EncodeToString(sum[:]) != file.SHA256 {
			t.Fatal("embedded bytes differ from reviewed asset", file.Name)
		}
		if strings.HasSuffix(file.Name, ".map") || strings.Contains(string(body), "sourceMappingURL=data:") || strings.Contains(string(body), `"sourcesContent"`) {
			t.Fatal("embedded source map", file.Name)
		}
	}
}

func TestBundleRejectsAmbiguousManifest(t *testing.T) {
	data, err := fs.ReadFile(Assets(), "asset-manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	for name, prefix := range map[string]string{
		"unknown":       `"extra":0,`,
		"case":          `"SchemaVersion":1,`,
		"duplicate":     `"schemaVersion":1,`,
		"invalid UTF-8": "\"\xff\":0,",
	} {
		t.Run(name, func(t *testing.T) {
			invalid := strings.Replace(string(data), "{", "{"+prefix, 1)
			if _, err := parseBundleFiles(Assets(), []byte(invalid)); err == nil {
				t.Fatal("accepted ambiguous manifest")
			}
		})
	}
	if _, err := parseBundleFiles(Assets(), append(data, '{', '}')); err == nil {
		t.Fatal("accepted trailing object")
	}
}
