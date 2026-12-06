package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"twentyonem/internal/modules/portfolio"
	"twentyonem/internal/modules/pricing"
	"twentyonem/internal/modules/vault"
	"twentyonem/internal/shared/money"
)

const (
	defaultListLimit = 50
	maxListLimit     = 500
	dateLayout       = "2006-01-02"
)

const instructions = `21M tracks the user's bitcoin buys ("aportes") and sales toward a goal (default 1 BTC).
Amounts are exact decimal strings: BTC with 8 places, BRL/USD with 2 places. Sats are integers.
Costs use the average cost method (Brazilian tax rule); sales produce realized profit/loss.

- add_transaction: one buy or sale. Confirm date, amount and price with the user; never guess prices.
- import_transactions: many rows at once (e.g. an exchange statement or spreadsheet). Always run it with
  dry_run=true first, show the user the counts, errors and resulting totals, and import only after they confirm.
  Give each row a stable ref derived from the source (e.g. "binance:<trade id>" or "sheet:<row number>") so
  importing the same source again skips rows already present. Use total_brl when the source has the total
  paid/received instead of the unit price. Ignore deposits/withdrawals between the user's own wallets and fees.
- A sale can never exceed the holdings on its date; on the same day buys count before sales.`

func newMCP(pf Portfolio, pr Prices, notify Notifier) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "21m", Title: "21M", Version: "2"},
		&mcp.ServerOptions{Instructions: instructions})
	t := tools{pf: pf, pr: pr, notify: notify}
	no := false

	mcp.AddTool(s, &mcp.Tool{
		Name: "get_summary",
		Description: "Progress toward the goal plus totals: holdings, bought/sold, cost of the holdings, average price, " +
			"current value, unrealized P&L and realized P&L from sales, in BRL and USD, and the price source status.",
		Annotations: &mcp.ToolAnnotations{Title: "Resumo da carteira", ReadOnlyHint: true, OpenWorldHint: &no},
	}, t.summary)

	mcp.AddTool(s, &mcp.Tool{
		Name: "list_contributions",
		Description: "List buys and sales, newest trade date first. Optional kind (buy/sell), from/to filter " +
			"(inclusive, YYYY-MM-DD) and limit (default 50, max 500).",
		Annotations: &mcp.ToolAnnotations{Title: "Listar transações", ReadOnlyHint: true, OpenWorldHint: &no},
	}, t.list)

	mcp.AddTool(s, &mcp.Tool{
		Name: "add_transaction",
		Description: "Register one bitcoin buy or sale. price_brl is the price of 1 BTC in BRL at the trade (not the " +
			"total); use \"0\" only for bitcoin received for free (buys). The USD/BRL rate of the day is fetched " +
			"automatically unless usd_brl_rate is given. A sale larger than the holdings on its date is refused.",
		Annotations: &mcp.ToolAnnotations{Title: "Registrar transação", DestructiveHint: &no, OpenWorldHint: &no},
	}, t.add)

	mcp.AddTool(s, &mcp.Tool{
		Name: "import_transactions",
		Description: fmt.Sprintf("Import up to %d buys and sales at once, all or nothing: if any row is invalid nothing "+
			"is saved and errors lists row/field/message. Rows whose ref already exists are skipped. Run with "+
			"dry_run=true first and confirm with the user. USD rates are fetched for at most %d distinct days per "+
			"call (rows older than 365 days stay pending); pass usd_brl_rate per row when the source has it.",
			portfolio.MaxImportRows, 25),
		Annotations: &mcp.ToolAnnotations{Title: "Importar transações", DestructiveHint: &no, OpenWorldHint: &no},
	}, t.importTx)
	return s
}

type tools struct {
	pf     Portfolio
	pr     Prices
	notify Notifier
}

// --- DTOs ------------------------------------------------------------------

