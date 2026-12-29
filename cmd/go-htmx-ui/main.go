// Command go-htmx-ui builds app CSS and JavaScript and packages reviewed compiled UI assets.
package main

import (
	"context"
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	versioning "github.com/marcuoli/go-versioning"
	"github.com/marcuoli/htmx-ui-assets/frontendbuild"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "go-htmx-ui:", err)
		os.Exit(1)
	}
}
func run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) > 0 && args[0] == "version" {
		info, err := versioning.CurrentBuild()
		if err != nil {
			return err
		}
		if len(args) == 2 && args[1] == "--json" {
			// go-versioning uses omitempty for the optional numeric build counter.
			return json.MarshalEncode(jsontext.NewEncoder(stdout), info, jsonv1.OmitEmptyWithLegacySemantics(true))
		}
		if len(args) != 1 {
			return errors.New("usage: go-htmx-ui version [--json]")
		}
		_, err = fmt.Fprintln(stdout, info.Version)
		return err
	}
	if len(args) > 0 && args[0] == "js" {
		return frontendbuild.RunJS(ctx, args[1:], stderr)
	}
	if len(args) > 0 && args[0] == "assets" {
		return runAssets(ctx, args[1:], stdout, stderr)
	}
	if len(args) == 0 || args[0] != "css" {
		return errors.New("usage: go-htmx-ui css --input FILE --output FILE --cache-dir ABSOLUTE_DIRECTORY [--source DIRECTORY] [--minify=false] [--musl]; js --input FILE --output FILE; version [--json]; or assets --output ABSOLUTE_ZIP / --verify ABSOLUTE_ZIP")
	}
	flags := flag.NewFlagSet("go-htmx-ui css", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var options frontendbuild.Options
	flags.StringVar(&options.Input, "input", "", "application stylesheet input")
	flags.StringVar(&options.Output, "output", "", "compiled stylesheet output")
	flags.StringVar(&options.CacheDir, "cache-dir", os.Getenv("GO_HTMX_UI_TAILWIND_CACHE"), "absolute managed tool cache (or GO_HTMX_UI_TAILWIND_CACHE)")
	flags.BoolVar(&options.Minify, "minify", true, "minify generated CSS")
	flags.BoolVar(&options.Musl, "musl", false, "select official Linux musl compiler")
	flags.Func("source", "additional source directory (repeatable)", func(value string) error { options.Sources = append(options.Sources, value); return nil })
	timeout := flags.Duration("timeout", 5*time.Minute, "overall download/compile deadline")
	if err := flags.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected positional argument")
	}
	if *timeout <= 0 {
		return errors.New("timeout must be positive")
	}
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()
	return frontendbuild.Compile(ctx, options, stdout, stderr)
}
