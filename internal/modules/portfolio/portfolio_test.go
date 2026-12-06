package portfolio

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"twentyonem/internal/shared/money"
)

// --- fakes ---------------------------------------------------------------

type memStore struct{ st State }

func (m *memStore) Load() (State, error) {
	st := m.st
	st.Transactions = slices.Clone(m.st.Transactions)
	st.CelebratedMilestones = slices.Clone(m.st.CelebratedMilestones)
	return st, nil
}
func (m *memStore) Save(s State) error { m.st = s; return nil }

type fakeFX struct {
	rate money.Rate
	err  error
	days []time.Time
}

func (f *fakeFX) HistoricalUSDBRL(_ context.Context, d time.Time) (money.Rate, error) {
	f.days = append(f.days, d)
	return f.rate, f.err
}

type goal money.Sats

func (g *goal) Goal() (money.Sats, error) { return money.Sats(*g), nil }

type prices struct{ q *Quote }

func (p *prices) Latest() (*Quote, error) { return p.q, nil }

func setup() (*Service, *memStore, *fakeFX, *goal, *prices) {
	st, fx, g, p := &memStore{}, &fakeFX{rate: 5_000_000}, goal(money.SatsPerBTC), &prices{}
	s := New(st, fx, &g, p)
	s.now = func() time.Time { return time.Date(2026, 12, 5, 15, 0, 0, 0, time.UTC) }
	return s, st, fx, &g, p
}

var ctx = context.Background()

// --- tests ---------------------------------------------------------------

func TestAddValidation(t *testing.T) {
	s, _, _, _, _ := setup()
	cases := []struct {
		in    TxInput
		field string
	}{
		{TxInput{Date: "2026-13-01", Amount: "0.1", PriceBRL: "400.000"}, "date"},
		{TxInput{Date: "2026-12-06", Amount: "0.1", PriceBRL: "400.000"}, "date"},
		{TxInput{Date: "2008-12-31", Amount: "0.1", PriceBRL: "400.000"}, "date"},
		{TxInput{Date: "2026-01-01", Amount: "0", PriceBRL: "400.000"}, "amount"},
		{TxInput{Date: "2026-01-01", Amount: "0.000000001", PriceBRL: "400.000"}, "amount"},
		{TxInput{Date: "2026-01-01", Amount: "10", Unit: "eth"}, "unit"},
		{TxInput{Date: "2026-01-01", Amount: "0.1", PriceBRL: "-5"}, "priceBrl"},
		{TxInput{Date: "2026-01-01", Amount: "0.1", PriceBRL: "400.000", Rate: "abc"}, "rate"},
	}
	for _, c := range cases {
		_, err := s.Add(ctx, c.in)
		var fe *FieldError
		if !errors.As(err, &fe) || fe.Field != c.field {
			t.Errorf("%+v: want field %s, got %v", c.in, c.field, err)
		}
	}
}

func TestAddResolvesRate(t *testing.T) {
	s, _, fx, _, _ := setup()
	res, err := s.Add(ctx, TxInput{Date: "2025-03-14", Amount: "0.01", PriceBRL: "500.000,00"})
	if err != nil {
		t.Fatal(err)
	}
	tx := res.Transaction
	if tx.Sats != 1_000_000 || tx.PriceBRL != 50_000_000 || tx.Paid() != 500_000 || tx.ID == "" {
		t.Fatalf("bad tx %+v", tx)
	}
	if tx.USDBRLRate == nil || *tx.USDBRLRate != 5_000_000 || tx.RateSource != RateSourceCoinGecko {
		t.Fatalf("rate not resolved: %+v", tx)
	}
	if len(fx.days) != 1 || fx.days[0].Format(dateLayout) != "2025-03-14" {
		t.Fatalf("fx asked for %v", fx.days)
	}
	if res.RateWarning != "" {
		t.Fatalf("unexpected warning %q", res.RateWarning)
	}
	// 1 % milestone crossed exactly at 0.01 BTC
	if !slices.Equal(res.NewMilestones, []int{1}) {
		t.Fatalf("milestones %v", res.NewMilestones)
	}
}

