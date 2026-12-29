package main

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"io"
	"strings"
	"testing"

	versioning "github.com/marcuoli/go-versioning"
)

func TestVersionCommandUsesSharedMetadata(t *testing.T) {
	var output bytes.Buffer
	if err := run(context.Background(), []string{"version", "--json"}, &output, io.Discard); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(output.String(), "\n") || bytes.Count(output.Bytes(), []byte("\n")) != 1 {
		t.Fatalf("expected one JSON line, got %q", output.String())
	}
	var got versioning.Info
	if err := json.Unmarshal(output.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want, err := versioning.CurrentBuild()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(output.String(), `"overall_build_number"`) != (want.OverallBuildNumber != 0) {
		t.Fatal(output.String())
	}
	if got != want {
		t.Fatalf("metadata = %+v, want %+v", got, want)
	}
	output.Reset()
	if err := run(context.Background(), []string{"version"}, &output, io.Discard); err != nil {
		t.Fatal(err)
	}
	if output.String() != want.Version+"\n" {
		t.Fatalf("version = %q", output.String())
	}
	if err := run(context.Background(), []string{"version", "--bad"}, io.Discard, io.Discard); err == nil {
		t.Fatal("accepted invalid version flag")
	}
}

func TestCSSCommandRejectsInvalidFlagsBeforeWork(t *testing.T) {
	for _, args := range [][]string{nil, {"bad"}, {"css", "--unknown"}, {"css", "--timeout=0"}, {"css", "unexpected"}} {
		if err := run(context.Background(), args, io.Discard, io.Discard); err == nil {
			t.Fatalf("accepted invalid args: %v", args)
		}
	}
	if err := run(context.Background(), []string{"css", "--help"}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), []string{"css"}, io.Discard, io.Discard); err == nil || !strings.Contains(err.Error(), "input") {
		t.Fatal(err)
	}
}
