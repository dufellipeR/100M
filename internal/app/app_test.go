package app

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"
	"time"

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
