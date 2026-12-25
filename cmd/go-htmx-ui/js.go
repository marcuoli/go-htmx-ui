package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

func runJS(ctx context.Context, args []string, stderr io.Writer) error {
	flags := flag.NewFlagSet("go-htmx-ui js", flag.ContinueOnError)
	flags.SetOutput(stderr)
	input := flags.String("input", "", "standalone browser JavaScript file")
	output := flags.String("output", "", "compiled JavaScript file")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *input == "" || *output == "" || flags.NArg() != 0 {
		return errors.New("usage: go-htmx-ui js --input FILE --output FILE")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	info, err := os.Stat(*input)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("expected a regular input file")
	}
	if dst, err := os.Lstat(*output); err == nil {
		if !dst.Mode().IsRegular() || os.SameFile(info, dst) || dst.Mode().Perm()&0222 == 0 {
			return errors.New("output must be a different writable regular file")
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	src, err := os.ReadFile(*input)
	if err != nil {
		return err
	}
	// Bundle only stdin so imports fail instead of turning into browser-side require calls.
	result := api.Build(api.BuildOptions{
		Stdin: &api.StdinOptions{Contents: strings.ReplaceAll(string(src), "\r\n", "\n"), Loader: api.LoaderJS, Sourcefile: "app.js"},
		Plugins: []api.Plugin{{Name: "standalone", Setup: func(build api.PluginBuild) {
			build.OnResolve(api.OnResolveOptions{Filter: ".*"}, func(api.OnResolveArgs) (api.OnResolveResult, error) {
				return api.OnResolveResult{}, errors.New("imports are unsupported in standalone scripts")
			})
		}}},
		Bundle: true, Platform: api.PlatformBrowser, Format: api.FormatIIFE, Target: api.ES2020,
		MinifyWhitespace: true, MinifyIdentifiers: true, MinifySyntax: true, KeepNames: true,
		LegalComments: api.LegalCommentsInline, Charset: api.CharsetUTF8, Sourcemap: api.SourceMapNone,
		LogLevel: api.LogLevelSilent,
	})
	for _, warning := range result.Warnings {
		fmt.Fprintln(stderr, "warning:", warning.Text)
	}
	if len(result.Errors) > 0 {
		return errors.New(strings.Join(api.FormatMessages(result.Errors, api.FormatMessagesOptions{Kind: api.ErrorMessage}), ""))
	}
	if len(result.OutputFiles) != 1 {
		return errors.New("expected one compiled script")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	dir := filepath.Dir(*output)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".app-*.js")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(result.OutputFiles[0].Contents)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Chmod(f.Name(), 0644); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Rename(f.Name(), *output)
}
