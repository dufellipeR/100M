package httpx

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func fastClient() *Client {
	c := New("test-agent")
	c.Timeout = 200 * time.Millisecond
	c.sleep = func(context.Context, time.Duration) error { return nil }
	return c
}

func TestRetriesOn5xxThenSucceeds(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "test-agent" || r.Header.Get("X-Key") != "k" {
			t.Errorf("headers: %v", r.Header)
		}
		if n.Add(1) < 3 {
			w.WriteHeader(503)
			return
		}
		w.Write([]byte(`ok`))
	}))
	defer srv.Close()
	res, err := fastClient().Get(context.Background(), srv.URL, map[string]string{"X-Key": "k"})
	if err != nil || res.Status != 200 || string(res.Body) != "ok" || n.Load() != 3 {
		t.Fatalf("res=%+v err=%v calls=%d", res, err, n.Load())
	}
}

func TestNoRetryOn4xx(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		w.WriteHeader(429)
	}))
	defer srv.Close()
	res, err := fastClient().Get(context.Background(), srv.URL, nil)
	if err != nil || res.Status != 429 || n.Load() != 1 {
		t.Fatalf("res=%+v err=%v calls=%d", res, err, n.Load())
	}
}

func TestGivesUpAfterRetries(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		w.WriteHeader(500)
	}))
	defer srv.Close()
	res, err := fastClient().Get(context.Background(), srv.URL, nil)
	if err != nil || res.Status != 500 || n.Load() != 3 {
		t.Fatalf("res=%+v err=%v calls=%d", res, err, n.Load())
	}
}

func TestTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	defer srv.Close()
	_, err := fastClient().Get(context.Background(), srv.URL, nil)
	var te *TransportError
	if !errors.As(err, &te) || !te.Timeout {
		t.Fatalf("want timeout, got %v", err)
	}
}

func TestBodyLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(strings.Repeat("a", MaxBody+10)))
	}))
	defer srv.Close()
	if _, err := fastClient().Get(context.Background(), srv.URL, nil); err == nil {
		t.Fatal("oversized body accepted")
	}
}
