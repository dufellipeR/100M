package portfolio

import (
	"errors"
	"testing"
	"time"
)

func TestImport(t *testing.T) {
	s, st, fx, _, _ := setup()
	rows := []TxInput{
		{Kind: "buy", Date: "2026-10-01", Amount: "0,2", PriceBRL: "500.000", Ref: "x:1"},
		{Kind: "sell", Date: "2026-10-01", Amount: "0,05", TotalBRL: "30.000", Ref: "x:2"},               // same day as the buy
		{Kind: "buy", Date: "2020-05-01", Amount: "10000", Unit: "sats", PriceBRL: "50.000", Ref: "x:3"}, // > 365 days: pending, not fetched
		{Kind: "buy", Date: "2026-10-01", Amount: "1000", Unit: "sats", PriceBRL: "0", Ref: "x:4"},       // free
		{Kind: "buy", Date: "2026-11-01", Amount: "0,01", PriceBRL: "550.000", Rate: "5,5", Ref: "x:5"},  // manual rate
	}

	// dry run: nothing saved, nothing fetched, summary of the outcome
	dry, err := s.Import(ctx, rows, true)
	if err != nil || !dry.DryRun || dry.Created != 5 || len(dry.Errors) != 0 || dry.Change != nil || dry.RateWarnings != 3 {
		t.Fatalf("dry run: %+v %v", dry, err)
	}
	if dry.Summary.TotalSats != 16_011_000 || len(st.st.Transactions) != 0 || len(fx.days) != 0 {
		t.Fatalf("dry run side effects: %+v / %d / %d", dry.Summary, len(st.st.Transactions), len(fx.days))
	}

	res, err := s.Import(ctx, rows, false)
	if err != nil || res.Created != 5 || res.Change == nil || res.RateWarnings != 1 {
		t.Fatalf("import: %+v %v", res, err)
	}
	// realized: R$ 30.000 − 0,05 × avg cost (R$ 100.005 / 0,20011 BTC) = R$ 5.012,49
	// one distinct day fetched (2026-10-01, cached for the sale), old day skipped
	if len(fx.days) != 1 || len(st.st.Transactions) != 5 {
		t.Fatalf("fx days %v, saved %d", fx.days, len(st.st.Transactions))
	}
	if res.Summary.SellCount != 1 || res.Summary.RealizedBRL != 501_249 || len(res.Change.NewMilestones) != 2 {
		t.Fatalf("summary: %+v / %v", res.Summary, res.Change.NewMilestones)
	}

	// importing the same sheet again creates nothing
	again, err := s.Import(ctx, append(rows, TxInput{Date: "2026-11-02", Amount: "0,001", PriceBRL: "1", Rate: "5"}), false)
	if err != nil || again.Created != 1 || again.Skipped != 5 || len(st.st.Transactions) != 6 {
		t.Fatalf("reimport: %+v %v", again, err)
	}
}

func TestImportAllOrNothing(t *testing.T) {
	s, st, _, _, _ := setup()
	rows := []TxInput{
		{Date: "2026-10-01", Amount: "0,1", PriceBRL: "1"},
		{Date: "data ruim", Amount: "0,1", PriceBRL: "1"},
		{Kind: "sell", Date: "2026-10-02", Amount: "0,1", PriceBRL: "0"},
	}
	res, err := s.Import(ctx, rows, false)
	if err != nil || len(res.Errors) != 2 || res.Errors[0].Row != 2 || res.Errors[0].Field != "date" || res.Errors[1].Row != 3 || res.Created != 0 {
		t.Fatalf("row errors: %+v %v", res, err)
	}
	// oversell is reported on its row
	res, _ = s.Import(ctx, []TxInput{
		{Date: "2026-10-01", Amount: "0,1", PriceBRL: "1"},
		{Kind: "sell", Date: "2026-09-01", Amount: "0,05", PriceBRL: "1"},
	}, false)
	if len(res.Errors) != 1 || res.Errors[0].Row != 2 || res.Errors[0].Field != "amount" {
		t.Fatalf("oversell: %+v", res.Errors)
	}
	if len(st.st.Transactions) != 0 {
		t.Fatal("nothing may be saved")
	}
	if _, err := s.Import(ctx, nil, false); !errors.Is(err, ErrImportEmpty) {
		t.Fatal(err)
	}
	if _, err := s.Import(ctx, make([]TxInput, MaxImportRows+1), false); !errors.Is(err, ErrImportTooLarge) {
		t.Fatal(err)
	}
	// duplicate refs inside one batch: the second is skipped
	res, _ = s.Import(ctx, []TxInput{
		{Date: "2026-10-01", Amount: "1", Unit: "sats", PriceBRL: "0", Ref: "a"},
		{Date: "2026-10-01", Amount: "1", Unit: "sats", PriceBRL: "0", Ref: "a"},
	}, false)
	if res.Created != 1 || res.Skipped != 1 {
		t.Fatalf("batch dup: %+v", res)
	}
}

func TestImportFXBudgetStopsOnError(t *testing.T) {
	s, _, fx, _, _ := setup()
	var rows []TxInput
	for d := 1; d <= 30; d++ {
		rows = append(rows, TxInput{Date: time.Date(2026, 10, d, 0, 0, 0, 0, time.UTC).Format(dateLayout), Amount: "1", Unit: "sats", PriceBRL: "1"})
	}
	res, err := s.Import(ctx, rows, false)
	if err != nil || len(fx.days) != importFXBudget || res.RateWarnings != 30-importFXBudget {
		t.Fatalf("budget: fetched %d, pending %d, %v", len(fx.days), res.RateWarnings, err)
	}

	s2, _, fx2, _, _ := setup()
	fx2.err = errors.New("429")
	res, _ = s2.Import(ctx, rows[:5], false)
	if len(fx2.days) != 1 || res.RateWarnings != 5 {
		t.Fatalf("stop on error: fetched %d, pending %d", len(fx2.days), res.RateWarnings)
	}
}