// Contribution is a transaction as seen by Claude.
type Contribution struct {
	ID         string     `json:"id"`
	Kind       string     `json:"kind" jsonschema:"buy or sell"`
	Date       string     `json:"date"`
	Sats       money.Sats `json:"sats"`
	BTC        string     `json:"btc"`
	PriceBRL   string     `json:"price_brl" jsonschema:"price of 1 BTC in BRL at the trade"`
	TotalBRL   string     `json:"total_brl" jsonschema:"BRL paid (buy) or received (sale)"`
	USDBRLRate *string    `json:"usd_brl_rate" jsonschema:"BRL per USD on the trade day; null when pending"`
	Note       string     `json:"note"`
	Ref        string     `json:"ref,omitempty"`
}

// SummaryOut is the get_summary result.
type SummaryOut struct {
	TxCount          int     `json:"tx_count"`
	SellCount        int     `json:"sell_count"`
	TotalSats        int64   `json:"total_sats" jsonschema:"current holdings"`
	TotalBTC         string  `json:"total_btc"`
	BoughtBTC        string  `json:"bought_btc"`
	SoldBTC          string  `json:"sold_btc"`
	GoalSats         int64   `json:"goal_sats"`
	GoalBTC          string  `json:"goal_btc"`
	ProgressPercent  string  `json:"progress_percent"`
	MilestonesHit    []int   `json:"milestones_reached" jsonschema:"goal percentages currently reached"`
	PendingRateCount int     `json:"pending_usd_rate_count" jsonschema:"transactions whose USD rate is still unknown"`
	CostBRL          string  `json:"cost_brl" jsonschema:"average cost of the current holdings"`
	CostUSD          *string `json:"cost_usd"`
	AvgPriceBRL      *string `json:"avg_price_brl"`
	AvgPriceUSD      *string `json:"avg_price_usd"`
	RealizedBRL      string  `json:"realized_pnl_brl" jsonschema:"profit/loss realized by sales"`
	RealizedUSD      *string `json:"realized_pnl_usd"`
	PriceBRL         *string `json:"price_brl" jsonschema:"latest known BTC price in BRL"`
	PriceUSD         *string `json:"price_usd"`
	PriceAt          *string `json:"price_at"`
	PriceStatus      string  `json:"price_status" jsonschema:"ok, stale or unavailable"`
	ValueBRL         *string `json:"value_brl"`
	ValueUSD         *string `json:"value_usd"`
	PnLBRL           *string `json:"pnl_brl" jsonschema:"unrealized"`
	PnLBRLPercent    *string `json:"pnl_brl_percent"`
	PnLUSD           *string `json:"pnl_usd"`
	PnLUSDPercent    *string `json:"pnl_usd_percent"`
}

// ListIn is the list_contributions input.
type ListIn struct {
	Kind  string `json:"kind,omitempty" jsonschema:"buy or sell; all when omitted"`
	From  string `json:"from,omitempty" jsonschema:"first trade day, YYYY-MM-DD"`
	To    string `json:"to,omitempty" jsonschema:"last trade day, YYYY-MM-DD"`
	Limit int    `json:"limit,omitempty" jsonschema:"max items, default 50, max 500"`
}

// ListOut is the list_contributions result.
type ListOut struct {
	Total         int            `json:"total" jsonschema:"matching transactions before the limit"`
	Contributions []Contribution `json:"contributions"`
}

// AddIn is the add_transaction input. Numbers are strings to stay exact;
// both "0,001" and "0.001" are accepted.
type AddIn struct {
	Kind       string `json:"kind" jsonschema:"buy or sell"`
	Date       string `json:"date" jsonschema:"trade day, YYYY-MM-DD, not in the future"`
	Amount     string `json:"amount" jsonschema:"quantity bought or sold, in unit"`
	Unit       string `json:"unit" jsonschema:"btc or sats"`
	PriceBRL   string `json:"price_brl" jsonschema:"price of 1 BTC in BRL at the trade; \"0\" = received for free (buys only)"`
	USDBRLRate string `json:"usd_brl_rate,omitempty" jsonschema:"optional BRL per USD of the trade day; fetched when omitted"`
	Note       string `json:"note,omitempty" jsonschema:"optional note, max 280 characters"`
}

