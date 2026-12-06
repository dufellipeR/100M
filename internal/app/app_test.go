package app

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"twentyonem/internal/app/services"
	"twentyonem/internal/modules/portfolio"
	"twentyonem/internal/modules/pricing"
	"twentyonem/internal/modules/vault"
	"twentyonem/internal/platform/crypto"
	"twentyonem/internal/shared/money"
)

type stubProvider struct{}

func (stubProvider) Spot(context.Context) (pricing.Quote, error) {
	return pricing.Quote{BTCBRL: 60_000_000, BTCUSD: 11_000_000}, nil
}
func (stubProvider) HistoricalUSDBRL(context.Context, time.Time) (money.Rate, error) {
	return 5_000_000, nil
}

func TestWiredFlow(t *testing.T) {
	ctx := context.Background()
	v, _ := vault.New(vault.Options{
		Path:   filepath.Join(t.TempDir(), "vault.21m"),
		Params: crypto.KDFParams{MemoryKiB: 64, Iterations: 1, Parallelism: 1},
	})
	m := Wire(v, stubProvider{})

	if _, err := m.Portfolio.Summary(); !errors.Is(err, vault.ErrLocked) {
		t.Fatalf("locked vault should refuse reads, got %v", err)
	}
	if err := v.Create("senha-de-teste"); err != nil {
		t.Fatal(err)
	}

	if st, _ := m.Pricing.Refresh(ctx); st.State != pricing.StateOK {
		t.Fatalf("refresh: %+v", st)
	}
	day := time.Now().AddDate(0, -1, 0).Format("2006-01-02")
	res, err := m.Portfolio.Add(ctx, portfolio.TxInput{Date: day, Amount: "0.1", PriceBRL: "500.000,00"})
	if err != nil {
		t.Fatal(err)
	}
	s := res.Summary
	if s.ProgressPPM != 100_000 || *s.ValueBRL != 6_000_000 || *s.PnLBRL != 1_000_000 || *s.CostUSD != 1_000_000 {
		t.Fatalf("summary: %+v", s)
	}

	if _, err := m.Settings.SetGoalBTC("0,1"); err != nil {
		t.Fatal(err)
	}
	if err := m.Portfolio.ResetMilestones(); err != nil {
		t.Fatal(err)
	}

	// everything survives lock/unlock
	v.Lock()
	if err := v.Unlock("senha-de-teste"); err != nil {
		t.Fatal(err)
	}
	s, _ = m.Portfolio.Summary()
	if s.GoalSats != 10_000_000 || s.ProgressPPM != 1_000_000 || !s.HasPrice {
		t.Fatalf("after reopen: %+v", s)
	}
}

func TestClassify(t *testing.T) {
	cases := map[error]string{
		vault.ErrDecrypt:                       "wrong_password",
		&portfolio.FieldError{Field: "amount"}: "validation",
		errors.New("disk on fire"):             "internal",
	}
	for err, want := range cases {
		var p ErrorPayload
		_ = json.Unmarshal(marshalError(err), &p)
		if p.Code != want {
			t.Errorf("%v → %s, want %s", err, p.Code, want)
		}
	}
}

func TestMCPLifecycle(t *testing.T) {
	v, _ := vault.New(vault.Options{
		Path:   filepath.Join(t.TempDir(), "vault.21m"),
		Params: crypto.KDFParams{MemoryKiB: 64, Iterations: 1, Parallelism: 1},
	})
	m := Wire(v, stubProvider{})
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := ln.Addr().String()
	ln.Close()
	mc := newMCPControl(m, addr, func(PortfolioChanged) {})
	vs := &services.VaultService{V: v, OnChange: mc.Sync}
	ss := &services.SettingsService{S: m.Settings, P: m.Portfolio, MCP: mc}
	t.Cleanup(vs.Lock)

	if err := vs.Create("senha-de-teste"); err != nil {
		t.Fatal(err)
	}
	if st := ss.MCPStatus(); st.Enabled || st.Running || st.Command != "" {
		t.Fatalf("must start disabled: %+v", st)
	}
	st, err := ss.SetMCPEnabled(true)
	if err != nil || !st.Running || !strings.Contains(st.Command, "http://"+addr+"/mcp") {
		t.Fatalf("enable: %+v %v", st, err)
	}
	first := st.Command
	if st, _ = ss.RotateMCPToken(); st.Command == first || !st.Running {
		t.Fatalf("rotate: %+v", st)
	}

	vs.Lock()
	if mc.srv.Status().Running {
		t.Fatal("lock must stop the server")
	}
	if err := vs.Unlock("senha-de-teste"); err != nil || !mc.srv.Status().Running {
		t.Fatalf("unlock must restart the server: %v", err)
	}
	if st, _ = ss.SetMCPEnabled(false); st.Running || st.Command != "" {
		t.Fatalf("disable: %+v", st)
	}
}
