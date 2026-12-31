// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
package main

import (
	"crypto/tls"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/quic-go/quic-go/http3"
	"golang.org/x/crypto/acme/autocert"
)

// The node installer reserves this loopback target for the built-in site.
const nodeSiteAddress = "127.0.0.1:18443"

// Use the same HTTP redirect and default 404 as the Hysteria installer.
// The public UDP socket stays with Tsubasa. Only HTTP/3 visits reach the local server.
func startSite() {
	var cfg struct{ Server string }
	raw, err := os.ReadFile("config.json")
	if err != nil {
		log.Fatal(err)
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		log.Fatal(err)
	}
	manager := &autocert.Manager{
		Prompt:     autocert.AcceptTOS,
		HostPolicy: autocert.HostWhitelist(cfg.Server),
		Cache:      autocert.DirCache("acme"),
	}
	redirect := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://"+cfg.Server+r.URL.RequestURI(), http.StatusMovedPermanently)
	})
	plain := siteServer(":80", manager.HTTPHandler(redirect), nil)
	secure := siteServer(":443", siteHandler(), manager.TLSConfig())
	h3 := siteHTTP3(nodeSiteAddress, manager.TLSConfig())
	go func() { log.Fatal(plain.ListenAndServe()) }()
	go func() { log.Fatal(secure.ListenAndServeTLS("", "")) }()
	go func() { log.Fatal(h3.ListenAndServe()) }()
}

func siteHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Alt-Svc", `h3=":443"; ma=86400`)
		http.NotFound(w, r)
	})
}

func siteServer(address string, handler http.Handler, config *tls.Config) *http.Server {
	return &http.Server{Addr: address, Handler: handler, TLSConfig: config,
		ReadHeaderTimeout: 10 * time.Second, IdleTimeout: time.Minute}
}

func siteHTTP3(address string, config *tls.Config) *http3.Server {
	return &http3.Server{Addr: address, TLSConfig: config, Handler: siteHandler(), IdleTimeout: time.Minute}
}
