// Package portfolio owns the user's contributions (aportes), the goal
// progress, milestones and every derived number shown on the dashboard.
// All math happens here; the frontend only formats.
package portfolio

import (
	"context"
	"time"

	"twentyonem/internal/shared/money"
)

// Milestones are the progress checkpoints, in percent of the goal.
var Milestones = []int{1, 10, 25, 50, 75, 100}

// Transaction kinds. An empty Kind (data saved before sales existed) is a buy.
const (
	KindBuy  = "buy"
	KindSell = "sell"
)

// Rate sources.
const (
	RateSourceCoinGecko = "coingecko"
	RateSourceManual    = "manual"
)

// Transaction is one buy (contribution) or sale. Date is the trade day
// (YYYY-MM-DD). Sats is always positive; Kind gives the direction.
type Transaction struct {
	ID         string      `json:"id"`
	Kind       string      `json:"kind"` // "buy" | "sell" ("" = buy)
	Date       string      `json:"date"`
	Sats       money.Sats  `json:"sats"`
	PriceBRL   money.Cents `json:"price_brl"`    // BRL cents per 1 BTC at the trade; 0 = free (buys only)
	USDBRLRate *money.Rate `json:"usd_brl_rate"` // nil → USD value pending
	RateSource string      `json:"rate_source"`
	Note       string      `json:"note"`
	Ref        string      `json:"ref"` // stable id from an import source; unique when set
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
}

// Paid is the BRL value of the trade: amount × price (paid on a buy,
// received on a sale).
func (t Transaction) Paid() money.Cents { return money.ValueOf(t.Sats, t.PriceBRL) }

// IsSell reports whether the transaction is a sale.
func (t Transaction) IsSell() bool { return t.Kind == KindSell }

// Delta is the signed change in holdings.
func (t Transaction) Delta() money.Sats {
	if t.IsSell() {
		return -t.Sats
	}
	return t.Sats
}

// State is the portfolio section persisted in the vault.
type State struct {
	Transactions         []Transaction `json:"transactions"`
	CelebratedMilestones []int         `json:"celebrated_milestones"`
}

// TxInput is what the user types in the transaction form. Amounts are
// strings so parsing (pt-BR aware, exact) happens in Go.
type TxInput struct {
	Kind     string `json:"kind"`     // "buy" (default) | "sell"
	Date     string `json:"date"`     // YYYY-MM-DD
	Amount   string `json:"amount"`   // in Unit
	Unit     string `json:"unit"`     // "btc" | "sats"
	PriceBRL string `json:"priceBrl"` // BTC price in BRL at the trade; "0" = free (buy only)
	TotalBRL string `json:"totalBrl"` // alternative to PriceBRL: total BRL paid/received
	Rate     string `json:"rate"`     // optional manual BRL per USD; "" → fetch
	Note     string `json:"note"`
	Ref      string `json:"ref"` // optional stable id from the source (imports)
}

// Quote is the latest market price, as provided by the pricing module.
type Quote struct {
	BTCBRL    money.Cents
	BTCUSD    money.Cents
	FetchedAt time.Time
}

// --- ports (implemented elsewhere, wired in internal/app) ------------------

// Store persists State (implemented by a vault section).
type Store interface {
	Load() (State, error)
	Save(State) error
}

// FXResolver returns the BRL-per-USD rate of a past day.
type FXResolver interface {
	HistoricalUSDBRL(ctx context.Context, day time.Time) (money.Rate, error)
}

// GoalSource returns the current goal in sats.
type GoalSource interface {
	Goal() (money.Sats, error)
}

// PriceSource returns the latest known quote, or nil when none exists.
type PriceSource interface {
	Latest() (*Quote, error)
}

// --- results -------------------------------------------------------------

// Milestone is a checkpoint with its reached state.
type Milestone struct {
	Percent int  `json:"percent"`
	Reached bool `json:"reached"`
}

// Summary holds every number of the dashboard. Pointers are nil when the
// value cannot be computed (no price, no cost, missing USD rates…).
type Summary struct {
	TxCount          int         `json:"txCount"`
	SellCount        int         `json:"sellCount"`
	TotalSats        money.Sats  `json:"totalSats"` // current holdings
	BoughtSats       money.Sats  `json:"boughtSats"`
	SoldSats         money.Sats  `json:"soldSats"`
	GoalSats         money.Sats  `json:"goalSats"`
	ProgressPPM      int64       `json:"progressPpm"` // 1_000_000 = 100 %
	Milestones       []Milestone `json:"milestones"`
	PendingRateCount int         `json:"pendingRateCount"`

	CostBRL money.Cents  `json:"costBrl"` // average cost of the current holdings
	CostUSD *money.Cents `json:"costUsd"`

	RealizedBRL money.Cents  `json:"realizedBrl"` // Σ (received − cost written off) of sales
	RealizedUSD *money.Cents `json:"realizedUsd"`
	AvgPriceBRL *money.Cents `json:"avgPriceBrl"`
	AvgPriceUSD *money.Cents `json:"avgPriceUsd"`

	HasPrice bool         `json:"hasPrice"`
	PriceAt  *time.Time   `json:"priceAt"`
	PriceBRL *money.Cents `json:"priceBrl"`
	PriceUSD *money.Cents `json:"priceUsd"`

	ValueBRL  *money.Cents `json:"valueBrl"`
	ValueUSD  *money.Cents `json:"valueUsd"`
	PnLBRL    *money.Cents `json:"pnlBrl"`
	PnLBRLPPM *int64       `json:"pnlBrlPpm"`
	PnLUSD    *money.Cents `json:"pnlUsd"`
	PnLUSDPPM *int64       `json:"pnlUsdPpm"`
}

// Point is one day of the accumulation timeline.
type Point struct {
	Date    string     `json:"date"`
	DaySats money.Sats `json:"daySats"` // net change of the day (negative after a sale)
	CumSats money.Sats `json:"cumSats"`
}

// ChangeResult is returned after adding or editing a transaction.
type ChangeResult struct {
	Transaction   Transaction `json:"transaction"`
	Summary       Summary     `json:"summary"`
	NewMilestones []int       `json:"newMilestones"` // crossed now → celebrate
	RateWarning   string      `json:"rateWarning"`   // non-empty when USD rate is pending
}
