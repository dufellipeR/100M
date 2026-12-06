// Package settings owns user preferences: goal, input unit, progress view
// and the optional CoinGecko demo API key.
package settings

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"sync"

	"twentyonem/internal/shared/money"
)

// Input units and progress views.
const (
	UnitBTC  = "btc"
	UnitSats = "sats"

	ViewLiquid = "liquid"
	ViewMosaic = "mosaic"
)

// DefaultGoal is 1 BTC.
const DefaultGoal = money.Sats(money.SatsPerBTC)

const maxAPIKeyLen = 128

var (
	ErrInvalidGoal   = errors.New("a meta precisa ser maior que zero e no máximo 21 milhões de BTC")
	ErrInvalidUnit   = errors.New("unidade inválida")
	ErrInvalidView   = errors.New("visualização inválida")
	ErrInvalidAPIKey = errors.New("chave de API inválida")
)

// Settings is the settings section stored in the vault. Zero values mean
// "use the default".
type Settings struct {
	GoalSats        money.Sats `json:"goalSats"`
	InputUnit       string     `json:"inputUnit"`
	ProgressView    string     `json:"progressView"`
	CoinGeckoAPIKey string     `json:"coingeckoApiKey"`
	MCPEnabled      bool       `json:"mcpEnabled"`
	MCPToken        string     `json:"mcpToken"` // bearer token of the local MCP server
}

func (s Settings) withDefaults() Settings {
	if s.GoalSats <= 0 {
		s.GoalSats = DefaultGoal
	}
	if s.InputUnit == "" {
		s.InputUnit = UnitBTC
	}
	if s.ProgressView == "" {
		s.ProgressView = ViewLiquid
	}
	return s
}

// Store persists Settings (implemented by a vault section).
type Store interface {
	Load() (Settings, error)
	Save(Settings) error
}

// Service implements the settings use cases.
type Service struct {
	mu    sync.Mutex
	store Store
}

// New returns a settings Service.
func New(store Store) *Service { return &Service{store: store} }

// Get returns the settings with defaults applied.
func (s *Service) Get() (Settings, error) {
	st, err := s.store.Load()
	if err != nil {
		return Settings{}, err
	}
	return st.withDefaults(), nil
}

// Goal returns the goal in sats (portfolio GoalSource port).
func (s *Service) Goal() (money.Sats, error) {
	st, err := s.Get()
	return st.GoalSats, err
}

// APIKey returns the CoinGecko key, or "" when unset or the vault is locked.
func (s *Service) APIKey() string {
	st, err := s.store.Load()
	if err != nil {
		return ""
	}
	return st.CoinGeckoAPIKey
}

// SetGoalBTC parses a goal written in BTC ("1", "0,5") and stores it.
func (s *Service) SetGoalBTC(btc string) (Settings, error) {
	g, err := money.ParseBTC(btc)
	if err != nil || g <= 0 {
		return Settings{}, ErrInvalidGoal
	}
	return s.update(func(st *Settings) { st.GoalSats = g })
}

// SetInputUnit stores the default unit of the contribution form.
func (s *Service) SetInputUnit(u string) (Settings, error) {
	if u != UnitBTC && u != UnitSats {
		return Settings{}, ErrInvalidUnit
	}
	return s.update(func(st *Settings) { st.InputUnit = u })
}

// SetProgressView stores the preferred progress visualization.
func (s *Service) SetProgressView(v string) (Settings, error) {
	if v != ViewLiquid && v != ViewMosaic {
		return Settings{}, ErrInvalidView
	}
	return s.update(func(st *Settings) { st.ProgressView = v })
}

// SetAPIKey stores (or clears, with "") the CoinGecko demo API key.
func (s *Service) SetAPIKey(k string) (Settings, error) {
	k = strings.TrimSpace(k)
	if len(k) > maxAPIKeyLen || strings.ContainsAny(k, " \t\r\n") {
		return Settings{}, ErrInvalidAPIKey
	}
	return s.update(func(st *Settings) { st.CoinGeckoAPIKey = k })
}

func (s *Service) update(fn func(*Settings)) (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.store.Load()
	if err != nil {
		return Settings{}, err
	}
	fn(&st)
	if err := s.store.Save(st); err != nil {
		return Settings{}, err
	}
	return st.withDefaults(), nil
}

// SetMCPEnabled turns the local MCP server on or off. The first activation
// generates the access token.
func (s *Service) SetMCPEnabled(on bool) (Settings, error) {
	return s.update(func(st *Settings) {
		st.MCPEnabled = on
		if on && st.MCPToken == "" {
			st.MCPToken = newToken()
		}
	})
}

// RotateMCPToken replaces the MCP access token, invalidating the old one.
func (s *Service) RotateMCPToken() (Settings, error) {
	return s.update(func(st *Settings) { st.MCPToken = newToken() })
}

// newToken returns 32 random bytes, base64url encoded.
func newToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b) // never fails (crypto/rand panics on failure)
	return base64.RawURLEncoding.EncodeToString(b)
}
