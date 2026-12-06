package portfolio

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"twentyonem/internal/shared/money"
)

const (
	dateLayout   = "2006-01-02"
	maxNoteRunes = 280
	maxRefLen    = 200
	fxTimeout    = 15 * time.Second
)

// genesis is the first possible day to own bitcoin.
var genesis = time.Date(2009, 1, 3, 0, 0, 0, 0, time.UTC)

// FieldError is a validation error tied to one input field.
type FieldError struct {
	Field string
	Msg   string
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Msg }

var ErrTxNotFound = errors.New("aporte não encontrado")

// Service implements the portfolio use cases.
type Service struct {
	mu     sync.Mutex
	store  Store
	fx     FXResolver
	goal   GoalSource
	prices PriceSource
	now    func() time.Time
}

// New wires the service with its ports. fx may be nil (rates stay pending).
func New(store Store, fx FXResolver, goal GoalSource, prices PriceSource) *Service {
	return &Service{store: store, fx: fx, goal: goal, prices: prices, now: time.Now}
}

// List returns all contributions, newest purchase date first.
func (s *Service) List() ([]Transaction, error) {
	st, err := s.store.Load()
	if err != nil {
		return nil, err
	}
	out := slices.Clone(st.Transactions)
	slices.SortStableFunc(out, func(a, b Transaction) int {
		if c := strings.Compare(b.Date, a.Date); c != 0 {
			return c
		}
		return b.CreatedAt.Compare(a.CreatedAt)
	})
	if out == nil {
		out = []Transaction{}
	}
	return out, nil
}

// Add validates and stores a new buy or sale.
func (s *Service) Add(ctx context.Context, in TxInput) (ChangeResult, error) {
	tx, err := s.parse(in)
	if err != nil {
		return ChangeResult{}, err
	}
	now := s.now().UTC()
	tx.ID = uuid.Must(uuid.NewV7()).String()
	tx.CreatedAt, tx.UpdatedAt = now, now

	// fail fast (before fetching the USD rate) on a duplicate ref or a sale
	// larger than the holdings; checked again below under the lock.
	st, err := s.store.Load()
	if err != nil {
		return ChangeResult{}, err
	}
	if err := checkAdd(st, tx); err != nil {
		return ChangeResult{}, err
	}
	warning := s.resolveRate(ctx, &tx, in.Rate)

	s.mu.Lock()
	defer s.mu.Unlock()
	if st, err = s.store.Load(); err != nil {
		return ChangeResult{}, err
	}
	if err := checkAdd(st, tx); err != nil {
		return ChangeResult{}, err
	}
	st.Transactions = append(st.Transactions, tx)
	return s.commit(st, tx, warning)
}

// checkAdd rejects a duplicate ref and a sale the holdings cannot cover.
func checkAdd(st State, tx Transaction) error {
	if tx.Ref != "" && slices.ContainsFunc(st.Transactions, func(t Transaction) bool { return t.Ref == tx.Ref }) {
		return &FieldError{"ref", "já existe uma transação com esta referência"}
	}
	return checkBalance(append(slices.Clone(st.Transactions), tx), tx.ID)
}

// checkBalance replays txs and reports a negative balance. When the failing
// sale is the one being saved (id), the error points to its amount field.
func checkBalance(txs []Transaction, id string) error {
	_, err := replay(txs)
	var be *BalanceError
	if errors.As(err, &be) && be.SaleID == id {
		return &FieldError{"amount", be.Error()}
	}
	return err
}

