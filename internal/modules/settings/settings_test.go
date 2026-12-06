package settings

import (
	"errors"
	"testing"

	"twentyonem/internal/shared/money"
)

type memStore struct{ st Settings }

func (m *memStore) Load() (Settings, error) { return m.st, nil }
func (m *memStore) Save(s Settings) error   { m.st = s; return nil }

func TestDefaults(t *testing.T) {
	s := New(&memStore{})
	got, _ := s.Get()
	if got.GoalSats != DefaultGoal || got.InputUnit != UnitBTC || got.ProgressView != ViewLiquid || got.CoinGeckoAPIKey != "" {
		t.Fatalf("got %+v", got)
	}
}

func TestSetters(t *testing.T) {
	m := &memStore{}
	s := New(m)
	if _, err := s.SetGoalBTC("0,5"); err != nil {
		t.Fatal(err)
	}
	if g, _ := s.Goal(); g != money.Sats(50_000_000) {
		t.Fatalf("goal %d", g)
	}
	for _, bad := range []string{"0", "-1", "abc", "21000001"} {
		if _, err := s.SetGoalBTC(bad); !errors.Is(err, ErrInvalidGoal) {
			t.Errorf("goal %q: %v", bad, err)
		}
	}
	if _, err := s.SetInputUnit("eth"); !errors.Is(err, ErrInvalidUnit) {
		t.Fatal(err)
	}
	if got, _ := s.SetInputUnit(UnitSats); got.InputUnit != UnitSats {
		t.Fatal("unit not saved")
	}
	if _, err := s.SetProgressView("pie"); !errors.Is(err, ErrInvalidView) {
		t.Fatal(err)
	}
	if got, _ := s.SetProgressView(ViewMosaic); got.ProgressView != ViewMosaic {
		t.Fatal("view not saved")
	}
	if _, err := s.SetAPIKey("has space"); !errors.Is(err, ErrInvalidAPIKey) {
		t.Fatal(err)
	}
	if _, err := s.SetAPIKey("  CG-abc123  "); err != nil || s.APIKey() != "CG-abc123" {
		t.Fatalf("key %q %v", s.APIKey(), err)
	}
	if m.st.GoalSats != 50_000_000 {
		t.Fatal("earlier settings lost")
	}
}

func TestMCP(t *testing.T) {
	m := &memStore{}
	s := New(m)
	if got, _ := s.Get(); got.MCPEnabled || got.MCPToken != "" {
		t.Fatalf("mcp must start off: %+v", got)
	}
	on, err := s.SetMCPEnabled(true)
	if err != nil || !on.MCPEnabled || len(on.MCPToken) != 43 {
		t.Fatalf("enable: %+v %v", on, err)
	}
	off, _ := s.SetMCPEnabled(false)
	if off.MCPEnabled || off.MCPToken != on.MCPToken {
		t.Fatalf("disable must keep the token: %+v", off)
	}
	again, _ := s.SetMCPEnabled(true)
	if again.MCPToken != on.MCPToken {
		t.Fatal("re-enable must keep the token")
	}
	rot, _ := s.RotateMCPToken()
	if rot.MCPToken == on.MCPToken || len(rot.MCPToken) != 43 {
		t.Fatalf("rotate: %q", rot.MCPToken)
	}
}
