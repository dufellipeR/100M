// Package pricing fetches BTC prices from a third-party provider behind a
// Provider port, keeps the last valid snapshot in the vault and exposes a
// health Status that the UI always shows.
package pricing

import (
	"context"
	"errors"
	"time"

	"twentyonem/internal/shared/money"
)

// Quote is a spot price for 1 BTC.
type Quote struct {
	BTCBRL money.Cents
	BTCUSD money.Cents
}

// Provider is a source of prices (CoinGecko today; others can be added).
type Provider interface {
	Spot(ctx context.Context) (Quote, error)
	HistoricalUSDBRL(ctx context.Context, day time.Time) (money.Rate, error)
}

// Store persists the pricing State (implemented by a vault section).
type Store interface {
	Load() (State, error)
	Save(State) error
}

// Snapshot is the last valid quote.
type Snapshot struct {
	BTCBRL    money.Cents `json:"btc_brl"`
	BTCUSD    money.Cents `json:"btc_usd"`
	FetchedAt time.Time   `json:"fetched_at"`
}

// Attempt records the outcome of the last refresh.
type Attempt struct {
	At         time.Time  `json:"at"`
	OK         bool       `json:"ok"`
	ErrorKind  Kind       `json:"error_kind,omitempty"`
	RetryAfter *time.Time `json:"retry_after,omitempty"`
}

// State is the pricing section stored in the vault.
type State struct {
	LastSnapshot *Snapshot `json:"last_snapshot"`
	LastAttempt  *Attempt  `json:"last_attempt"`
}

// Health of the price source as shown in the UI.
const (
	StateOK          = "ok"
	StateStale       = "stale"
	StateUnavailable = "unavailable"
)

// Status is what the UI badge renders.
type Status struct {
	State         string     `json:"state"` // ok | stale | unavailable
	Snapshot      *Snapshot  `json:"snapshot"`
	LastAttemptAt *time.Time `json:"lastAttemptAt"`
	ErrorKind     Kind       `json:"errorKind"`
	ErrorMessage  string     `json:"errorMessage"`
	NextRefreshAt *time.Time `json:"nextRefreshAt"` // refresh disabled until then
}

// Kind classifies provider failures.
type Kind string

const (
	KindNetwork      Kind = "network"
	KindTimeout      Kind = "timeout"
	KindRateLimited  Kind = "rate_limited"
	KindServer       Kind = "server"
	KindBadResponse  Kind = "bad_response"
	KindUnauthorized Kind = "unauthorized"
	KindOutOfRange   Kind = "out_of_range"
	KindCooldown     Kind = "cooldown"
)

var messages = map[Kind]string{
	KindNetwork:      "sem conexão com a internet ou com a CoinGecko",
	KindTimeout:      "a CoinGecko demorou demais para responder",
	KindRateLimited:  "limite de requisições da CoinGecko atingido",
	KindServer:       "a CoinGecko está com problemas no momento",
	KindBadResponse:  "a CoinGecko respondeu em um formato inesperado",
	KindUnauthorized: "chave de API da CoinGecko inválida",
	KindOutOfRange:   "data fora do período disponível no plano gratuito (últimos 365 dias)",
	KindCooldown:     "aguarde um pouco antes de atualizar de novo",
}

// Message returns the pt-BR text for a kind.
func (k Kind) Message() string { return messages[k] }

// Error is a classified provider failure.
type Error struct {
	Kind       Kind
	RetryAfter time.Duration // set for rate limiting when the server says so
	Detail     string        // technical detail, for logs only
}

func (e *Error) Error() string { return e.Kind.Message() }

// KindOf extracts the Kind of err (KindNetwork when unclassified).
func KindOf(err error) Kind {
	var pe *Error
	if errors.As(err, &pe) {
		return pe.Kind
	}
	return KindNetwork
}
