package portfolio

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"twentyonem/internal/shared/money"
)

func TestAverageCostSale(t *testing.T) {
	r5 := money.Rate(5_000_000)
	day := func(d int) time.Time { return time.Date(2025, 1, d, 0, 0, 0, 0, time.UTC) }
	txs := []Transaction{
		{ID: "b1", Date: "2025-01-01", Sats: 10_000_000, PriceBRL: 50_000_000, USDBRLRate: &r5, CreatedAt: day(1)},                // R$ 50.000
		{ID: "b2", Date: "2025-02-01", Sats: 10_000_000, PriceBRL: 60_000_000, USDBRLRate: &r5, CreatedAt: day(2)},                // R$ 60.000
		{ID: "s1", Kind: KindSell, Date: "2025-03-01", Sats: 5_000_000, PriceBRL: 70_000_000, USDBRLRate: &r5, CreatedAt: day(3)}, // R$ 35.000
	}
	q := &Quote{BTCBRL: 80_000_000, BTCUSD: 16_000_000}
	s := mustCompute(t, txs, money.Sats(money.SatsPerBTC), q)

	// cost 110k for 0.2 BTC (avg 550k); sale of 0.05 writes off 27.5k
	if s.TotalSats != 15_000_000 || s.BoughtSats != 20_000_000 || s.SoldSats != 5_000_000 || s.SellCount != 1 || s.TxCount != 3 {
		t.Fatalf("amounts: %+v", s)
	}
	if s.CostBRL != 8_250_000 || *s.AvgPriceBRL != 55_000_000 {
		t.Fatalf("cost %d avg %d", s.CostBRL, *s.AvgPriceBRL)
	}
	if s.RealizedBRL != 750_000 || *s.RealizedUSD != 150_000 {
		t.Fatalf("realized %d / %d", s.RealizedBRL, *s.RealizedUSD)
	}
	if *s.CostUSD != 1_650_000 || *s.AvgPriceUSD != 11_000_000 {
		t.Fatalf("usd cost %d avg %d", *s.CostUSD, *s.AvgPriceUSD)
	}
	if *s.ValueBRL != 12_000_000 || *s.PnLBRL != 3_750_000 { // unrealized: 120k − 82.5k
		t.Fatalf("unrealized %d %d", *s.ValueBRL, *s.PnLBRL)
	}
	if s.ProgressPPM != 150_000 {
		t.Fatalf("progress %d", s.ProgressPPM)
	}

	// selling everything leaves nothing at cost and no average price
	all := append(slices.Clone(txs), Transaction{ID: "s2", Kind: KindSell, Date: "2025-04-01", Sats: 15_000_000, PriceBRL: 40_000_000, USDBRLRate: &r5})
	s = mustCompute(t, all, money.Sats(money.SatsPerBTC), q)
	if s.TotalSats != 0 || s.CostBRL != 0 || s.AvgPriceBRL != nil || s.RealizedBRL != 750_000+6_000_000-8_250_000 {
		t.Fatalf("sold out: %+v", s)
	}

	// a pending USD rate on a sale hides the USD realized result
	pending := slices.Clone(txs)
	pending[2].USDBRLRate = nil
	s = mustCompute(t, pending, money.Sats(money.SatsPerBTC), q)
	if s.RealizedUSD != nil || s.PendingRateCount != 1 || s.RealizedBRL != 750_000 {
		t.Fatalf("pending: %+v", s)
	}
}

func TestBalanceNeverNegative(t *testing.T) {
	txs := []Transaction{
		{ID: "b", Date: "2025-01-02", Sats: 100},
		{ID: "s", Kind: KindSell, Date: "2025-01-01", Sats: 50, PriceBRL: 1},
	}
	_, err := compute(txs, 1000, nil)
	var be *BalanceError
	if !errors.As(err, &be) || be.SaleID != "s" || be.Missing != 50 || !strings.Contains(be.Error(), "01/01/2025") {
		t.Fatalf("want balance error, got %v", err)
	}

	// same day: buys count before sales, whatever the registration order
	later := time.Now()
	sameDay := []Transaction{
		{ID: "s", Kind: KindSell, Date: "2025-01-01", Sats: 50, PriceBRL: 1, CreatedAt: later.Add(-time.Hour)},
		{ID: "b", Date: "2025-01-01", Sats: 100, CreatedAt: later},
	}
	if s := mustCompute(t, sameDay, 1000, nil); s.TotalSats != 50 {
		t.Fatalf("same day: %+v", s)
	}
	if got := timeline(sameDay); len(got) != 1 || got[0].DaySats != 50 || got[0].CumSats != 50 {
		t.Fatalf("timeline: %+v", got)
	}
}

