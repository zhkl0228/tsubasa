// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0

package main

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AFK-in-RL/tsubasa/crypto"
	"github.com/AFK-in-RL/tsubasa/relay"
	"github.com/quic-go/quic-go/http3"
)

func TestSite(t *testing.T) {
	tcp := httptest.NewTLSServer(siteHandler())
	defer tcp.Close()
	listen := func() *net.UDPConn {
		conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		return conn
	}
	site, entry := listen(), listen()
	h3 := siteHTTP3(site.LocalAddr().String(), tcp.TLS.Clone())
	defer h3.Close()
	go h3.Serve(site)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cfg := relay.Config{PSK: crypto.DerivePSK("test-session-secret"), MaxWire: 1400, Streams: true, LookTarget: site.LocalAddr().String()}
	server := relay.NewServer(entry, site.LocalAddr().(*net.UDPAddr), cfg)
	go server.Run(ctx)
	h3client := &http3.Transport{TLSClientConfig: &tls.Config{RootCAs: tcp.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs}}
	defer h3client.Close()
	for _, tc := range []struct {
		client *http.Client
		url    string
		major  int
	}{
		{tcp.Client(), tcp.URL, 1},
		{&http.Client{Transport: h3client}, "https://" + entry.LocalAddr().String(), 3},
	} {
		tc.client.Timeout = 8 * time.Second
		res, err := tc.client.Get(tc.url)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil || res.ProtoMajor != tc.major || res.StatusCode != 404 || string(body) != "404 page not found\n" || res.Header.Get("Alt-Svc") == "" {
			t.Fatalf("unexpected %v %v %q %v", res.Proto, res.Status, body, err)
		}
	}
}
