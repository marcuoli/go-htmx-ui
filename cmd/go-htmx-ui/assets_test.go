package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAssetsCommandPackagesVerifiesAndNeverOverwrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "assets.zip")
	var output bytes.Buffer
	if err := run(context.Background(), []string{"assets", "--output", path}, &output, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), path) {
		t.Fatal("output omits absolute artifact path", output.String())
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), []string{"assets", "--verify", path}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), []string{"assets", "--output", path}, io.Discard, io.Discard); err == nil {
		t.Fatal("overwrote completed artifact")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("existing artifact changed", err)
	}
	for _, args := range [][]string{{"assets"}, {"assets", "--output", "relative.zip"}, {"assets", "--output", path, "--verify", path}} {
		if err := run(context.Background(), args, io.Discard, io.Discard); err == nil {
			t.Fatal("accepted invalid artifact destination", args)
		}
	}
}
