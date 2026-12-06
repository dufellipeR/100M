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

const instructions = `21M tracks the user's bitcoin contributions ("aportes") toward a goal (default 1 BTC).
Amounts are exact decimal strings: BTC with 8 places, BRL/USD with 2 places. Sats are integers.
Before add_contribution, confirm date, amount and the BTC price in BRL paid at purchase with the user; never guess the price.`

func newMCP(pf Portfolio, pr Prices, notify Notifier) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "21m", Title: "21M", Version: "1"},
		&mcp.ServerOptions{Instructions: instructions})
	t := tools{pf: pf, pr: pr, notify: notify}
	no := false

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_summary",
		Description: "Progress toward the goal plus totals: accumulated BTC/sats, cost, average price, current value and P&L in BRL and USD, and the price source status.",
		Annotations: &mcp.ToolAnnotations{Title: "Resumo da carteira", ReadOnlyHint: true, OpenWorldHint: &no},
	}, t.summary)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_contributions",
		Description: "List contributions, newest purchase date first. Optional from/to filter (inclusive, YYYY-MM-DD) and limit (default 50, max 500).",
		Annotations: &mcp.ToolAnnotations{Title: "Listar aportes", ReadOnlyHint: true, OpenWorldHint: &no},
	}, t.list)

	mcp.AddTool(s, &mcp.Tool{
		Name: "add_contribution",
		Description: "Register a new bitcoin contribution. price_brl is the price of 1 BTC in BRL at purchase " +
			"(not the amount paid); use \"0\" only for bitcoin received for free. The USD/BRL rate of the day " +
			"is fetched automatically unless usd_brl_rate is given.",
		Annotations: &mcp.ToolAnnotations{Title: "Registrar aporte", DestructiveHint: &no, OpenWorldHint: &no},
	}, t.add)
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
	Date       string     `json:"date"`
	Sats       money.Sats `json:"sats"`
	BTC        string     `json:"btc"`
	PriceBRL   string     `json:"price_brl" jsonschema:"price of 1 BTC in BRL at purchase"`
	PaidBRL    string     `json:"paid_brl"`
	USDBRLRate *string    `json:"usd_brl_rate" jsonschema:"BRL per USD on the purchase day; null when pending"`
	Note       string     `json:"note"`
}

// SummaryOut is the get_summary result.
type SummaryOut struct {
	TxCount          int     `json:"tx_count"`
	TotalSats        int64   `json:"total_sats"`
	TotalBTC         string  `json:"total_btc"`
	GoalSats         int64   `json:"goal_sats"`
	GoalBTC          string  `json:"goal_btc"`
	ProgressPercent  string  `json:"progress_percent"`
	MilestonesHit    []int   `json:"milestones_reached" jsonschema:"goal percentages already reached"`
	PendingRateCount int     `json:"pending_usd_rate_count" jsonschema:"contributions whose USD rate is still unknown"`
	CostBRL          string  `json:"cost_brl"`
	CostUSD          *string `json:"cost_usd"`
	AvgPriceBRL      *string `json:"avg_price_brl"`
	AvgPriceUSD      *string `json:"avg_price_usd"`
	PriceBRL         *string `json:"price_brl" jsonschema:"latest known BTC price in BRL"`
	PriceUSD         *string `json:"price_usd"`
	PriceAt          *string `json:"price_at"`
	PriceStatus      string  `json:"price_status" jsonschema:"ok, stale or unavailable"`
	ValueBRL         *string `json:"value_brl"`
	ValueUSD         *string `json:"value_usd"`
	PnLBRL           *string `json:"pnl_brl"`
	PnLBRLPercent    *string `json:"pnl_brl_percent"`
	PnLUSD           *string `json:"pnl_usd"`
	PnLUSDPercent    *string `json:"pnl_usd_percent"`
}

// ListIn is the list_contributions input.
type ListIn struct {
	From  string `json:"from,omitempty" jsonschema:"first purchase day, YYYY-MM-DD"`
	To    string `json:"to,omitempty" jsonschema:"last purchase day, YYYY-MM-DD"`
	Limit int    `json:"limit,omitempty" jsonschema:"max items, default 50, max 500"`
}

