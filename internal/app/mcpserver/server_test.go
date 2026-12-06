package mcpserver

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"twentyonem/internal/modules/portfolio"
	"twentyonem/internal/modules/pricing"
	"twentyonem/internal/shared/money"
)

// --- fakes -------------------------------------------------------------------

type memStore struct{ st portfolio.State }

func (m *memStore) Load() (portfolio.State, error) { return m.st, nil }
func (m *memStore) Save(s portfolio.State) error   { m.st = s; return nil }

type goal struct{}

func (goal) Goal() (money.Sats, error) { return money.Sats(money.SatsPerBTC), nil }

type quote struct{}

func (quote) Latest() (*portfolio.Quote, error) {
	return &portfolio.Quote{BTCBRL: 60_000_000, BTCUSD: 11_000_000, FetchedAt: time.Now()}, nil
}

type prices struct{}

func (prices) Status() (pricing.Status, error) { return pricing.Status{State: pricing.StateOK}, nil }

// freeAddr returns a loopback address with a currently free port.
func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	return addr
}

type authTransport struct{ token string }

func (a authTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+a.token)
	return http.DefaultTransport.RoundTrip(r)
}

func start(t *testing.T) (*Server, *[]Change) {
	t.Helper()
	pf := portfolio.New(&memStore{}, nil, goal{}, quote{})
	var notified []Change
	s := New(freeAddr(t), pf, prices{}, func(c Change) { notified = append(notified, c) })
	if err := s.Start("secret"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Stop)
	return s, &notified
}

func connect(t *testing.T, s *Server, token string) *mcp.ClientSession {
	t.Helper()
	c := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	cs, err := c.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint:   s.Status().URL,
		HTTPClient: &http.Client{Transport: authTransport{token}},
		MaxRetries: -1,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func call(t *testing.T, cs *mcp.ClientSession, name string, args any, out any) *mcp.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	if out != nil && !res.IsError {
		b, _ := json.Marshal(res.StructuredContent)
		if err := json.Unmarshal(b, out); err != nil {
			t.Fatal(err)
		}
	}
	return res
}

func errText(r *mcp.CallToolResult) string {
	if len(r.Content) == 0 {
		return ""
	}
	if tc, ok := r.Content[0].(*mcp.TextContent); ok {
		return tc.Text
	}
	return ""
}

// --- tests ---------------------------------------------------------------------

