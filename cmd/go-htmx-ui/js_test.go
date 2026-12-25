package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestJS(t *testing.T) {
	dir := t.TempDir()
	in, out := filepath.Join(dir, "app source.js"), filepath.Join(dir, "public", "app.js")
	compile := func(args ...string) error {
		return run(t.Context(), append([]string{"js"}, args...), io.Discard, io.Discard)
	}
	args := []string{"--input", in, "--output", out}
	write := func(s string) {
		t.Helper()
		if err := os.WriteFile(in, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	read := func() []byte {
		t.Helper()
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	src := "/*! MIT */\n// source only\nfunction increment(n){return n+1}\nglobalThis.answer=increment(41);\n//# sourceMappingURL=private.map\n"
	write(src)
	if err := compile(args...); err != nil {
		t.Fatal(err)
	}
	first := read()
	if !bytes.Contains(first, []byte("MIT")) || bytes.Contains(first, []byte("source only")) || bytes.Contains(first, []byte("sourceMappingURL")) || bytes.Contains(first, []byte("\r")) {
		t.Fatalf("unexpected output %s", first)
	}
	write(strings.ReplaceAll(src, "\n", "\r\n"))
	if err := compile(args...); err != nil || !bytes.Equal(first, read()) {
		t.Fatalf("unstable output: %v", err)
	}
	if node, err := exec.LookPath("node"); err == nil {
		script := "const vm=require('node:vm');const c=vm.createContext({});vm.runInContext('const '+Array.from('abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ',x=>x+'=0').join(','),c);vm.runInContext(require('node:fs').readFileSync(process.argv[1],'utf8'),c);if(c.answer!==42||Object.keys(c).join()!=='answer')process.exit(1)"
		if b, err := exec.Command(node, "-e", script, out).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, b)
		}
	}
	for _, bad := range []string{"import " + strconv.Quote(filepath.ToSlash(out)), "function (", "import './private.js'"} {
		write(bad)
		if compile(args...) == nil || !bytes.Equal(first, read()) {
			t.Fatalf("did not preserve output for %s", bad)
		}
	}
	write(src)
	for _, invalid := range [][]string{nil, {"--input", in}, {"--input", in, "--output", in}, append(args, "extra")} {
		if compile(invalid...) == nil {
			t.Fatalf("accepted %v", invalid)
		}
	}
	entries, err := os.ReadDir(filepath.Dir(out))
	if err != nil || len(entries) != 1 {
		t.Fatalf("unexpected files %v: %v", entries, err)
	}
}