// ListOut is the list_contributions result.
type ListOut struct {
	Total         int            `json:"total" jsonschema:"matching contributions before the limit"`
	Contributions []Contribution `json:"contributions"`
}

// AddIn is the add_contribution input. Numbers are strings to stay exact;
// both "0,001" and "0.001" are accepted.
type AddIn struct {
	Date       string `json:"date" jsonschema:"purchase day, YYYY-MM-DD, not in the future"`
	Amount     string `json:"amount" jsonschema:"quantity bought, in unit"`
	Unit       string `json:"unit" jsonschema:"btc or sats"`
	PriceBRL   string `json:"price_brl" jsonschema:"price of 1 BTC in BRL at purchase; \"0\" = received for free"`
	USDBRLRate string `json:"usd_brl_rate,omitempty" jsonschema:"optional BRL per USD of the purchase day; fetched when omitted"`
	Note       string `json:"note,omitempty" jsonschema:"optional note, max 280 characters"`
}

// AddOut is the add_contribution result.
type AddOut struct {
	Contribution  Contribution `json:"contribution"`
	Summary       SummaryOut   `json:"summary"`
	NewMilestones []int        `json:"new_milestones" jsonschema:"goal percentages crossed by this contribution"`
	RateWarning   string       `json:"rate_warning,omitempty"`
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
		out.Total++
		if len(out.Contributions) < limit {
			out.Contributions = append(out.Contributions, contribution(tx))
		}
	}
	return nil, out, nil
}

func (t tools) add(ctx context.Context, _ *mcp.CallToolRequest, in AddIn) (*mcp.CallToolResult, AddOut, error) {
	unit := strings.ToLower(strings.TrimSpace(in.Unit))
	if unit != "btc" && unit != "sats" {
		return nil, AddOut{}, errors.New("unit: use \"btc\" ou \"sats\"")
	}
	if strings.TrimSpace(in.PriceBRL) == "" { // the form treats "" as free; MCP must be explicit
		return nil, AddOut{}, errors.New("price_brl: informe o preço do BTC em BRL na compra (\"0\" se foi gratuito)")
	}
	res, err := t.pf.Add(ctx, portfolio.TxInput{
		Date: in.Date, Amount: in.Amount, Unit: unit,
		PriceBRL: in.PriceBRL, Rate: in.USDBRLRate, Note: in.Note,
	})
	if err != nil {
		return nil, AddOut{}, toolError(err)
	}
	if t.notify != nil {
		t.notify(res)
	}
	nm := res.NewMilestones
	if nm == nil {
		nm = []int{}
	}
	return nil, AddOut{
		Contribution:  contribution(res.Transaction),
		Summary:       t.summaryOut(res.Summary),
		NewMilestones: nm,
		RateWarning:   res.RateWarning,
	}, nil
}

// --- mapping ---------------------------------------------------------------

func (t tools) summaryOut(s portfolio.Summary) SummaryOut {
	out := SummaryOut{
		TxCount:          s.TxCount,
		TotalSats:        int64(s.TotalSats),
		TotalBTC:         s.TotalSats.BTCString(),
		GoalSats:         int64(s.GoalSats),
		GoalBTC:          s.GoalSats.BTCString(),
		ProgressPercent:  ppmPercent(s.ProgressPPM),
		MilestonesHit:    []int{},
		PendingRateCount: s.PendingRateCount,
		CostBRL:          s.CostBRL.String(),
		CostUSD:          cents(s.CostUSD),
		AvgPriceBRL:      cents(s.AvgPriceBRL),
		AvgPriceUSD:      cents(s.AvgPriceUSD),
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
		ID: tx.ID, Date: tx.Date, Sats: tx.Sats, BTC: tx.Sats.BTCString(),
		PriceBRL: tx.PriceBRL.String(), PaidBRL: tx.Paid().String(), Note: tx.Note,
	}
	if tx.USDBRLRate != nil {
		r := tx.USDBRLRate.String()
		c.USDBRLRate = &r
	}
	return c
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
	case "rate":
		return "usd_brl_rate"
	}
	return f
}