// AddOut is the add_transaction result.
type AddOut struct {
	Transaction   Contribution `json:"transaction"`
	Summary       SummaryOut   `json:"summary"`
	NewMilestones []int        `json:"new_milestones" jsonschema:"goal percentages crossed for the first time"`
	RateWarning   string       `json:"rate_warning,omitempty"`
}

// ImportRow is one row of import_transactions.
type ImportRow struct {
	Kind       string `json:"kind" jsonschema:"buy or sell"`
	Date       string `json:"date" jsonschema:"trade day, YYYY-MM-DD"`
	Amount     string `json:"amount" jsonschema:"quantity, in unit"`
	Unit       string `json:"unit" jsonschema:"btc or sats"`
	PriceBRL   string `json:"price_brl,omitempty" jsonschema:"price of 1 BTC in BRL; give this or total_brl"`
	TotalBRL   string `json:"total_brl,omitempty" jsonschema:"total BRL paid/received; give this or price_brl"`
	USDBRLRate string `json:"usd_brl_rate,omitempty" jsonschema:"optional BRL per USD of the trade day"`
	Note       string `json:"note,omitempty"`
	Ref        string `json:"ref,omitempty" jsonschema:"stable id from the source, used to skip duplicates on re-import"`
}

// ImportIn is the import_transactions input.
type ImportIn struct {
	Items  []ImportRow `json:"items"`
	DryRun bool        `json:"dry_run,omitempty" jsonschema:"validate and preview without saving"`
}

// ImportOut is the import_transactions result.
type ImportOut struct {
	DryRun        bool                 `json:"dry_run"`
	Saved         bool                 `json:"saved"`
	Created       int                  `json:"created" jsonschema:"rows created (or that would be, on dry run)"`
	Skipped       int                  `json:"skipped" jsonschema:"rows skipped because their ref already exists"`
	SkippedRefs   []string             `json:"skipped_refs"`
	Errors        []portfolio.RowError `json:"errors" jsonschema:"row (1-based; 0 = existing transaction), field, msg; non-empty means nothing was saved"`
	RateWarnings  int                  `json:"rate_warnings" jsonschema:"rows whose USD rate is (or may stay) pending"`
	Summary       *SummaryOut          `json:"summary" jsonschema:"totals after the import"`
	NewMilestones []int                `json:"new_milestones"`
}

// --- handlers --------------------------------------------------------------

func (t tools) summary(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, SummaryOut, error) {
	s, err := t.pf.Summary()
	if err != nil {
		return nil, SummaryOut{}, toolError(err)
	}
	return nil, t.summaryOut(s), nil
}

func (t tools) list(_ context.Context, _ *mcp.CallToolRequest, in ListIn) (*mcp.CallToolResult, ListOut, error) {
	for _, d := range []string{in.From, in.To} {
		if _, err := time.Parse(dateLayout, d); d != "" && err != nil {
			return nil, ListOut{}, errors.New("datas devem estar no formato YYYY-MM-DD")
		}
	}
	kind := strings.ToLower(strings.TrimSpace(in.Kind))
	if kind != "" && kind != portfolio.KindBuy && kind != portfolio.KindSell {
		return nil, ListOut{}, errors.New("kind: use \"buy\" ou \"sell\"")
	}
	limit := in.Limit
	if limit <= 0 {
		limit = defaultListLimit
	}
	limit = min(limit, maxListLimit)

	txs, err := t.pf.List()
	if err != nil {
		return nil, ListOut{}, toolError(err)
	}
	out := ListOut{Contributions: []Contribution{}}
	for _, tx := range txs { // dates are YYYY-MM-DD, so string order is date order
		if (in.From != "" && tx.Date < in.From) || (in.To != "" && tx.Date > in.To) {
			continue
		}
		if kind != "" && kindOf(tx) != kind {
			continue
		}
		out.Total++
		if len(out.Contributions) < limit {
			out.Contributions = append(out.Contributions, contribution(tx))
		}
	}
	return nil, out, nil
}