// Update replaces the editable fields of an existing contribution.
func (s *Service) Update(ctx context.Context, id string, in TxInput) (ChangeResult, error) {
	upd, err := s.parse(in)
	if err != nil {
		return ChangeResult{}, err
	}

	s.mu.Lock()
	st, err := s.store.Load()
	s.mu.Unlock()
	if err != nil {
		return ChangeResult{}, err
	}
	idx := slices.IndexFunc(st.Transactions, func(t Transaction) bool { return t.ID == id })
	if idx < 0 {
		return ChangeResult{}, ErrTxNotFound
	}
	old := st.Transactions[idx]

	warning := ""
	switch {
	case strings.TrimSpace(in.Rate) != "":
		warning = s.resolveRate(ctx, &upd, in.Rate)
	case upd.Date == old.Date && old.USDBRLRate != nil:
		upd.USDBRLRate, upd.RateSource = old.USDBRLRate, old.RateSource // same day → keep
	default:
		warning = s.resolveRate(ctx, &upd, "")
	}
	upd.ID, upd.Ref, upd.CreatedAt, upd.UpdatedAt = old.ID, old.Ref, old.CreatedAt, s.now().UTC()

	s.mu.Lock()
	defer s.mu.Unlock()
	st, err = s.store.Load() // reload: state may have changed while fetching
	if err != nil {
		return ChangeResult{}, err
	}
	idx = slices.IndexFunc(st.Transactions, func(t Transaction) bool { return t.ID == id })
	if idx < 0 {
		return ChangeResult{}, ErrTxNotFound
	}
	st.Transactions[idx] = upd
	if err := checkBalance(st.Transactions, upd.ID); err != nil {
		return ChangeResult{}, err
	}
	return s.commit(st, upd, warning)
}

// Delete removes a transaction. Celebrated milestones stay celebrated.
// Removing a buy that a later sale depends on is refused (BalanceError).
func (s *Service) Delete(id string) (Summary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.store.Load()
	if err != nil {
		return Summary{}, err
	}
	n := len(st.Transactions)
	st.Transactions = slices.DeleteFunc(st.Transactions, func(t Transaction) bool { return t.ID == id })
	if len(st.Transactions) == n {
		return Summary{}, ErrTxNotFound
	}
	if _, err := replay(st.Transactions); err != nil {
		return Summary{}, err
	}
	if err := s.store.Save(st); err != nil {
		return Summary{}, err
	}
	return s.summarize(st)
}

// Summary computes the dashboard numbers.
func (s *Service) Summary() (Summary, error) {
	st, err := s.store.Load()
	if err != nil {
		return Summary{}, err
	}
	return s.summarize(st)
}

// Timeline returns the accumulated sats per purchase day, oldest first.
func (s *Service) Timeline() ([]Point, error) {
	st, err := s.store.Load()
	if err != nil {
		return nil, err
	}
	return timeline(st.Transactions), nil
}

// ResetMilestones marks as celebrated every milestone already reached under
// the current goal, so changing the goal does not trigger a burst of
// celebrations. Call it after the goal changes.
func (s *Service) ResetMilestones() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.store.Load()
	if err != nil {
		return err
	}
	goal, err := s.goal.Goal()
	if err != nil {
		return err
	}
	st.CelebratedMilestones = []int{}
	for _, m := range milestones(totalSats(st.Transactions), goal) {
		if m.Reached {
			st.CelebratedMilestones = append(st.CelebratedMilestones, m.Percent)
		}
	}
	return s.store.Save(st)
}

// --- internals ------------------------------------------------------------

func (s *Service) commit(st State, tx Transaction, warning string) (ChangeResult, error) {
	goal, err := s.goal.Goal()
	if err != nil {
		return ChangeResult{}, err
	}
	var fresh []int
	for _, m := range milestones(totalSats(st.Transactions), goal) {
		if m.Reached && !slices.Contains(st.CelebratedMilestones, m.Percent) {
			fresh = append(fresh, m.Percent)
			st.CelebratedMilestones = append(st.CelebratedMilestones, m.Percent)
		}
	}
	if err := s.store.Save(st); err != nil {
		return ChangeResult{}, err
	}
	sum, err := s.summarize(st)
	if err != nil {
		return ChangeResult{}, err
	}
	if fresh == nil {
		fresh = []int{}
	}
	return ChangeResult{Transaction: tx, Summary: sum, NewMilestones: fresh, RateWarning: warning}, nil
}

