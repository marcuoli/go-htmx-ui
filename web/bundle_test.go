package web

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"testing"
)

func TestAssetBundleRoundTripAndCompatibilityAlias(t *testing.T) {
	var first, second bytes.Buffer
	if err := WriteAssetBundle(&first); err != nil {
		t.Fatal(err)
	}
	if err := WriteAssetBundle(&second); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Fatal("asset bundle is not deterministic")
	}
	if err := VerifyAssetBundle(bytes.NewReader(first.Bytes()), int64(first.Len())); err != nil {
		t.Fatal(err)
	}
	appended := append(bytes.Clone(first.Bytes()), []byte("/* hidden original source */")...)
	if err := VerifyAssetBundle(bytes.NewReader(appended), int64(len(appended))); err == nil {
		t.Fatal("accepted trailing container payload")
	}
	reader, err := zip.NewReader(bytes.NewReader(first.Bytes()), int64(first.Len()))
	if err != nil {
		t.Fatal(err)
	}
	data := map[string][]byte{}
	for _, file := range reader.File {
		stream, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		data[file.Name], err = io.ReadAll(stream)
		_ = stream.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(data["htmx-ws.min.js"]) == 0 || len(data["asset-manifest.json"]) == 0 || !bytes.Equal(data["echarts-ui.js"], data["ui-htmx-charts.js"]) {
		t.Fatal("bundle lost a compiled asset, manifest or legacy alias")
	}
}

func TestAssetBundleInspectionRejectsChangedMissingAndUnexpectedPayloads(t *testing.T) {
	var original bytes.Buffer
	if err := WriteAssetBundle(&original); err != nil {
		t.Fatal(err)
	}
	reader, err := zip.NewReader(bytes.NewReader(original.Bytes()), int64(original.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for _, mutation := range []string{"changed", "missing", "source", "duplicate"} {
		t.Run(mutation, func(t *testing.T) {
			var altered bytes.Buffer
			writer := zip.NewWriter(&altered)
			for _, file := range reader.File {
				if mutation == "missing" && file.Name == "ui.css" {
					continue
				}
				input, err := file.Open()
				if err != nil {
					t.Fatal(err)
				}
				body, err := io.ReadAll(input)
				_ = input.Close()
				if err != nil {
					t.Fatal(err)
				}
				if mutation == "changed" && file.Name == "ui-runtime.js" {
					body = []byte("/* original source must never replace compiled runtime */")
				}
				output, err := writer.Create(file.Name)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := output.Write(body); err != nil {
					t.Fatal(err)
				}
			}
			if mutation == "source" || mutation == "duplicate" {
				name := "src/runtime.js"
				if mutation == "duplicate" {
					name = "ui.css"
				}
				if _, err := writer.Create(name); err != nil {
					t.Fatal(err)
				}
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			if err := VerifyAssetBundle(bytes.NewReader(altered.Bytes()), int64(altered.Len())); err == nil {
				t.Fatal("accepted altered distribution", mutation)
			}
		})
	}
}

type brokenBundleWriter struct{ err error }

func (w brokenBundleWriter) Write([]byte) (int, error) { return 0, w.err }

func TestAssetBundlePropagatesDestinationFailure(t *testing.T) {
	want := errors.New("destination failed")
	if err := WriteAssetBundle(brokenBundleWriter{want}); !errors.Is(err, want) {
		t.Fatal("lost destination error", err)
	}
}