func TestGuard(t *testing.T) {
	s, _ := start(t)
	url := s.Status().URL
	body := `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	cases := []struct {
		name   string
		mod    func(*http.Request)
		status int
	}{
		{"no token", func(r *http.Request) {}, http.StatusUnauthorized},
		{"wrong token", func(r *http.Request) { r.Header.Set("Authorization", "Bearer nope") }, http.StatusUnauthorized},
		{"origin", func(r *http.Request) {
			r.Header.Set("Authorization", "Bearer secret")
			r.Header.Set("Origin", "https://evil.example")
		}, http.StatusForbidden},
		{"rebinding host", func(r *http.Request) {
			r.Header.Set("Authorization", "Bearer secret")
			r.Host = "evil.example"
		}, http.StatusForbidden},
	}
	for _, c := range cases {
		req, _ := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		c.mod(req)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != c.status {
			t.Errorf("%s: status %d, want %d", c.name, resp.StatusCode, c.status)
		}
	}
}

func TestTools(t *testing.T) {
	s, notified := start(t)
	cs := connect(t, s, "secret")
	day := time.Now().AddDate(0, 0, -3).Format(dateLayout)

	// price_brl is mandatory over MCP, even though the form treats "" as free
	r := call(t, cs, "add_transaction", map[string]any{"kind": "buy", "date": day, "amount": "0,1", "unit": "btc", "price_brl": " "}, nil)
	if !r.IsError || !strings.Contains(errText(r), "price_brl") {
		t.Fatalf("missing price must fail: %+v", errText(r))
	}
	r = call(t, cs, "add_transaction", map[string]any{"kind": "buy", "date": day, "amount": "0,1", "unit": "btc"}, nil)
	if !r.IsError {
		t.Fatal("schema must require price_brl")
	}
	// validation errors come back readable, with the MCP field name
	r = call(t, cs, "add_transaction", map[string]any{"kind": "buy", "date": "2999-01-01", "amount": "1", "unit": "sats", "price_brl": "1"}, nil)
	if !r.IsError || !strings.HasPrefix(errText(r), "date:") {
		t.Fatalf("future date: %q", errText(r))
	}

	var add AddOut
	r = call(t, cs, "add_transaction", map[string]any{
		"kind": "buy", "date": day, "amount": "0,1", "unit": "BTC", "price_brl": "500.000,00", "usd_brl_rate": "5", "note": "via claude",
	}, &add)
	if r.IsError {
		t.Fatal(errText(r))
	}
	c := add.Transaction
	if c.Sats != 10_000_000 || c.Kind != "buy" || c.PriceBRL != "500000.00" || c.TotalBRL != "50000.00" || c.USDBRLRate == nil || *c.USDBRLRate != "5.000000" {
		t.Fatalf("contribution: %+v", c)
	}
	if add.Summary.ProgressPercent != "10.0000" || *add.Summary.ValueBRL != "60000.00" || *add.Summary.PnLBRLPercent != "20.0000" {
		t.Fatalf("summary: %+v", add.Summary)
	}
	if len(add.NewMilestones) != 2 || len(*notified) != 1 {
		t.Fatalf("milestones %v, notified %d", add.NewMilestones, len(*notified))
	}

	call(t, cs, "add_transaction", map[string]any{"kind": "buy", "date": "2020-01-01", "amount": "1000", "unit": "sats", "price_brl": "0", "usd_brl_rate": "4"}, nil)

	var sum SummaryOut
	call(t, cs, "get_summary", map[string]any{}, &sum)
	if sum.TxCount != 2 || sum.TotalSats != 10_001_000 || sum.PriceStatus != "ok" || len(sum.MilestonesHit) != 2 {
		t.Fatalf("get_summary: %+v", sum)
	}

	var list ListOut
	call(t, cs, "list_contributions", map[string]any{}, &list)
	if list.Total != 2 || list.Contributions[0].Date != day {
		t.Fatalf("list: %+v", list)
	}
	call(t, cs, "list_contributions", map[string]any{"from": "2021-01-01"}, &list)
	if list.Total != 1 || list.Contributions[0].Note != "via claude" {
		t.Fatalf("list from: %+v", list)
	}
	call(t, cs, "list_contributions", map[string]any{"limit": 1}, &list)
	if list.Total != 2 || len(list.Contributions) != 1 {
		t.Fatalf("list limit: %+v", list)
	}
	if r := call(t, cs, "list_contributions", map[string]any{"to": "ontem"}, nil); !r.IsError {
		t.Fatal("bad date must fail")
	}

	// sale: over the holdings is refused, a valid one realizes profit
	r = call(t, cs, "add_transaction", map[string]any{"kind": "sell", "date": day, "amount": "1", "unit": "btc", "price_brl": "600000", "usd_brl_rate": "5"}, nil)
	if !r.IsError || !strings.Contains(errText(r), "saldo insuficiente") {
		t.Fatalf("oversell: %q", errText(r))
	}
	r = call(t, cs, "add_transaction", map[string]any{"kind": "swap", "date": day, "amount": "1", "unit": "btc", "price_brl": "1"}, nil)
	if !r.IsError {
		t.Fatal("bad kind must fail")
	}
	call(t, cs, "add_transaction", map[string]any{"kind": "sell", "date": day, "amount": "0,05", "unit": "btc", "price_brl": "600000", "usd_brl_rate": "5"}, &add)
	if add.Transaction.Kind != "sell" || add.Summary.RealizedBRL != "5002.50" || add.Summary.SellCount != 1 || add.Summary.SoldBTC != "0.05000000" {
		t.Fatalf("sale: %+v", add)
	}
	call(t, cs, "list_contributions", map[string]any{"kind": "sell"}, &list)
	if list.Total != 1 || list.Contributions[0].TotalBRL != "30000.00" {
		t.Fatalf("list sells: %+v", list)
	}
}

func TestImportTool(t *testing.T) {
	s, notified := start(t)
	cs := connect(t, s, "secret")
	items := []map[string]any{
		{"kind": "buy", "date": "2025-01-10", "amount": "0,2", "unit": "btc", "total_brl": "100.000,00", "usd_brl_rate": "6", "ref": "sheet:2"},
		{"kind": "sell", "date": "2025-02-10", "amount": "0,05", "unit": "btc", "price_brl": "600000", "usd_brl_rate": "6", "ref": "sheet:3"},
	}

	var out ImportOut
	call(t, cs, "import_transactions", map[string]any{"items": items, "dry_run": true}, &out)
	if !out.DryRun || out.Saved || out.Created != 2 || out.Summary == nil || out.Summary.TotalBTC != "0.15000000" || len(*notified) != 0 {
		t.Fatalf("dry run: %+v", out)
	}

	call(t, cs, "import_transactions", map[string]any{"items": items}, &out)
	if !out.Saved || out.Created != 2 || out.Summary.RealizedBRL != "5000.00" || len(*notified) != 1 || (*notified)[0].Count != 2 {
		t.Fatalf("import: %+v / %d", out, len(*notified))
	}

	call(t, cs, "import_transactions", map[string]any{"items": items}, &out)
	if out.Created != 0 || out.Skipped != 2 || len(out.SkippedRefs) != 2 {
		t.Fatalf("reimport: %+v", out)
	}

	// row errors: nothing saved, fields named as in the tool schema
	bad := []map[string]any{
		{"kind": "buy", "date": "2025-03-01", "amount": "1", "unit": "sats", "price_brl": "1", "total_brl": "1"},
		{"kind": "buy", "date": "2025-03-01", "amount": "1", "unit": "sats"},
		{"kind": "sell", "date": "2025-03-01", "amount": "9", "unit": "btc", "price_brl": "1"},
	}
	call(t, cs, "import_transactions", map[string]any{"items": bad}, &out)
	if out.Saved || len(out.Errors) != 1 || out.Errors[0].Row != 2 || out.Errors[0].Field != "price_brl" {
		t.Fatalf("missing price: %+v", out.Errors)
	}
	call(t, cs, "import_transactions", map[string]any{"items": []map[string]any{bad[0], bad[2]}}, &out)
	if out.Saved || len(out.Errors) != 1 || out.Errors[0].Row != 1 || out.Errors[0].Field != "price_brl" {
		t.Fatalf("price and total: %+v", out.Errors)
	}
	call(t, cs, "import_transactions", map[string]any{"items": []map[string]any{bad[2]}}, &out)
	if out.Saved || len(out.Errors) != 1 || out.Errors[0].Field != "amount" {
		t.Fatalf("oversell: %+v", out.Errors)
	}
	var sum SummaryOut
	call(t, cs, "get_summary", map[string]any{}, &sum)
	if sum.TxCount != 2 {
		t.Fatalf("nothing else may be saved: %+v", sum)
	}
}

func TestTokenRotationAndLifecycle(t *testing.T) {
	s, _ := start(t)
	connect(t, s, "secret")
	s.SetToken("new")
	c := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
	if _, err := c.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint: s.Status().URL, HTTPClient: &http.Client{Transport: authTransport{"secret"}}, MaxRetries: -1,
	}, nil); err == nil {
		t.Fatal("old token must be rejected")
	}
	connect(t, s, "new")

	// a second server on the same port reports the conflict
	other := New(s.Status().Addr, nil, nil, nil)
	if err := other.Start("x"); err == nil || !strings.Contains(other.Status().Error, "em uso") {
		t.Fatalf("port in use: %v / %+v", err, other.Status())
	}

	s.Stop()
	if s.Status().Running {
		t.Fatal("still running")
	}
	s.Stop() // idempotent
	if err := s.Start("new"); err != nil || !s.Status().Running {
		t.Fatalf("restart: %v", err)
	}
}

func TestPPMPercent(t *testing.T) {
	for in, want := range map[int64]string{0: "0.0000", 1_000_000: "100.0000", 123_456: "12.3456", -50_000: "-5.0000", 1: "0.0001"} {
		if got := ppmPercent(in); got != want {
			t.Errorf("%d: %q, want %q", in, got, want)
		}
	}
}