func TestTimelineWithSales(t *testing.T) {
	txs := []Transaction{
		{Date: "2025-01-01", Sats: 100},
		{Kind: KindSell, Date: "2025-02-01", Sats: 30, PriceBRL: 1},
		{Date: "2025-03-01", Sats: 10},
	}
	want := []Point{{"2025-01-01", 100, 100}, {"2025-02-01", -30, 70}, {"2025-03-01", 10, 80}}
	if got := timeline(txs); !slices.Equal(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestServiceSales(t *testing.T) {
	s, st, _, _, _ := setup()
	buy, err := s.Add(ctx, TxInput{Date: "2026-11-01", Amount: "0,1", PriceBRL: "500.000"})
	if err != nil {
		t.Fatal(err)
	}

	var fe *FieldError
	// over the holdings → error on the amount field, nothing saved
	if _, err := s.Add(ctx, TxInput{Kind: "sell", Date: "2026-11-02", Amount: "0,2", PriceBRL: "600.000"}); !errors.As(err, &fe) || fe.Field != "amount" || !strings.Contains(fe.Msg, "saldo insuficiente") {
		t.Fatalf("oversell: %v", err)
	}
	// a sale needs a price; kind must be valid
	if _, err := s.Add(ctx, TxInput{Kind: "sell", Date: "2026-11-02", Amount: "0,05", PriceBRL: "0"}); !errors.As(err, &fe) || fe.Field != "priceBrl" {
		t.Fatalf("free sale: %v", err)
	}
	if _, err := s.Add(ctx, TxInput{Kind: "send", Date: "2026-11-02", Amount: "1", PriceBRL: "1"}); !errors.As(err, &fe) || fe.Field != "kind" {
		t.Fatalf("kind: %v", err)
	}
	if len(st.st.Transactions) != 1 {
		t.Fatalf("nothing should be saved: %d", len(st.st.Transactions))
	}

	// total instead of price: R$ 30.000 for 0,05 BTC → R$ 600.000 per BTC
	sale, err := s.Add(ctx, TxInput{Kind: "SELL", Date: "2026-11-02", Amount: "0,05", TotalBRL: "30.000,00", Ref: "planilha:7"})
	if err != nil {
		t.Fatal(err)
	}
	if sale.Transaction.PriceBRL != 60_000_000 || !sale.Transaction.IsSell() || sale.Summary.RealizedBRL != 500_000 || sale.Transaction.Ref != "planilha:7" {
		t.Fatalf("sale: %+v / %+v", sale.Transaction, sale.Summary)
	}
	if _, err := s.Add(ctx, TxInput{Date: "2026-11-03", Amount: "1", Unit: "sats", PriceBRL: "1", Ref: "planilha:7"}); !errors.As(err, &fe) || fe.Field != "ref" {
		t.Fatalf("duplicate ref: %v", err)
	}
	if _, err := s.Add(ctx, TxInput{Date: "2026-11-03", Amount: "1", Unit: "sats", PriceBRL: "1", TotalBRL: "1"}); !errors.As(err, &fe) || fe.Field != "priceBrl" {
		t.Fatalf("price and total: %v", err)
	}

	// the buy backs the sale: deleting it or shrinking it is refused
	var be *BalanceError
	if _, err := s.Delete(buy.Transaction.ID); !errors.As(err, &be) || be.SaleID != sale.Transaction.ID {
		t.Fatalf("delete backing buy: %v", err)
	}
	if _, err := s.Update(ctx, buy.Transaction.ID, TxInput{Date: "2026-11-01", Amount: "0,01", PriceBRL: "500.000"}); !errors.As(err, &be) {
		t.Fatalf("shrink backing buy: %v", err)
	}
	// editing the sale above the holdings points at its own amount
	if _, err := s.Update(ctx, sale.Transaction.ID, TxInput{Kind: "sell", Date: "2026-11-02", Amount: "1", PriceBRL: "600.000"}); !errors.As(err, &fe) || fe.Field != "amount" {
		t.Fatalf("grow sale: %v", err)
	}
	// a valid edit keeps the ref
	upd, err := s.Update(ctx, sale.Transaction.ID, TxInput{Kind: "sell", Date: "2026-11-02", Amount: "0,04", PriceBRL: "600.000"})
	if err != nil || upd.Transaction.Ref != "planilha:7" {
		t.Fatalf("edit sale: %v %+v", err, upd.Transaction)
	}
	// deleting the sale first, then the buy, works
	if _, err := s.Delete(sale.Transaction.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Delete(buy.Transaction.ID); err != nil {
		t.Fatal(err)
	}
}

func TestSaleDoesNotRecelebrate(t *testing.T) {
	s, _, _, _, _ := setup()
	r, _ := s.Add(ctx, TxInput{Date: "2026-11-01", Amount: "0,5", PriceBRL: "1"})
	if !slices.Equal(r.NewMilestones, []int{1, 10, 25, 50}) {
		t.Fatalf("first: %v", r.NewMilestones)
	}
	r, _ = s.Add(ctx, TxInput{Kind: "sell", Date: "2026-11-02", Amount: "0,3", PriceBRL: "1"})
	if len(r.NewMilestones) != 0 || r.Summary.Milestones[2].Reached {
		t.Fatalf("after sale: %+v", r)
	}
	r, _ = s.Add(ctx, TxInput{Date: "2026-11-03", Amount: "0,1", PriceBRL: "1"}) // back to 30 %
	if len(r.NewMilestones) != 0 || !r.Summary.Milestones[2].Reached {
		t.Fatalf("recovered 25 %% must not celebrate again: %v", r.NewMilestones)
	}
}
