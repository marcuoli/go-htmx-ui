# go-htmx-ui

Composable **Go + templ + Tailwind** UI components with embedded styles and optional charts. Designed to work with HTMX, server-rendered pages and application-owned SSE updates.

```sh
go get github.com/marcuoli/go-htmx-ui@v0.14.1+20261201.43
```

## Render a widget

```templ
import ui "github.com/marcuoli/go-htmx-ui"

templ Summary() {
    @ui.Widget(ui.WidgetProps{}) {
        @ui.WidgetHeader(ui.WidgetHeaderProps{Title: "Requests", Count: "123456"})
        @ui.WidgetMetric("Input tokens", "682888", "Reported usage")
    }
}
```

Commit your generated templ Go files as usual. Ordinary Go consumers do not need Node or the templ generator.

## Serve the assets

```go
mux.Handle("GET /assets/ui/", ui.AssetHandler("/assets/ui/"))
```

```templ
// Render once inside the full page's <head>.
@ui.Head(ui.HeadProps{AssetPrefix: "/assets/ui/", Charts: true, Frontend: true})
```

Use `Charts: false` (the default) for CSS-only components. Both helpers share
the same application-owned prefix; neither registers global routes or inserts
HTML into an existing page. Render `Head` once, outside HTMX/SSE fragments.
`HeadProps.Nonce` optionally applies the application's CSP nonce to the external
deferred scripts. JavaScript-only applications can still serve `Assets()` and
list the stylesheet/scripts explicitly as documented in the chart guide.

Choose any asset URL prefix. The library registers no application router,
authentication, database, CDN or font. Assets include the unmodified official
Apache ECharts 6.1.0 full bundle and its required third-party notices.

For native HTMX 2 WebSockets, set `WebSocket: true` on `PageProps` or on a
frontend-enabled `HeadProps`. The official local extension is opt-in; charts
remain independently opt-in. HTMX 4 plus WebSocket returns a rendering error.
See [WebSocket lifecycle and OOB updates](docs/websocket.md).

All browser embedding is an explicit compiled-only inventory. Authored runtimes
live outside the embed; source maps and original CSS/JS are excluded. Package or
verify a source-free asset ZIP with `go-htmx-ui assets`; see
[compiled assets and official distribution](docs/compiled-assets.md).

## Components

Widgets, widget headers, metrics, exact/compact values, native ECharts hosts, empty states, data disclosures, page headers, action groups, tabs, buttons, link buttons, labeled fields, inputs, selects, dialog shells/headers/bodies, badges, status indicators with optional pulsing rings, explicit authentication lock/text indicators, and version labels.

