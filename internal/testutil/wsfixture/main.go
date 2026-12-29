// Command wsfixture qualifies compiled browser assets over real loopback sockets.
// It is validation tooling, not an application transport or distributed server.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"html"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/coder/websocket"
	"github.com/marcuoli/go-htmx-ui/web"
)

type fixture struct {
	mu          sync.Mutex
	online      bool
	attempts    int
	opens       int
	closes      int
	sent        int
	received    int
	sequence    int
	connections map[*websocket.Conn]bool
	token       string
}

func main() {
	listen := flag.String("listen", "127.0.0.1:18141", "loopback fixture address")
	flag.Parse()
	host, _, err := net.SplitHostPort(*listen)
	if err != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
		log.Fatal("fixture requires a numeric loopback listener")
	}
	secret := make([]byte, 24)
	if _, err := rand.Read(secret); err != nil {
		log.Fatal(err)
	}
	f := &fixture{connections: map[*websocket.Conn]bool{}, token: hex.EncodeToString(secret)}
	mux := http.NewServeMux()
	mux.Handle("GET /assets/", web.AssetHandler("/assets/"))
	mux.HandleFunc("GET /{$}", f.page)
	mux.HandleFunc("GET /htmx4", f.page)
	mux.HandleFunc("GET /htmx4-fragment", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `<span x-data="{value:'Alpine after swap'}" x-text="value">Pending</span>`)
	})
	mux.HandleFunc("GET /ws", f.socket)
	mux.HandleFunc("GET /state", f.state)
	mux.HandleFunc("POST /control", f.control)
	server := &http.Server{Addr: *listen, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	failures := make(chan error, 1)
	go func() { failures <- server.ListenAndServe() }()
	log.Printf("websocket fixture: http://%s (socket initially offline)", *listen)
	select {
	case <-ctx.Done():
	case err := <-failures:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}
	f.setOnline(false)
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdown)
}

func (f *fixture) page(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprintf(w, `<!doctype html><html><head><meta charset="utf-8"><meta name="ui-fixture-control" content="%s"><link rel="icon" href="data:,"><title>Compiled WebSocket fixture</title>`, f.token)
	props := web.HeadProps{AssetPrefix: "/assets/", Frontend: true, WebSocket: true, DisableAlpine: true}
	props.Charts = r.URL.Query().Get("charts") == "1"
	if r.URL.Path == "/htmx4" {
		props.WebSocket, props.DisableAlpine, props.HTMX = false, false, web.HTMX4
	}
	if err := web.Head(props).Render(r.Context(), w); err != nil {
		log.Print(err)
		return
	}
	fmt.Fprint(w, `</head><body><main class="ghtui-widget">`)
	if r.URL.Path == "/htmx4" {
		fmt.Fprint(w, `<h1>HTMX4 unchanged</h1><button id="htmx4-swap" hx-get="/htmx4-fragment" hx-target="#htmx4-result">Load</button><div id="htmx4-result">Before swap</div>`)
	} else {
		address := "/ws"
		if props.Charts {
			address += "?charts=1"
		}
		fmt.Fprintf(w, `<h1>Real socket and seven OOB targets</h1><div id="socket-root" hx-ext="ws" ws-connect="%s"><form id="socket-send" ws-send><input name="command" value="refresh"><button type="submit">Send refresh</button></form><table id="events"><caption>Synthetic events</caption><thead id="events-head"><tr><th>Event</th><th>Cycle 0</th></tr></thead><tbody id="events-body"><tr><td>Offline</td><td>0</td></tr></tbody></table>`, address)
		for i := 1; i <= 5; i++ {
			fmt.Fprintf(w, `<div id="panel-%d" data-sequence="0">Waiting</div>`, i)
		}
		fmt.Fprint(w, `</div>`)
	}
	fmt.Fprint(w, `</main></body></html>`)
}