func TestAddManualRateAndPending(t *testing.T) {
	s, _, fx, _, _ := setup()
	res, err := s.Add(ctx, TxInput{Date: "2020-01-01", Amount: "1000", Unit: "sats", PriceBRL: "1.000.000", Rate: "4,02"})
	if err != nil {
		t.Fatal(err)
	}
	if *res.Transaction.USDBRLRate != 4_020_000 || res.Transaction.RateSource != RateSourceManual || len(fx.days) != 0 {
		t.Fatalf("manual rate not used: %+v", res.Transaction)
	}

	fx.err = errors.New("fora do alcance")
	res, err = s.Add(ctx, TxInput{Date: "2019-01-01", Amount: "1000", Unit: "sats", PriceBRL: "1.000.000"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Transaction.USDBRLRate != nil || res.RateWarning == "" {
		t.Fatalf("expected pending rate + warning: %+v %q", res.Transaction, res.RateWarning)
	}
	if res.Summary.PendingRateCount != 1 || res.Summary.CostUSD != nil {
		t.Fatalf("summary should flag pending USD: %+v", res.Summary)
	}

	// free sats never need a rate
	fx.days = nil
	res, _ = s.Add(ctx, TxInput{Date: "2024-01-01", Amount: "500", Unit: "sats", PriceBRL: "0"})
	if len(fx.days) != 0 || res.RateWarning != "" {
		t.Fatal("free sats should not fetch a rate")
	}
}

func TestMilestonesCelebrateOnce(t *testing.T) {
	s, st, _, g, _ := setup()
	r1, _ := s.Add(ctx, TxInput{Date: "2026-01-01", Amount: "0.3", PriceBRL: "0"})
	if !slices.Equal(r1.NewMilestones, []int{1, 10, 25}) {
		t.Fatalf("got %v", r1.NewMilestones)
	}
	r2, _ := s.Add(ctx, TxInput{Date: "2026-01-02", Amount: "0.001", PriceBRL: "0"})
	if len(r2.NewMilestones) != 0 {
		t.Fatalf("re-celebrated: %v", r2.NewMilestones)
	}
	// deleting and re-adding does not celebrate again
	_, _ = s.Delete(r1.Transaction.ID)
	r3, _ := s.Add(ctx, TxInput{Date: "2026-01-03", Amount: "0.3", PriceBRL: "0"})
	if len(r3.NewMilestones) != 0 {
		t.Fatalf("re-celebrated after delete: %v", r3.NewMilestones)
	}
	// lowering the goal + reset → reached milestones silently marked
	*g = goal(money.Sats(40_000_000)) // 0.4 BTC; we hold 0.301
	if err := s.ResetMilestones(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(st.st.CelebratedMilestones, []int{1, 10, 25, 50, 75}) {
		t.Fatalf("got %v", st.st.CelebratedMilestones)
	}
	r4, _ := s.Add(ctx, TxInput{Date: "2026-01-04", Amount: "0.1", PriceBRL: "0"})
	if !slices.Equal(r4.NewMilestones, []int{100}) {
		t.Fatalf("got %v", r4.NewMilestones)
	}
}

func TestUpdateAndDelete(t *testing.T) {
	s, _, fx, _, _ := setup()
	r, _ := s.Add(ctx, TxInput{Date: "2025-05-01", Amount: "0.001", PriceBRL: "500.000"})
	id := r.Transaction.ID

	// same date → keeps rate, no new fetch
	fx.days = nil
	u, err := s.Update(ctx, id, TxInput{Date: "2025-05-01", Amount: "0.002", PriceBRL: "500.000", Note: "corrigido"})
	if err != nil {
		t.Fatal(err)
	}
	if len(fx.days) != 0 || u.Transaction.USDBRLRate == nil || u.Transaction.CreatedAt != r.Transaction.CreatedAt {
		t.Fatalf("update lost data: %+v", u.Transaction)
	}
	if u.Summary.TotalSats != 200_000 || u.Summary.CostBRL != 100_000 {
		t.Fatalf("summary %+v", u.Summary)
	}
	// new date → refetch
	_, _ = s.Update(ctx, id, TxInput{Date: "2025-06-01", Amount: "0.002", PriceBRL: "500.000"})
	if len(fx.days) != 1 {
		t.Fatal("rate not refetched on date change")
	}
	if _, err := s.Update(ctx, "nope", TxInput{Date: "2025-06-01", Amount: "1", PriceBRL: "400.000"}); !errors.Is(err, ErrTxNotFound) {
		t.Fatalf("got %v", err)
	}
	sum, err := s.Delete(id)
	if err != nil || sum.TxCount != 0 {
		t.Fatalf("%+v %v", sum, err)
	}
	if _, err := s.Delete(id); !errors.Is(err, ErrTxNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestCompute(t *testing.T) {
	r5 := money.Rate(5_000_000) // 5 BRL per USD
	txs := []Transaction{
		{Date: "2025-01-01", Sats: 10_000_000, PriceBRL: 50_000_000, USDBRLRate: &r5}, // 0.1 BTC at R$ 500k → R$ 50.000
		{Date: "2025-02-01", Sats: 10_000_000, PriceBRL: 50_000_000, USDBRLRate: &r5}, // 0.1 BTC at R$ 500k → R$ 50.000
		{Date: "2025-03-01", Sats: 5_000_000, PriceBRL: 0},                            // free 0.05 BTC
	}
	q := &Quote{BTCBRL: 60_000_000, BTCUSD: 11_000_000, FetchedAt: time.Now()} // R$ 600k, US$ 110k

	s := mustCompute(t, txs, money.Sats(money.SatsPerBTC), q)

	if s.TotalSats != 25_000_000 || s.ProgressPPM != 250_000 {
		t.Fatalf("progress: %+v", s)
	}
	if s.CostBRL != 10_000_000 || *s.CostUSD != 2_000_000 {
		t.Fatalf("cost: %d %d", s.CostBRL, *s.CostUSD)
	}
	if *s.AvgPriceBRL != 40_000_000 || *s.AvgPriceUSD != 8_000_000 { // R$ 400k / US$ 80k
		t.Fatalf("avg: %d %d", *s.AvgPriceBRL, *s.AvgPriceUSD)
	}
	if *s.ValueBRL != 15_000_000 || *s.PnLBRL != 5_000_000 || *s.PnLBRLPPM != 500_000 { // +50 %
		t.Fatalf("pnl brl: %d %d %d", *s.ValueBRL, *s.PnLBRL, *s.PnLBRLPPM)
	}
	if *s.ValueUSD != 2_750_000 || *s.PnLUSD != 750_000 || *s.PnLUSDPPM != 375_000 { // +37.5 %
		t.Fatalf("pnl usd: %d %d %d", *s.ValueUSD, *s.PnLUSD, *s.PnLUSDPPM)
	}
	if !s.Milestones[2].Reached || s.Milestones[3].Reached { // 25 reached, 50 not
		t.Fatalf("milestones: %+v", s.Milestones)
	}

	// no price → no value numbers, still progress
	s = mustCompute(t, txs, money.Sats(money.SatsPerBTC), nil)
	if s.HasPrice || s.ValueBRL != nil || s.TotalSats == 0 {
		t.Fatalf("no-price summary: %+v", s)
	}
	// only free sats → no pnl %
	s = mustCompute(t, txs[2:], money.Sats(money.SatsPerBTC), q)
	if s.PnLBRLPPM != nil || *s.PnLBRL != 3_000_000 || *s.AvgPriceBRL != 0 {
		t.Fatalf("free sats: %+v", s)
	}
	// over the goal
	s = mustCompute(t, append(txs, Transaction{Date: "2025-04-01", Sats: 100_000_000}), money.Sats(money.SatsPerBTC), q)
	if s.ProgressPPM != 1_250_000 {
		t.Fatalf("over goal: %+v", s)
	}
}

func TestTimeline(t *testing.T) {
	txs := []Transaction{
		{Date: "2025-03-01", Sats: 3},
		{Date: "2025-01-01", Sats: 1},
		{Date: "2025-03-01", Sats: 4},
		{Date: "2025-02-01", Sats: 2},
	}
	got := timeline(txs)
	want := []Point{{"2025-01-01", 1, 1}, {"2025-02-01", 2, 3}, {"2025-03-01", 7, 10}}
	if !slices.Equal(got, want) {
		t.Fatalf("got %+v", got)
	}
	if len(timeline(nil)) != 0 {
		t.Fatal("empty timeline should be empty")
	}
}

func TestListOrder(t *testing.T) {
	s, _, _, _, _ := setup()
	_, _ = s.Add(ctx, TxInput{Date: "2025-01-01", Amount: "0.001", PriceBRL: "0"})
	_, _ = s.Add(ctx, TxInput{Date: "2025-06-01", Amount: "0.002", PriceBRL: "0"})
	l, _ := s.List()
	if len(l) != 2 || l[0].Date != "2025-06-01" {
		t.Fatalf("got %+v", l)
	}
}

func mustCompute(t *testing.T, txs []Transaction, goal money.Sats, q *Quote) Summary {
	t.Helper()
	s, err := compute(txs, goal, q)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
