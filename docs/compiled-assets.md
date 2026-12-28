# Compiled browser assets and distribution

The [shared toolchain](https://github.com/marcuoli/htmx-ui-assets/releases/tag/v1.1.0)
owns all frontend dependencies, the npm lock, framework variants and compiler tools.
Upgrade its verified release in go.mod. The Go build selects the global HTMX and
Alpine distributions and checks each file against the shared framework manifest.
When the four runtime files change, review their manifest hash in
`web/scripts/compile-runtime.mjs` too.
Only verified outputs are copied. Stylesheet inputs stay in `web/styles`. The pinned esbuild 0.28.2
compiler produces minified IIFE runtime snapshots with no source maps. The
outer closure also isolates compiler-generated helpers from application globals.
Tailwind 4.3.5
produces the minified stylesheet. Existing public filenames and globals are
preserved; normal Go imports need no Node/compiler installation.

`web/embedded_assets.go` explicitly enumerates the reviewed compiled files,
notices and provenance. There is no wildcard embedding. `asset-manifest.json`
records every canonical file's classification, size and SHA-256, plus the legacy
`echarts-ui.js` alias. The Go package's actual `EmbedFiles` inventory and the
manifest are tested together. A source file added beside generated assets is
not automatically included.

Official ECharts, HTMX 2/4, Alpine and WebSocket minified runtimes remain exact
upstream bytes. Package lock integrity, upstream licenses and per-file hashes are
retained in `frontend.provenance.json`, `echarts.provenance.json` and the notices.
`compiled.provenance.json` identifies the compiler/options and source/output
hashes of authored runtimes without including their input text. No dependency
source, cache or distribution is patched.

## Package or inspect

```sh
go run ./cmd/go-htmx-ui assets --output /absolute/output/ui-assets.zip
go run ./cmd/go-htmx-ui assets --verify /absolute/output/ui-assets.zip
```

The public Go equivalents are `web.WriteAssetBundle(io.Writer) error` and
`web.VerifyAssetBundle(io.ReaderAt, int64) error`. Verification compares the
complete entry inventory, bytes and canonical deterministic ZIP container;
repacked archives, comments/hidden payloads, changed/missing/duplicate/extra files
and source maps are rejected. The command refuses to overwrite an artifact and
removes its own incomplete output on error. Verification is repeated after
packaging, release copy and download.

The ZIP contains only compiled `.js`/`.css`, required legal `.txt` notices and
JSON inventory/provenance. It includes the compatibility alias as the same
compiled controller bytes, so static-file consumers retain both controller URLs.
It excludes original JavaScript/CSS, templates, Go/dependency source, maps, build
scripts and checkout trees. A filename alone is not compilation proof: the
pipeline is reproducible and existing behavior tests execute the compiled bytes.
The immutable Git tag and Go module are repository source access; their
forge-generated source archives are not asset distribution deliverables.

## Official release transaction

An official compiled-asset ZIP is a real owned production artifact, unlike the
earlier source-only library releases. The operator uses the reviewed local
`scripts/Build-AssetBundleRelease.ps1` after main/tag/CI verification. It requires
explicit canonical-main, external counter-store, fresh request ID, full version,
exact source commit/compiler, reviewed `-Bump` policy (default `inherit`), and
separate absolute local-build/release paths.
Shared go-versioning checks/reserves once, supplies its own linker flags, and
the rebuilt tool's `version --json` proves the injected identity/time/counter.

The script stages only the verified ZIP, `build-info.json` and `checksums.txt`
for distribution. Its local compiler/helper executable is not in the public
asset ZIP. It never initializes an authority, guesses a baseline, allocates at
application startup or overwrites a completed release. Initialize/adopt a genuine
authority only through the separately reviewed first-party policy in
[build-metadata.md](build-metadata.md), preserving all existing state.

Local handoff builds use the project's `artifacts/build/<build-id>` directory;
release outputs use `artifacts/releases/<full-version>`. Keep the latest
successful local build and three latest distinct verified release versions.
Retain complete check/receipt evidence externally, and remove disposable source
snapshots and fixtures at closeout. Applications importing `Head`, `Page` or
`Assets()` never allocate a library build number.
