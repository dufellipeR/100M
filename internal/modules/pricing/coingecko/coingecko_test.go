package coingecko

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"twentyonem/internal/modules/pricing"
	"twentyonem/internal/platform/httpx"
)

func client(t *testing.T, h http.HandlerFunc, key string) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	hc := httpx.New("test")
	hc.Timeout = 300 * time.Millisecond
	hc.Backoff = nil // no retries in adapter tests
	c := New(hc, func() string { return key })
	c.BaseURL = srv.URL
	return c
}

func respond(status int, body string, headers ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		for i := 0; i+1 < len(headers); i += 2 {
			w.Header().Set(headers[i], headers[i+1])
		}
		w.WriteHeader(status)
		w.Write([]byte(body))
	}
}

func TestSpotOK(t *testing.T) {
	var gotKey, gotPath string
	c := client(t, func(w http.ResponseWriter, r *http.Request) {
		gotKey, gotPath = r.Header.Get("x-cg-demo-api-key"), r.URL.RequestURI()
		w.Write([]byte(`{"bitcoin":{"brl":246852.555,"usd":4.3291e4}}`))
	}, "demo-key")
	q, err := c.Spot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if q.BTCBRL != 24_685_256 || q.BTCUSD != 4_329_100 {
		t.Fatalf("got %+v", q)
	}
	if gotKey != "demo-key" || gotPath != "/api/v3/simple/price?ids=bitcoin&vs_currencies=brl,usd" {
		t.Fatalf("key=%q path=%q", gotKey, gotPath)
	}
}

func TestSpotNoKeyHeaderWhenEmpty(t *testing.T) {
	c := client(t, func(w http.ResponseWriter, r *http.Request) {
		if _, ok := r.Header["X-Cg-Demo-Api-Key"]; ok {
			t.Error("empty key must not be sent")
		}
		w.Write([]byte(`{"bitcoin":{"brl":1,"usd":1}}`))
	}, "")
	if _, err := c.Spot(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestSpotErrors(t *testing.T) {
	cases := []struct {
		name string
		h    http.HandlerFunc
		kind pricing.Kind
	}{
		{"rate limited", respond(429, `{}`, "Retry-After", "60"), pricing.KindRateLimited},
		{"server", respond(502, `bad gateway`), pricing.KindServer},
		{"unauthorized", respond(401, `{"status":{"error_code":10002}}`), pricing.KindUnauthorized},
		{"malformed", respond(200, `<html>`), pricing.KindBadResponse},
		{"schema change", respond(200, `{"btc":{"brl":1}}`), pricing.KindBadResponse},
		{"zero price", respond(200, `{"bitcoin":{"brl":0,"usd":1}}`), pricing.KindBadResponse},
		{"null price", respond(200, `{"bitcoin":{"brl":null,"usd":1}}`), pricing.KindBadResponse},
		{"timeout", func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }, pricing.KindTimeout},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := client(t, c.h, "").Spot(context.Background())
			if got := pricing.KindOf(err); err == nil || got != c.kind {
				t.Fatalf("want %s, got %v (%v)", c.kind, got, err)
			}
			if c.kind == pricing.KindRateLimited {
				if pe := err.(*pricing.Error); pe.RetryAfter != time.Minute {
					t.Fatalf("retry-after = %v", pe.RetryAfter)
				}
			}
		})
	}
}

func TestNetworkError(t *testing.T) {
	hc := httpx.New("test")
	hc.Backoff = nil
	c := New(hc, nil)
	c.BaseURL = "http://127.0.0.1:1" // nothing listens here
	if _, err := c.Spot(context.Background()); pricing.KindOf(err) != pricing.KindNetwork {
		t.Fatalf("got %v", err)
	}
}

func TestHistorical(t *testing.T) {
	var gotPath string
	c := client(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.RequestURI()
		w.Write([]byte(`{"id":"bitcoin","market_data":{"current_price":{"usd":80000.0,"brl":439209.1640522063}}}`))
	}, "")
	r, err := c.HistoricalUSDBRL(context.Background(), time.Date(2026, 11, 5, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if r != 5_490_115 { // 439209.164.../80000 = 5.4901145… → 5.490115
		t.Fatalf("rate = %d", r)
	}
	if gotPath != "/api/v3/coins/bitcoin/history?localization=false&date=05-11-2026" {
		t.Fatalf("path %q", gotPath)
	}
}

func TestHistoricalOutOfRange(t *testing.T) {
	body := `{"error":{"status":{"error_code":10012,"error_message":"Public API users are limited to querying historical data within the past 365 days."}}}`
	c := client(t, respond(401, body), "")
	_, err := c.HistoricalUSDBRL(context.Background(), time.Date(2020, 3, 14, 0, 0, 0, 0, time.UTC))
	if pricing.KindOf(err) != pricing.KindOutOfRange {
		t.Fatalf("got %v", err)
	}
}
