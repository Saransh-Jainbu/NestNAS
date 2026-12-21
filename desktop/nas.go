package main

import (
	"html"
	"sync"

	"github.com/Saransh-Jainbu/nestnas/pkg/app"
)

// nasServer is the NestNAS server behind the window: one that was already running, or our own.
type nasServer struct {
	opts    app.Options
	mu      sync.Mutex
	started *app.Instance // nil when another program runs the server
}

// ensure makes sure a server answers, and starts one if needed.
func (n *nasServer) ensure() error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.started != nil || app.Probe(n.opts.Port) {
		return nil
	}
	in, err := app.Start(n.opts)
	if err != nil {
		return err
	}
	n.started = in
	return nil
}

// ours reports whether the server stops when this program ends.
func (n *nasServer) ours() bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.started != nil
}

func (n *nasServer) close() {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.started != nil {
		_ = n.started.Close()
		n.started = nil
	}
}

func errorPage(err error) string {
	return `<!doctype html><html lang="en"><meta charset="utf-8"><title>NestNAS</title>
<body style="font:16px/1.5 system-ui;background:#05080c;color:#e8f1f8;display:grid;place-items:center;min-height:100vh;margin:0">
<main style="max-width:460px;padding:24px"><h1 style="font-size:22px;margin:0 0 8px">NestNAS could not start</h1>
<p>` + html.EscapeString(app.StartProblem(err)) + `</p>
<a href="/" style="display:inline-block;margin-top:8px;padding:11px 18px;border-radius:10px;background:#6dc8ff;color:#03121c;text-decoration:none;font-weight:600">Try again</a></main></body></html>`
}
