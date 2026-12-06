package portfolio

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"twentyonem/internal/shared/money"
)

const (
	// MaxImportRows caps one import call.
	MaxImportRows = 2000
	// importFXBudget is how many distinct days one import may fetch from the
	// FX provider; the rest stays pending (keeps clear of rate limits).
	importFXBudget = 25
	// fxWindow mirrors the provider's history window: older days are not
	// even requested (pricing.HistoryWindow).
	fxWindow = 365 * 24 * time.Hour
)

var (
	ErrImportEmpty    = errors.New("nenhuma transação para importar")
	ErrImportTooLarge = fmt.Errorf("máximo de %d transações por importação", MaxImportRows)
	ErrImportConflict = errors.New("o cofre mudou durante a importação; tente de novo")
)

// RowError is a validation error of one import row (Row counts from 1;
// 0 means an existing transaction).
type RowError struct {
	Row   int    `json:"row"`
	Field string `json:"field"`
	Msg   string `json:"msg"`
}

// ImportResult reports an import. When Errors is not empty nothing was saved.
type ImportResult struct {
	DryRun       bool          `json:"dryRun"`
	Created      int           `json:"created"`
	Skipped      int           `json:"skipped"` // ref already present
	SkippedRefs  []string      `json:"skippedRefs"`
	Errors       []RowError    `json:"errors"`
	RateWarnings int           `json:"rateWarnings"` // rows left with the USD rate pending
	Summary      *Summary      `json:"summary"`      // state after the import (also on dry run)
	Change       *ChangeResult `json:"change"`       // nil on dry run or errors
}

// Import adds many buys and sales at once, all or nothing. Rows whose Ref
// already exists (in the vault or earlier in the batch) are skipped, so the
// same spreadsheet can be imported again safely. With dryRun nothing is
// saved and no USD rate is fetched.
func (s *Service) Import(ctx context.Context, rows []TxInput, dryRun bool) (ImportResult, error) {
	res := ImportResult{DryRun: dryRun, SkippedRefs: []string{}, Errors: []RowError{}}
	if len(rows) == 0 {
		return res, ErrImportEmpty
	}
	if len(rows) > MaxImportRows {
		return res, ErrImportTooLarge
	}

	st, err := s.store.Load()
	if err != nil {
		return res, err
	}
	seen := map[string]bool{}
	for _, t := range st.Transactions {
		if t.Ref != "" {
			seen[t.Ref] = true
		}
	}

	now := s.now().UTC()
	var fresh []Transaction
	rowOf := map[string]int{} // tx id → row
	manual := map[string]string{}
	for i, in := range rows {
		tx, err := s.parse(in)
		if err != nil {
			var fe *FieldError
			if errors.As(err, &fe) {
				res.Errors = append(res.Errors, RowError{Row: i + 1, Field: fe.Field, Msg: fe.Msg})
				continue
			}
			return res, err
		}
		if tx.Ref != "" && seen[tx.Ref] {
			res.Skipped++
			res.SkippedRefs = append(res.SkippedRefs, tx.Ref)
			continue
		}
		if tx.Ref != "" {
			seen[tx.Ref] = true
		}
		tx.ID = uuid.Must(uuid.NewV7()).String()
		// keep the row order for same-day trades
		tx.CreatedAt = now.Add(time.Duration(i) * time.Microsecond)
		tx.UpdatedAt = tx.CreatedAt
		rowOf[tx.ID] = i + 1
		manual[tx.ID] = in.Rate
		fresh = append(fresh, tx)
	}
	if len(res.Errors) > 0 {
		return res, nil
	}

	all := slices.Concat(st.Transactions, fresh)
	if rerr := balanceRowError(all, rowOf); rerr != nil {
		res.Errors = append(res.Errors, *rerr)
		return res, nil
	}
	res.Created = len(fresh)

	if dryRun {
		for _, tx := range fresh {
			if manual[tx.ID] == "" && tx.PriceBRL > 0 {
				res.RateWarnings++ // would be fetched or left pending
			}
		}
		sum, err := s.summarize(State{Transactions: all})
		if err != nil {
			return res, err
		}
		res.Summary = &sum
		return res, nil
	}
	if len(fresh) == 0 {
		sum, err := s.summarize(st)
		res.Summary = &sum
		return res, err
	}

	b := fxBatch{s: s, left: importFXBudget, cache: map[string]money.Rate{}}
	for i := range fresh {
		if !b.resolve(ctx, &fresh[i], manual[fresh[i].ID]) {
			res.RateWarnings++
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	cur, err := s.store.Load()
	if err != nil {
		return res, err
	}
	for _, t := range cur.Transactions { // a concurrent add may have taken a ref
		if t.Ref != "" && containsRef(fresh, t.Ref) {
			return res, ErrImportConflict
		}
	}
	cur.Transactions = append(cur.Transactions, fresh...)
	if rerr := balanceRowError(cur.Transactions, rowOf); rerr != nil {
		return res, ErrImportConflict
	}
	warning := ""
	if res.RateWarnings > 0 {
		warning = fmt.Sprintf("%d transações ficaram com a cotação USD/BRL pendente. Você pode informá-las editando cada uma.", res.RateWarnings)
	}
	change, err := s.commit(cur, fresh[len(fresh)-1], warning)
	if err != nil {
		return res, err
	}
	res.Change, res.Summary = &change, &change.Summary
	return res, nil
}

// balanceRowError replays txs and maps a negative balance to the import row
// of the failing sale (row 0 when it is an existing transaction).
func balanceRowError(txs []Transaction, rowOf map[string]int) *RowError {
	_, err := replay(txs)
	var be *BalanceError
	if !errors.As(err, &be) {
		return nil
	}
	msg := be.Error()
	if rowOf[be.SaleID] == 0 {
		msg += " (venda já cadastrada, afetada pelas linhas importadas)"
	}
	return &RowError{Row: rowOf[be.SaleID], Field: "amount", Msg: msg}
}

func containsRef(txs []Transaction, ref string) bool {
	for _, t := range txs {
		if t.Ref == ref {
			return true
		}
	}
	return false
}

// fxBatch resolves USD rates for an import with a budget of distinct days;
// it stops fetching after the first provider error (e.g. rate limit).
type fxBatch struct {
	s       *Service
	left    int
	stopped bool
	cache   map[string]money.Rate
}

// resolve sets tx's rate and reports whether it is known (or not needed).
func (b *fxBatch) resolve(ctx context.Context, tx *Transaction, manual string) bool {
	if manual != "" {
		b.s.resolveRate(ctx, tx, manual) // validated in parse; never fails
		return true
	}
	tx.USDBRLRate, tx.RateSource = nil, ""
	if tx.PriceBRL == 0 {
		return true
	}
	if r, ok := b.cache[tx.Date]; ok {
		tx.USDBRLRate, tx.RateSource = &r, RateSourceCoinGecko
		return true
	}
	day, _ := time.Parse(dateLayout, tx.Date)
	if b.s.fx == nil || b.stopped || b.left == 0 || b.s.now().Sub(day) > fxWindow {
		return false
	}
	b.left--
	fctx, cancel := context.WithTimeout(ctx, fxTimeout)
	defer cancel()
	r, err := b.s.fx.HistoricalUSDBRL(fctx, day)
	if err != nil {
		b.stopped = true
		return false
	}
	b.cache[tx.Date] = r
	tx.USDBRLRate, tx.RateSource = &r, RateSourceCoinGecko
	return true
}
