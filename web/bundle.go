package web

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
)

// WriteAssetBundle writes a deterministic ZIP containing only the reviewed
// compiled assets, notices, provenance and legacy URL aliases. Authored inputs,
// templates and source maps are outside the embedded filesystem and package.
// Release identity belongs to the caller's artifact/build transaction.
func WriteAssetBundle(destination io.Writer) error {
	files, err := bundleFiles()
	if err != nil {
		return err
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	writer := zip.NewWriter(destination)
	for _, name := range names {
		header := &zip.FileHeader{Name: name, Method: zip.Deflate}
		header.SetMode(0o644)
		file, err := writer.CreateHeader(header)
		if err == nil {
			_, err = file.Write(files[name])
		}
		if err != nil {
			return errors.Join(fmt.Errorf("package asset %s: %w", name, err), writer.Close())
		}
	}
	return writer.Close()
}

// VerifyAssetBundle inspects every ZIP entry against this module's exact
// reviewed embedded bytes. Missing, changed, duplicate, nested or extra payloads
// are rejected, including a rewritten manifest or hidden container payload.
// Only the canonical format emitted by WriteAssetBundle is accepted. Verify
// after packaging and downloading; a filename alone is not source-free proof.
func VerifyAssetBundle(source io.ReaderAt, size int64) error {
	expected, err := bundleFiles()
	if err != nil {
		return err
	}
	var canonical bytes.Buffer
	if err := WriteAssetBundle(&canonical); err != nil {
		return err
	}
	if size != int64(canonical.Len()) {
		return errors.New("asset bundle size differs from the canonical package")
	}
	reader, err := zip.NewReader(source, size)
	if err != nil {
		return err
	}
	if len(reader.File) != len(expected) {
		return errors.New("asset bundle inventory differs from the reviewed manifest")
	}
	seen := make(map[string]bool, len(expected))
	for _, file := range reader.File {
		want, ok := expected[file.Name]
		if !ok || seen[file.Name] || file.UncompressedSize64 != uint64(len(want)) {
			return fmt.Errorf("unexpected, duplicate or resized asset %q", file.Name)
		}
		seen[file.Name] = true
		input, err := file.Open()
		if err != nil {
			return err
		}
		body, readErr := io.ReadAll(io.LimitReader(input, int64(len(want))+1))
		err = errors.Join(readErr, input.Close())
		if err != nil {
			return err
		}
		if !bytes.Equal(body, want) {
			return fmt.Errorf("asset %s differs from the reviewed compiled bytes", file.Name)
		}
	}
	container, err := io.ReadAll(io.NewSectionReader(source, 0, size))
	if err != nil {
		return err
	}
	if !bytes.Equal(container, canonical.Bytes()) {
		return errors.New("asset bundle container differs from the canonical package")
	}
	return nil
}

func bundleFiles() (map[string][]byte, error) {
	assets := Assets()
	data, err := fs.ReadFile(assets, "asset-manifest.json")
	if err != nil {
		return nil, err
	}
	var manifest struct {
		SchemaVersion int `json:"schemaVersion"`
		Files         []struct {
			Name   string `json:"name"`
			Kind   string `json:"kind"`
			SHA256 string `json:"sha256"`
			Size   int    `json:"size"`
		} `json:"files"`
		Aliases map[string]string `json:"aliases"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&manifest); err != nil {
		return nil, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, errors.New("trailing data in compiled asset manifest")
	}
	if manifest.SchemaVersion != 1 || len(manifest.Files) == 0 {
		return nil, errors.New("unsupported compiled asset manifest")
	}
	files := map[string][]byte{"asset-manifest.json": data}
	for _, asset := range manifest.Files {
		if !fs.ValidPath(asset.Name) || strings.ContainsAny(asset.Name, "/\\") || files[asset.Name] != nil {
			return nil, fmt.Errorf("invalid or duplicate asset %q", asset.Name)
		}
		valid := false
		switch asset.Kind {
		case "compiled-javascript":
			valid = strings.HasSuffix(asset.Name, ".js")
		case "compiled-css":
			valid = asset.Name == "ui.css"
		case "notice":
			valid = strings.HasSuffix(asset.Name, ".txt")
		case "provenance":
			valid = strings.HasSuffix(asset.Name, ".provenance.json")
		}
		if !valid {
			return nil, fmt.Errorf("unapproved distribution asset %s", asset.Name)
		}
		body, err := fs.ReadFile(assets, asset.Name)
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(body)
		if len(body) != asset.Size || hex.EncodeToString(sum[:]) != asset.SHA256 {
			return nil, fmt.Errorf("asset %s differs from its reviewed manifest", asset.Name)
		}
		if bytes.Contains(body, []byte("sourceMappingURL")) || bytes.Contains(body, []byte(`"sourcesContent"`)) {
			return nil, fmt.Errorf("source map in asset %s", asset.Name)
		}
		files[asset.Name] = body
	}
	entries, err := fs.ReadDir(assets, ".")
	if err != nil {
		return nil, err
	}
	if len(entries) != len(files) {
		return nil, errors.New("embedded asset inventory differs from reviewed manifest")
	}
	for _, entry := range entries {
		if entry.IsDir() || files[entry.Name()] == nil {
			return nil, fmt.Errorf("unreviewed embedded asset %s", entry.Name())
		}
	}
	for alias, target := range manifest.Aliases {
		if !fs.ValidPath(alias) || strings.ContainsAny(alias, "/\\") || !strings.HasSuffix(alias, ".js") || files[alias] != nil || files[target] == nil || !strings.HasSuffix(target, ".js") {
			return nil, fmt.Errorf("invalid compiled asset alias %q", alias)
		}
		files[alias] = files[target]
	}
	return files, nil
}