func (f *fixture) socket(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.attempts++
	online := f.online
	f.mu.Unlock()
	if !online {
		http.Error(w, "socket intentionally offline", http.StatusServiceUnavailable)
		return
	}
	connection, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	connection.SetReadLimit(16 << 10)
	f.mu.Lock()
	if !f.online {
		f.mu.Unlock()
		_ = connection.CloseNow()
		return
	}
	f.connections[connection] = true
	f.opens++
	f.mu.Unlock()
	defer func() {
		_ = connection.CloseNow()
		f.mu.Lock()
		delete(f.connections, connection)
		f.closes++
		f.mu.Unlock()
	}()
	charts := r.URL.Query().Get("charts") == "1"
	if err := f.send(r.Context(), connection, charts); err != nil {
		return
	}
	for {
		kind, data, err := connection.Read(r.Context())
		if err != nil {
			return
		}
		var message struct {
			Command string `json:"command"`
		}
		if kind != websocket.MessageText || json.Unmarshal(data, &message) != nil || message.Command != "refresh" {
			continue
		}
		f.mu.Lock()
		f.received++
		f.mu.Unlock()
		if err := f.send(r.Context(), connection, charts); err != nil {
			return
		}
	}
}

func (f *fixture) send(ctx context.Context, connection *websocket.Conn, charts bool) error {
	f.mu.Lock()
	f.sequence++
	sequence := f.sequence
	f.mu.Unlock()
	// HTMX's template-based fragment parser must retain native table sections;
	// this deliberately sends thead/tbody siblings beside five ordinary fragments.
	payload := fmt.Sprintf(`<thead id="events-head" data-sequence="%d" hx-swap-oob="outerHTML"><tr><th>Event</th><th>Cycle %d</th></tr></thead><tbody id="events-body" data-sequence="%d" hx-swap-oob="outerHTML"><tr><td>First</td><td>%d</td></tr><tr><td>Second</td><td>0</td></tr></tbody>`, sequence, sequence, sequence, sequence)
	for i := 1; i <= 5; i++ {
		body := fmt.Sprintf("Panel %d cycle %d", i, sequence)
		if charts && i == 5 {
			option := fmt.Sprintf(`{"xAxis":{"type":"category","data":["Cycle"]},"yAxis":{"type":"value"},"series":[{"type":"bar","data":[%d]}]}`, sequence)
			body += fmt.Sprintf(`<div class="ghtui-chart-frame"><div id="socket-chart" data-ui-echarts="%s" data-ui-echarts-config="{}" role="img" aria-label="Socket cycle"></div></div><p class="ghtui-chart-empty">No data</p>`, html.EscapeString(option))
		}
		payload += fmt.Sprintf(`<div id="panel-%d" data-sequence="%d" hx-swap-oob="outerHTML">%s</div>`, i, sequence, body)
	}
	if err := connection.Write(ctx, websocket.MessageText, []byte(payload)); err != nil {
		return err
	}
	f.mu.Lock()
	f.sent++
	f.mu.Unlock()
	return nil
}

func (f *fixture) setOnline(online bool) {
	f.mu.Lock()
	f.online = online
	connections := make([]*websocket.Conn, 0, len(f.connections))
	if !online {
		for connection := range f.connections {
			connections = append(connections, connection)
		}
	}
	f.mu.Unlock()
	for _, connection := range connections {
		_ = connection.Close(websocket.StatusServiceRestart, "fixture reconnect")
	}
}

func (f *fixture) control(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-UI-Fixture") != f.token {
		http.Error(w, "fixture control token required", http.StatusForbidden)
		return
	}
	switch r.URL.Query().Get("mode") {
	case "online":
		f.setOnline(true)
	case "offline":
		f.setOnline(false)
	default:
		http.Error(w, "unknown fixture mode", http.StatusBadRequest)
		return
	}
	f.state(w, r)
}

func (f *fixture) state(w http.ResponseWriter, _ *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.MarshalEncode(jsontext.NewEncoder(w), map[string]any{"online": f.online, "attempts": f.attempts, "opens": f.opens, "closes": f.closes, "sent": f.sent, "received": f.received, "active": len(f.connections), "sequence": f.sequence}, json.Deterministic(true))
}
