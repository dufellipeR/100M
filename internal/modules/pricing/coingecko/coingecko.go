// Package coingecko is the CoinGecko adapter for the pricing Provider port.
package coingecko

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"strconv"
	"time"

	"twentyonem/internal/modules/pricing"
	"twentyonem/internal/platform/httpx"
	"twentyonem/internal/shared/money"
)

// DefaultBaseURL is the public API endpoint.
const DefaultBaseURL = "https://api.coingecko.com"

// errCodeOutOfRange is CoinGecko's error_code for history beyond the plan window
// (returned with HTTP 401, so it must not be read as a bad API key).
const errCodeOutOfRange = 10012

// Client talks to CoinGecko.
type Client struct {
	BaseURL string
	HTTP    *httpx.Client
	// APIKey returns the optional demo API key; may be nil.
	APIKey func() string
}

// New returns a Client for the public API.
func New(h *httpx.Client, apiKey func() string) *Client {
	return &Client{BaseURL: DefaultBaseURL, HTTP: h, APIKey: apiKey}
}

// Spot returns the current BTC price in BRL and USD.
func (c *Client) Spot(ctx context.Context) (pricing.Quote, error) {
	body, err := c.get(ctx, "/api/v3/simple/price?ids=bitcoin&vs_currencies=brl,usd")
	if err != nil {
		return pricing.Quote{}, err
	}
	var resp struct {
		Bitcoin *struct {
			BRL json.Number `json:"brl"`
			USD json.Number `json:"usd"`
		} `json:"bitcoin"`
	}
	if err := decode(body, &resp); err != nil || resp.Bitcoin == nil {
		return pricing.Quote{}, bad("spot: missing bitcoin object")
	}
	brl, err1 := toCents(resp.Bitcoin.BRL)
	usd, err2 := toCents(resp.Bitcoin.USD)
	if err1 != nil || err2 != nil {
		return pricing.Quote{}, bad("spot: invalid price")
	}
	return pricing.Quote{BTCBRL: brl, BTCUSD: usd}, nil
}

// HistoricalUSDBRL derives the BRL-per-USD rate of day from the BTC price in
// both currencies on that day.
func (c *Client) HistoricalUSDBRL(ctx context.Context, day time.Time) (money.Rate, error) {
	body, err := c.get(ctx, "/api/v3/coins/bitcoin/history?localization=false&date="+day.Format("02-01-2006"))
	if err != nil {
		return 0, err
	}
	var resp struct {
		MarketData *struct {
			CurrentPrice struct {
				BRL json.Number `json:"brl"`
				USD json.Number `json:"usd"`
			} `json:"current_price"`
		} `json:"market_data"`
	}
	if err := decode(body, &resp); err != nil || resp.MarketData == nil {
		return 0, bad("history: missing market_data")
	}
	brl, ok1 := new(big.Rat).SetString(resp.MarketData.CurrentPrice.BRL.String())
	usd, ok2 := new(big.Rat).SetString(resp.MarketData.CurrentPrice.USD.String())
	if !ok1 || !ok2 || brl.Sign() <= 0 || usd.Sign() <= 0 {
		return 0, bad("history: invalid price")
	}
	r := new(big.Rat).Quo(brl, usd)
	r.Mul(r, new(big.Rat).SetInt64(money.RateScale))
	return money.Rate(roundRat(r)), nil
}

func (c *Client) get(ctx context.Context, path string) ([]byte, error) {
	headers := map[string]string{}
	if c.APIKey != nil {
		if k := c.APIKey(); k != "" {
			headers["x-cg-demo-api-key"] = k
		}
	}
	res, err := c.HTTP.Get(ctx, c.BaseURL+path, headers)
	if err != nil {
		var te *httpx.TransportError
		if errors.As(err, &te) && te.Timeout {
			return nil, &pricing.Error{Kind: pricing.KindTimeout, Detail: err.Error()}
		}
		return nil, &pricing.Error{Kind: pricing.KindNetwork, Detail: err.Error()}
	}
	switch {
	case res.Status == http.StatusOK:
		return res.Body, nil
	case res.Status == http.StatusTooManyRequests:
		return nil, &pricing.Error{Kind: pricing.KindRateLimited, RetryAfter: retryAfter(res.Header.Get("Retry-After"))}
	case res.Status >= 500:
		return nil, &pricing.Error{Kind: pricing.KindServer, Detail: strconv.Itoa(res.Status)}
	case errorCode(res.Body) == errCodeOutOfRange:
		return nil, &pricing.Error{Kind: pricing.KindOutOfRange}
	case res.Status == http.StatusUnauthorized || res.Status == http.StatusForbidden:
		return nil, &pricing.Error{Kind: pricing.KindUnauthorized, Detail: strconv.Itoa(res.Status)}
	default:
		return nil, &pricing.Error{Kind: pricing.KindBadResponse, Detail: "status " + strconv.Itoa(res.Status)}
	}
}

func errorCode(body []byte) int {
	var e struct {
		Error struct {
			Status struct {
				Code int `json:"error_code"`
			} `json:"status"`
		} `json:"error"`
		Status struct {
			Code int `json:"error_code"`
		} `json:"status"`
	}
	if json.Unmarshal(body, &e) != nil {
		return 0
	}
	if e.Error.Status.Code != 0 {
		return e.Error.Status.Code
	}
	return e.Status.Code
}

func retryAfter(h string) time.Duration {
	if h == "" {
		return 0
	}
	if secs, err := strconv.Atoi(h); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(h); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

func decode(body []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(body))
	d.UseNumber()
	return d.Decode(v)
}

// toCents converts a JSON number (possibly fractional or in exponent form)
// to cents, rounding half-up.
func toCents(n json.Number) (money.Cents, error) {
	r, ok := new(big.Rat).SetString(n.String())
	if !ok || r.Sign() <= 0 {
		return 0, errors.New("invalid number")
	}
	r.Mul(r, big.NewRat(100, 1))
	return money.Cents(roundRat(r)), nil
}

func roundRat(r *big.Rat) int64 {
	// half-up for positive values
	num := new(big.Int).Mul(r.Num(), big.NewInt(2))
	num.Add(num, r.Denom())
	den := new(big.Int).Mul(r.Denom(), big.NewInt(2))
	return new(big.Int).Quo(num, den).Int64()
}

func bad(detail string) error {
	return &pricing.Error{Kind: pricing.KindBadResponse, Detail: detail}
}
