package main

import (
	_ "embed"
	"encoding/json"
	"net/http"

	"github.com/loom-racing/loom/sdk"
)

//go:embed page.html
var pageHTML []byte

// page is the module's page in loom, at /m/<module name>/. Delete page.go,
// page.html and the ServePage call if your device doesn't need one. The
// handler runs on its own goroutines, so guard anything it shares with Run.
func (d *device) page() sdk.Page {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		sdk.UseLayout(w) // show it inside loom's own page
		w.Write(pageHTML)
	})
	mux.HandleFunc("GET /options", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"port": d.opts.Port, "status": d.opts.StatusSignal})
	})
	return sdk.Page{Title: "My device", Handler: mux} // TODO: menu entry
}
