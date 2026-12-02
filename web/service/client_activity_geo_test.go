package service

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync/atomic"
	"testing"

	"golang.org/x/time/rate"
)

func TestClientActivityOnlineGeoFillsMissingFieldsAndCaches(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		switch r.URL.Path {
		case "/1.1.1.1":
			fmt.Fprint(w, `{"success":true,"ip":"1.1.1.1","city":"Brisbane","region":"Queensland","connection":{"isp":"Network operator","org":"Organization"}}`)
		case "/8.8.8.8":
			fmt.Fprint(w, `{"success":true,"ip":"1.1.1.1","city":"Unrelated result"}`)
		default:
			t.Errorf("unexpected lookup %q", r.URL)
		}
	}))
	defer server.Close()
	lookup := &clientIPLocationLookup{
		client: server.Client(), endpoint: server.URL + "/", limit: rate.NewLimiter(rate.Inf, 10),
		cache: make(map[netip.Addr]cachedClientIPLocation),
	}
	rows := []clientActivityIP{
		{IP: "1.1.1.1", Region: "Local province"},
		{IP: "::ffff:1.1.1.1"},
		{IP: "8.8.8.8"},
		{IP: "127.0.0.1"},
		{IP: "10.0.0.1"},
		{IP: "100.64.0.1"},
		{IP: "192.0.2.1"},
		{IP: "2001:db8::1"},
		{IP: "9.9.9.9", Operator: "Local network", Region: "Local province", City: "Local city"},
	}
	fillOnlineActivityLocations(context.Background(), rows, lookup)
	if rows[0].City != "Brisbane" || rows[0].Region != "Local province" || rows[0].Operator != "Network operator" ||
		rows[1].Region != "Queensland" || rows[2].City != "" || requests.Load() != 2 {
		t.Fatalf("unexpected enrichment or request count: %+v, requests %d", rows, requests.Load())
	}
	cached := lookup.lookup(context.Background(), "1.1.1.1")
	lookup.lookup(context.Background(), "8.8.8.8")
	if cached.city != "Brisbane" || requests.Load() != 2 {
		t.Fatalf("did not reuse cached results: %+v, requests %d", cached, requests.Load())
	}
}