func (t tools) add(ctx context.Context, _ *mcp.CallToolRequest, in AddIn) (*mcp.CallToolResult, AddOut, error) {
	kind, unit, err := kindUnit(in.Kind, in.Unit)
	if err != nil {
		return nil, AddOut{}, err
	}
	if strings.TrimSpace(in.PriceBRL) == "" { // the form treats "" as free; MCP must be explicit
		return nil, AddOut{}, errors.New("price_brl: informe o preço do BTC em BRL na transação (\"0\" se a compra foi gratuita)")
	}
	res, err := t.pf.Add(ctx, portfolio.TxInput{
		Kind: kind, Date: in.Date, Amount: in.Amount, Unit: unit,
		PriceBRL: in.PriceBRL, Rate: in.USDBRLRate, Note: in.Note,
	})
	if err != nil {
		return nil, AddOut{}, toolError(err)
	}
	if t.notify != nil {
		t.notify(Change{Result: res, Count: 1})
	}
	return nil, AddOut{
		Transaction:   contribution(res.Transaction),
		Summary:       t.summaryOut(res.Summary),
		NewMilestones: nonNil(res.NewMilestones),
		RateWarning:   res.RateWarning,
	}, nil
}

func (t tools) importTx(ctx context.Context, _ *mcp.CallToolRequest, in ImportIn) (*mcp.CallToolResult, ImportOut, error) {
	rows := make([]portfolio.TxInput, len(in.Items))
	var bad []portfolio.RowError
	for i, r := range in.Items {
		kind, unit, err := kindUnit(r.Kind, r.Unit)
		if err != nil {
			field, msg, _ := strings.Cut(err.Error(), ": ")
			bad = append(bad, portfolio.RowError{Row: i + 1, Field: field, Msg: msg})
		}
		if strings.TrimSpace(r.PriceBRL) == "" && strings.TrimSpace(r.TotalBRL) == "" {
			bad = append(bad, portfolio.RowError{Row: i + 1, Field: "price_brl", Msg: "informe price_brl ou total_brl (\"0\" se a compra foi gratuita)"})
		}
		rows[i] = portfolio.TxInput{
			Kind: kind, Date: r.Date, Amount: r.Amount, Unit: unit, PriceBRL: r.PriceBRL,
			TotalBRL: r.TotalBRL, Rate: r.USDBRLRate, Note: r.Note, Ref: r.Ref,
		}
	}
	if len(bad) > 0 {
		return nil, ImportOut{DryRun: in.DryRun, SkippedRefs: []string{}, Errors: bad, NewMilestones: []int{}}, nil
	}

	res, err := t.pf.Import(ctx, rows, in.DryRun)
	if err != nil {
		return nil, ImportOut{}, toolError(err)
	}
	out := ImportOut{
		DryRun: res.DryRun, Created: res.Created, Skipped: res.Skipped, SkippedRefs: res.SkippedRefs,
		Errors: res.Errors, RateWarnings: res.RateWarnings, NewMilestones: []int{},
	}
	for i := range out.Errors {
		out.Errors[i].Field = fieldName(out.Errors[i].Field)
	}
	if res.Summary != nil {
		s := t.summaryOut(*res.Summary)
		out.Summary = &s
	}
	if res.Change != nil {
		out.Saved = true
		out.NewMilestones = nonNil(res.Change.NewMilestones)
		if t.notify != nil {
			t.notify(Change{Result: *res.Change, Count: res.Created})
		}
	}
	return nil, out, nil
}

// --- mapping ---------------------------------------------------------------

func kindUnit(kind, unit string) (string, string, error) {
	k := strings.ToLower(strings.TrimSpace(kind))
	if k != portfolio.KindBuy && k != portfolio.KindSell {
		return "", "", errors.New("kind: use \"buy\" ou \"sell\"")
	}
	u := strings.ToLower(strings.TrimSpace(unit))
	if u != "btc" && u != "sats" {
		return "", "", errors.New("unit: use \"btc\" ou \"sats\"")
	}
	return k, u, nil
}