See [component and integration guide](docs/components.md) for props, slots, theme tokens, chart lifecycle, accessibility and boundaries. Tables remain in [go-htmx-table](https://github.com/marcuoli/go-htmx-table); compose them inside widgets rather than copying a table implementation.

Route shared component, API, style and asset requests through this module's
designated owning development session. Consuming apps retain domain logic and
adopt released shared versions rather than maintaining divergent copies.

Go and [rust-htmx-ui](https://github.com/marcuoli/rust-htmx-ui) share a
[bidirectional UI parity contract](docs/ui-parity.md) for features, patterns and
defaults. Each change reviews the counterpart and records tested releases or
owner-linked pending gaps; this does not claim complete historical API parity.

## A complete app with defaults

```templ
@ui.Page(ui.PageProps{Title: "My app"}) {
    @ui.AppShell(ui.AppShellProps{Title: "My app"}) {
        @ui.Stack() {
            @ui.TextField(ui.TextFieldProps{
                Label: "Project", Input: ui.InputProps{Name: "project"},
            })
            @ui.Button(ui.ButtonProps{}) { Save }
        }
    }
}
```

Register `ui.AssetHandler("")` at `/assets/ui/` once. Page supplies shared assets
and Standard/System appearance; the shell includes a persistent theme switcher.
Its palette selector stays independent of the plain sun/moon appearance action;
a boxed button is explicitly available with `Style: ui.AppearanceButton`.
`AppearanceToggle` is reusable inside any App. Status labels default to neutral
text; use `Description` for the full tooltip and accessible state while keeping
"Live updates" stable. Pulse remains opt-in.
Standard, Ocean and Forest each have Light and Dark variants. Typography,
spacing, controls, states and chart colors inherit the selected theme.
See [defaults, themes and app layout](docs/themes.md) for configuration and the
optional smaller App wrapper. Open `/themes` in the showcase to compare variants.

[Compact metric strips](docs/metrics.md) compose existing metric cards into a dense
responsive row, with paired theme support and exact accessible values. Open
`/metrics` in the showcase for eight cards and keyed group examples.

## Showcase

The [modals, alerts and toast notifications](docs/feedback.md) add
complete modal interactions and four-toned messages with shared theme defaults.
Open `/feedback` in the showcase; existing low-level Dialog APIs remain supported.

```sh
go run ./examples/showcase -listen 127.0.0.1:8099
```

Open `http://127.0.0.1:8099` for synthetic dark/light widgets, forms, a modal, an updating chart and composition with published `go-htmx-table 0.2.1+20261106.21`. Example page layout and table styling belong to the example.

Shared frontend resources are owned by this module: `ui.Page` includes HTMX and
Alpine by default, and `ui.Head` opts in with `Frontend: true`. Embedded official
files are served by `ui.AssetHandler`; consuming apps remove their own framework
tags, copies and download hooks. Tailwind custom CSS builds use the shared
`go-htmx-ui css` command, with no app-owned Tailwind npm dependency. See
[frontend resources and CSS builds](docs/frontend-assets.md).

Open `/alpine`, `/themes` and `/feedback` without an external node_modules
argument. `-htmx4` explicitly selects the shared HTMX 4 core and official Alpine
compatibility extension; the default remains HTMX 2. App-specific request, CSP,
streaming and major-version migration checks stay with the app owner.

Release and application metadata use [go-versioning 0.3.1+20261106.13](https://github.com/marcuoli/go-versioning/releases/tag/v0.3.1%2B20261106.13). Use the full release tag from the installation command above. Pass the consuming application's own validated build information to `ui.VersionLabel`; the component never probes Git, the working directory or the UI dependency's version. An unversioned example correctly displays `0.0.0+unknown`. See the [shared canonical-main contract](docs/build-metadata.md#canonical-version-placement-and-shared-validation). Component imports never allocate counters; the explicit compiled-asset release writer owns its production reservation.

## Repository layout

```text
go-htmx-ui/
├── doc.go, ui.go       # Stable root ui API: aliases and forwarding functions
├── ui_test.go          # Root import and asset compatibility contracts
├── components/
│   ├── control/        # Headings, actions, tabs, buttons, forms and dialogs
│   ├── feedback/       # Inline alerts, toasts and notification regions
│   ├── widget/         # Dashboard containers, metrics and chart hosts
│   ├── status/         # Status labels, pulsing circles and Alpine bindings
│   ├── auth/           # Explicit authentication lock/text indicators
│   └── layout/         # App scope, shell, switcher, Stack and Grid
├── theme/              # Appearance types, normalization and render context
├── chart/              # Native ECharts types and JSON validation
├── metric/             # Exact compact numeric label formatting
├── web/
│   ├── *.go, *.templ   # Asset embedding, HTTP handler and page-head component
│   ├── assets/        # Explicit compiled snapshots, inventory and notices
│   ├── src/           # Authored JavaScript, excluded from Go embedding
│   ├── styles/        # Canonical Tailwind sources
│   ├── scripts/       # Frontend build tooling
│   ├── tests/         # JavaScript contract tests
│   └── package*.json  # Frontend dependency manifest and lockfile
├── examples/showcase/
├── internal/testutil/  # Shared component rendering helper for Go tests
├── docs/
└── .github/workflows/
```

The root `ui` imports above remain supported. Implementations live in the
responsibility packages, which can also be imported directly, for example:

```templ
import "github.com/marcuoli/go-htmx-ui/components/status"

templ Connection() {
    @status.StatusIndicator(status.StatusIndicatorProps{
        Label: "Connected", Tone: status.StatusSuccess, Pulse: true,
    })
}
```

The root types are aliases, so both import styles can be composed without
conversions. Component packages never import the root facade. Widgets use
`chart` for configuration and `metric` for labels; `web` owns embedding and
asset URLs. Keep Go tests beside their implementation and generated `_templ.go`
files beside their `.templ` sources. Regenerate from the repository root.
`examples/showcase` deliberately uses the root API to check existing consumers.

`ui.Assets()` and `web.Assets()` return the same filenames without a repository
prefix. Folder organization does not change public asset URLs. The earlier
v0.6.0 chart API migration is documented separately in the migration guide.

## Compatibility

Requires **Go 1.27.5 and templ v0.3.1118**, with matching generated sources and
published `go-htmx-table 0.2.1+20261117.26`. Upgrade the runtime and regenerate consuming
applications together; older generated caller templates may reference APIs
removed by templ v0.3.1100. The earlier v0.6.0 release remains unchanged.

**Module/build requirement:** Go 1.27.5, as declared in `go.mod` and selected by CI.
**Historical v0.14.1 source compatibility:** verified with the exact Go 1.27.3 compiler on
Windows/amd64 with CGO disabled. An isolated source snapshot changed only the
root `go` directive; tests, stdversion vet, module verification, showcase/CSS CLI
builds and templ generation passed with `GOTOOLCHAIN=local`. The unchanged
v0.14.1 module requires Go 1.27.4.

Mingo v0.18.0 (`-deps all -tests -v .`) reports a Go 1.27 minor-version candidate.
Go 1.27.2 cannot resolve the selected table dependency, which declares Go 1.27.3,
as does go-versioning. That manifest rejection does not establish source
incompatibility; the absolute lower source boundary remains unverified. Go
1.27.3 is the earliest verified source configuration, not the security/build target.

The canonical first-party chart controller is `ui-htmx-charts.js`.
`Assets()` also serves its previous `echarts-ui.js` name as an alias to the same
bytes, so existing native-chart URLs continue working. Load either name once,
after the formatter; the official `echarts.min.js` engine is unchanged.

## Development

```sh
go tool templ generate
npm --prefix web run build
npm --prefix web test
go test ./...
go vet ./...
go mod verify
```

`web/styles/components.css`, `layout.css`, `feedback.css` and `themes.json` are the canonical
style inputs. Generated `web/assets/ui.css` has no global preflight or external
fonts; complete-page defaults are scoped to the opt-in App/Page helpers.
Component rules use the standard components layer so downstream utilities and
custom classes can override defaults. The build scopes Tailwind initialization
and namespaces internal custom properties. Preserve those isolation steps when
maintaining the shared asset pipeline. Apps compile custom styles through the shared build command.

The latest official Go and frontend releases are checked during dependency
reviews. Current direct versions: templ v0.3.1118, go-htmx-table 0.2.1+20261117.26,
go-versioning 0.3.1+20261106.13, Tailwind 4.3.5 and ECharts 6.1.0. The generator is pinned as
a Go tool. Stable parse v0.0.42 now works with the matching templ generator;
the previous parser compatibility hold is removed. See the
[Go dependency review](docs/go-dependencies.md) for the complete update scope
and upstream graph/major-version constraints.
ECharts' exact transitive versions and Tailwind's bundled WASI dependencies
remain as upstream ships them; no dependency sources or bundles are patched.

## Version maintenance

Use the full `CORE+YYYYMMDD.PR` identity in release names, changelogs, version
output and immutable `v`-prefixed tags. The date comes from the final commit's
committer date in `America/Sao_Paulo`; the suffix is the merged PR number.
Use this checkout's pinned official go-versioning tool rather than a separate bare-core allocator:

```sh
go tool go-versioning inspect --repo . --json
go tool go-versioning next --repo . --branch main --commit FULL_MERGE_COMMIT --pr 33 --bump minor --json
```

`next` is read-only. This release selects a minor bump from the previous
full-identity tag; ordinary later allocations inherit the previous core unless
an explicit bump is selected. After verifying the merged commit and plan, an authorized
release uses the same arguments with `tag --push --remote origin`. The allocator
never moves an existing tag. CI records explicit source metadata with `inspect`.

Go accepts the full tag in the installation command above but records a
canonical pseudo-version in `go.mod` and `go.sum`. This is Go's dependency
bookkeeping, not another displayed release identity. Pin the full tag explicitly:
Go's `@latest` discovery may select an earlier conventional module tag. This
release does not create a second bare-core tag.

For first-party development against a local go-versioning checkout, create an
external Go workspace containing both repositories and set `GOWORK` to that
workspace file while validating. Keep that workspace outside source; do not
commit machine paths or a local `replace`. Release checks use `GOWORK=off` and
the published dependency. Publication uses the reviewed local go-versioning CLI
to allocate the full identity against the final merge commit; source inspection
and release validation never infer it from a dependency's version or wall clock.

The asset builder resolves htmx-ui-assets from go.mod and runs npm ci with
its verified lock in temporary storage. Use Node 24 or later for regeneration.
No frontend packages are installed in this checkout or in the Go module cache.
The asset builder resolves sources relative to its own script and uses the OS
temporary directory selected by the caller (for example, `TEMP`/`TMPDIR`).
Use `--output-dir /absolute/artifact/directory` for retained outputs and optionally
`--write-source` to promote snapshots. With no arguments the builder stages in the
configured temporary directory and promotes checked-in assets for normal CI.

MIT license. See [third-party notices](NOTICE.md).

## Native ECharts (v0.6.0)

`WidgetChartProps.Option` accepts a native ECharts object: `series`, `xAxis`,
`yAxis`, `legend`, `grid`, `dataZoom` and upstream coordinate systems. There is no
labels/datasets browser translation layer. `EChartsOption` is a Go map, and
`MarshalEChartsOption` serializes it as JSON; `EChartsConfig` supplies validated
unit/date callbacks and lifecycle state separately.

For short charts, set `EChartsConfig.TooltipOutside = true` (JSON
`tooltipOutside:true`) to keep multi-series tooltips readable outside the canvas.
The shared text-only popup preserves tooltip value bindings and follows the
host's theme. See the [chart contract](docs/charts.md#tooltips-on-short-charts).

```go
option := ui.EChartsOption{
    "xAxis": map[string]any{"type": "category", "data": []string{"A", "B", "C"}},
    "yAxis": map[string]any{"type": "value"},
    "series": []any{map[string]any{
        "id": "requests", "name": "Requests", "type": "line",
        "data": []any{0, nil, 5},
    }},
}
// In templ: @ui.WidgetChart(ui.WidgetChartProps{ID:"requests", Label:"Requests", Option:option})
```

The official unmodified `echarts.min.js` is the only third-party engine asset.
First-party `echarts-format.js` contains display arithmetic; `ui-htmx-charts.js`
handles initialization, native snapshots, reading state, resize, themes and HTMX
cleanup. No functions are revived from JSON. Tooltips use ECharts rich text.

This is a **breaking pre-1.0 release**: upgrade native options, the host markup,
script includes and `GoHTMXUI.echarts` calls together. Older published versions
remain unchanged; there is no silent old-schema fallback or compatibility bundle
URL in v0.6.0. Consumer upgrades/deployments are separate.

- [Native API, chart families and JavaScript-only integration](docs/charts.md)
- [Concrete v0.5-to-v0.6 migration and live DOM preservation](docs/migration-native-echarts.md)
- [Display units, locale and time bases](docs/units.md)

The library owns presentation and lifecycle. Applications retain collection,
transport/authentication, history, preferences, aggregation and business logic.

## Compile application JavaScript

From an app that pins this module, run the following once per standalone browser script.

```sh
go run github.com/marcuoli/go-htmx-ui/cmd/go-htmx-ui js --input src/app.js --output public/app.min.js
```

The CLI uses the Go API of esbuild v0.28.2 without Node or npm. It normalizes
CRLF to LF, minifies for ES2020, preserves function names and recognized legal
comments, and emits one isolated IIFE without source maps. Expose public hooks
explicitly with `globalThis.myApp = ...`. Use self-contained scripts only.
Static imports fail and dynamic runtime loading is outside this command's scope.
Use distinct paths. Parent folders are created and a compile failure leaves
the previous output intact. Serve or embed only the compiled output and retain
required license notices. Minification does not conceal secrets.

[htmx-ui-assets v1.1.0](https://github.com/marcuoli/htmx-ui-assets/releases/tag/v1.1.0)
owns the shared runtimes, framework versions, npm lock, licenses and build tools.
Go and [Rust](https://github.com/marcuoli/rust-htmx-ui/issues/29) select their
respective global and private CSP bundles from that release. Each adapter owns
its templates, stylesheet inputs and resource selection. Apps keep using the
existing Go commands and embedded URLs. No npm installation is needed by apps.
