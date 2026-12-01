package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/marcuoli/go-htmx-ui/web"
	versioning "github.com/marcuoli/go-versioning"
)

func runAssets(ctx context.Context, args []string, stdout, stderr io.Writer) (err error) {
	flags := flag.NewFlagSet("go-htmx-ui assets", flag.ContinueOnError)
	flags.SetOutput(stderr)
	output := flags.String("output", "", "new absolute compiled-asset ZIP path")
	verify := flags.String("verify", "", "inspect an absolute compiled-asset ZIP path")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 || (*output == "") == (*verify == "") {
		return errors.New("choose exactly one of assets --output ABSOLUTE_ZIP or --verify ABSOLUTE_ZIP")
	}
	path := *output
	if path == "" {
		path = *verify
	}
	if !filepath.IsAbs(path) {
		return errors.New("asset bundle path must be absolute")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if *verify != "" {
		if err := verifyBundleFile(path); err != nil {
			return err
		}
		_, err := fmt.Fprintln(stdout, "Verified compiled asset bundle:", path)
		return err
	}
	info, err := versioning.CurrentBuild()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// Never replace a completed artifact. A failed write/inspection removes only
	// the new file created by this invocation, preserving existing output bytes.
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	complete := false
	defer func() {
		if !complete {
			_ = file.Close()
			if removeErr := os.Remove(path); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
				err = errors.Join(err, fmt.Errorf("remove incomplete bundle %s: %w", path, removeErr))
			}
		}
	}()
	if err := errors.Join(web.WriteAssetBundle(file), file.Close()); err != nil {
		return err
	}
	if err := verifyBundleFile(path); err != nil {
		return err
	}
	complete = true
	_, err = fmt.Fprintf(stdout, "Compiled asset bundle: %s\nVersion: %s; commit: %s; build time: %s; overall build: %d\n", path, info.Version, info.Commit, info.BuildTime, info.OverallBuildNumber)
	return err
}

func verifyBundleFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	return web.VerifyAssetBundle(file, info.Size())
}