func (s *Service) parse(in TxInput) (Transaction, error) {
	var tx Transaction

	switch k := strings.ToLower(strings.TrimSpace(in.Kind)); k {
	case "", KindBuy:
		tx.Kind = KindBuy
	case KindSell:
		tx.Kind = KindSell
	default:
		return tx, &FieldError{"kind", "tipo inválido (use compra ou venda)"}
	}

	day, err := time.Parse(dateLayout, strings.TrimSpace(in.Date))
	if err != nil {
		return tx, &FieldError{"date", "data inválida"}
	}
	today := s.now()
	todayUTC := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	if day.After(todayUTC) {
		return tx, &FieldError{"date", "a data não pode estar no futuro"}
	}
	if day.Before(genesis) {
		return tx, &FieldError{"date", "data anterior ao bloco gênesis (03/01/2009)"}
	}
	tx.Date = day.Format(dateLayout)

	switch in.Unit {
	case "btc", "":
		tx.Sats, err = money.ParseBTC(in.Amount)
	case "sats":
		tx.Sats, err = money.ParseSats(in.Amount)
	default:
		return tx, &FieldError{"unit", "unidade inválida"}
	}
	if err != nil {
		return tx, &FieldError{"amount", err.Error()}
	}
	if tx.Sats <= 0 {
		return tx, &FieldError{"amount", "a quantidade precisa ser maior que zero"}
	}

	price, total := strings.TrimSpace(in.PriceBRL), strings.TrimSpace(in.TotalBRL)
	switch {
	case price != "" && total != "":
		return tx, &FieldError{"priceBrl", "informe o preço por BTC ou o valor total, não os dois"}
	case total != "":
		t, err := money.ParseBRL(total)
		if err != nil {
			return tx, &FieldError{"totalBrl", err.Error()}
		}
		tx.PriceBRL = money.PricePerBTC(t, tx.Sats)
	default:
		if price == "" {
			price = "0"
		}
		if tx.PriceBRL, err = money.ParseBRL(price); err != nil {
			return tx, &FieldError{"priceBrl", err.Error()}
		}
	}
	if tx.IsSell() && tx.PriceBRL <= 0 {
		field := "priceBrl"
		if total != "" {
			field = "totalBrl"
		}
		return tx, &FieldError{field, "informe o preço de venda"}
	}

	if r := strings.TrimSpace(in.Rate); r != "" {
		if _, err := money.ParseRate(r); err != nil {
			return tx, &FieldError{"rate", err.Error()}
		}
	}

	tx.Ref = strings.TrimSpace(in.Ref)
	if len(tx.Ref) > maxRefLen {
		return tx, &FieldError{"ref", fmt.Sprintf("máximo de %d caracteres", maxRefLen)}
	}

	tx.Note = strings.TrimSpace(in.Note)
	if len([]rune(tx.Note)) > maxNoteRunes {
		return tx, &FieldError{"note", fmt.Sprintf("máximo de %d caracteres", maxNoteRunes)}
	}
	return tx, nil
}

// resolveRate sets the USD/BRL rate of tx: the manual value when given,
// otherwise the historical rate from the FX provider. On failure the rate
// stays nil (pending) and a user-facing warning is returned.
func (s *Service) resolveRate(ctx context.Context, tx *Transaction, manual string) string {
	if m := strings.TrimSpace(manual); m != "" {
		r, _ := money.ParseRate(m) // validated in parse
		tx.USDBRLRate, tx.RateSource = &r, RateSourceManual
		return ""
	}
	tx.USDBRLRate, tx.RateSource = nil, ""
	if tx.PriceBRL == 0 {
		return "" // nothing to convert
	}
	if s.fx == nil {
		return "Cotação USD/BRL indisponível: informe manualmente para ver os valores em dólar."
	}
	day, _ := time.Parse(dateLayout, tx.Date)
	ctx, cancel := context.WithTimeout(ctx, fxTimeout)
	defer cancel()
	r, err := s.fx.HistoricalUSDBRL(ctx, day)
	if err != nil {
		return "Não foi possível obter a cotação USD/BRL de " + day.Format("02/01/2006") + " (" + err.Error() + "). Você pode informá-la manualmente editando o aporte."
	}
	tx.USDBRLRate, tx.RateSource = &r, RateSourceCoinGecko
	return ""
}
