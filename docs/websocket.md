# Opt-in local WebSocket extension

`HeadProps.WebSocket` and `PageProps.WebSocket` opt into the official
`htmx-ext-ws` 2.0.4 minified extension for the released HTMX 2.0.11 core.
The library serves every runtime locally; no CDN or application-owned copy is
required. Browser attributes, endpoint authorization, origin policy, message
contents, connection indicators and application controls belong to the app.

```templ
@ui.Page(ui.PageProps{Title: "Live table", WebSocket: true}) {
    <div hx-ext="ws" ws-connect="/ws">
        <table><thead id="table-head"><tr><th>Value</th></tr></thead>
            <tbody id="table-body"><tr><td>Waiting</td></tr></tbody></table>
        <div id="summary">Waiting</div>
    </div>
}
```

For an existing shell, use
`ui.Head(ui.HeadProps{Frontend: true, WebSocket: true, AssetPrefix: "/assets/ui/"})`
once in the document head, and register `ui.AssetHandler("/assets/ui/")` at the
same application-owned route. Loading order is core, `htmx-ws.min.js`, then
optional Alpine. Nonces and escaped local prefixes apply to the extension too.

WebSocket is off by default. `Head` without `Frontend` remains stylesheet-only;
`Page.DisableFrontend` also disables the extension. Charts are independent and
remain off unless requested. Explicit HTMX 4 without WebSocket is unchanged.
Requesting HTMX 4 together with this HTMX2-only extension returns a render error
before any output; the library never loads an incompatible extension silently.

## Fragments and lifecycle

The extension consumes native HTML fragments with `hx-swap-oob`. The qualified
table case sends `thead` and `tbody` as top-level siblings beside ordinary
fragments, with stable target IDs. For example:

```html
<thead id="table-head" hx-swap-oob="outerHTML"><tr><th>Current</th></tr></thead>
<tbody id="table-body" hx-swap-oob="outerHTML"><tr><td>42</td></tr></tbody>
<div id="summary" hx-swap-oob="outerHTML">Updated</div>
```

Use the extension's `htmx:wsConnecting`, `wsOpen`, `wsError`, `wsClose`,
`wsBeforeMessage`, `wsAfterMessage`, `wsBeforeSend` and `wsAfterSend` events
(each prefixed with `htmx:`). OOB updates emit `htmx:oobBeforeSwap` and
`htmx:oobAfterSwap`; one completed message can contain several swaps. Connection
state and freshness policy stay with the consumer. The official reconnect/backoff
behavior is retained without source patches.

Remove socket roots through a real HTMX swap so `htmx:beforeCleanupElement`
reaches the extension. In this pinned core, **`htmx.remove()` only detaches the
node** and does not perform that cleanup. Native DOM patchers must notify cleanup
before detaching a socket root; do not assume detachment alone closes an idle
connection. Keeping the connection root stable while replacing its OOB children
avoids unnecessary reconnections.

When charts are explicitly enabled, the shared chart controller scans after
`htmx:wsAfterMessage` as well as ordinary HTMX swaps. New OOB chart hosts initialize
after the complete message, and normal HTMX cleanup disposes removed hosts. Custom
patchers still own preservation of opaque chart hosts and native data/config
updates as described in [charts.md](charts.md). This does not introduce a chart DSL
or a WebSocket server/transport policy into the component API.

## Qualified browser scope

The source-owned `internal/testutil/wsfixture` is a loopback-only validation
server using released Coder WebSocket v1.8.15. Run it locally, open its address
with Playwright CLI, and execute `web/scripts/check-websocket-browser.js`.
The `/` case requests no chart scripts; `/?charts=1` explicitly adds charts.
Each fresh server starts with its real socket endpoint offline.

Native Edge qualification covers blocked external network, initial handshake
failure, connect, native form send, disconnect/offline/reconnect, and three
messages updating seven targets (table header/body and five panels). It checks
native table context, zero values, connection/send/message/OOB event ordering,
clean closure without reconnect after an HTMX swap, and optional chart creation,
update/replacement and disposal. A separate HTMX 4 page checks local core/Alpine
swapping with no WebSocket or chart scripts. Other browser engines, deployment
security policy and the consuming application's domain protocol require their
own qualification. No mocked WebSocket is used for this proof.