func kindOf(tx portfolio.Transaction) string {
	if tx.IsSell() {
		return portfolio.KindSell
	}
	return portfolio.KindBuy
}

func (t tools) summaryOut(s portfolio.Summary) SummaryOut {
	out := SummaryOut{
		TxCount:          s.TxCount,
		SellCount:        s.SellCount,
		TotalSats:        int64(s.TotalSats),
		TotalBTC:         s.TotalSats.BTCString(),
		BoughtBTC:        s.BoughtSats.BTCString(),
		SoldBTC:          s.SoldSats.BTCString(),
		GoalSats:         int64(s.GoalSats),
		GoalBTC:          s.GoalSats.BTCString(),
		ProgressPercent:  ppmPercent(s.ProgressPPM),
		MilestonesHit:    []int{},
		PendingRateCount: s.PendingRateCount,
		CostBRL:          s.CostBRL.String(),
		CostUSD:          cents(s.CostUSD),
		AvgPriceBRL:      cents(s.AvgPriceBRL),
		AvgPriceUSD:      cents(s.AvgPriceUSD),
		RealizedBRL:      s.RealizedBRL.String(),
		RealizedUSD:      cents(s.RealizedUSD),
		PriceBRL:         cents(s.PriceBRL),
		PriceUSD:         cents(s.PriceUSD),
		ValueBRL:         cents(s.ValueBRL),
		ValueUSD:         cents(s.ValueUSD),
		PnLBRL:           cents(s.PnLBRL),
		PnLBRLPercent:    ppm(s.PnLBRLPPM),
		PnLUSD:           cents(s.PnLUSD),
		PnLUSDPercent:    ppm(s.PnLUSDPPM),
		PriceStatus:      pricing.StateUnavailable,
	}
	for _, m := range s.Milestones {
		if m.Reached {
			out.MilestonesHit = append(out.MilestonesHit, m.Percent)
		}
	}
	if s.PriceAt != nil {
		at := s.PriceAt.Format(time.RFC3339)
		out.PriceAt = &at
	}
	if t.pr != nil {
		if st, err := t.pr.Status(); err == nil {
			out.PriceStatus = st.State
		}
	}
	return out
}

func contribution(tx portfolio.Transaction) Contribution {
	c := Contribution{
		ID: tx.ID, Kind: kindOf(tx), Date: tx.Date, Sats: tx.Sats, BTC: tx.Sats.BTCString(),
		PriceBRL: tx.PriceBRL.String(), TotalBRL: tx.Paid().String(), Note: tx.Note, Ref: tx.Ref,
	}
	if tx.USDBRLRate != nil {
		r := tx.USDBRLRate.String()
		c.USDBRLRate = &r
	}
	return c
}

func nonNil(v []int) []int {
	if v == nil {
		return []int{}
	}
	return v
}

func cents(c *money.Cents) *string {
	if c == nil {
		return nil
	}
	s := c.String()
	return &s
}

func ppm(p *int64) *string {
	if p == nil {
		return nil
	}
	s := ppmPercent(*p)
	return &s
}

// ppmPercent formats parts-per-million as a percentage with 4 decimals
// (1_000_000 ppm = "100.0000").
func ppmPercent(p int64) string {
	sign := ""
	if p < 0 {
		sign, p = "-", -p
	}
	// percent = p / 10_000, kept with 4 decimals
	return fmt.Sprintf("%s%d.%04d", sign, p/10_000, p%10_000)
}

// toolError turns module errors into a readable tool error.
func toolError(err error) error {
	var fe *portfolio.FieldError
	if errors.As(err, &fe) {
		return errors.New(fieldName(fe.Field) + ": " + fe.Msg)
	}
	if errors.Is(err, vault.ErrLocked) {
		return errors.New("o cofre do 21M está bloqueado: desbloqueie o app")
	}
	return err
}

func fieldName(f string) string {
	switch f {
	case "priceBrl":
		return "price_brl"
	case "totalBrl":
		return "total_brl"
	case "rate":
		return "usd_brl_rate"
	}
	return f
}
