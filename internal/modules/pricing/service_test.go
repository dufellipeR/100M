package pricing

import (
	"context"
	"testing"
	"time"

	"twentyonem/internal/shared/money"
)

type memStore struct{ st State }

func (m *memStore) Load() (State, error) { return m.st, nil }
func (m *memStore) Save(s State) error   { m.st = s; return nil }

type fakeProvider struct {
	q       Quote
	err     error
	calls   int
	fxCalls int
}

func (f *fakeProvider) Spot(context.Context) (Quote, error) { f.calls++; return f.q, f.err }
func (f *fakeProvider) HistoricalUSDBRL(context.Context, time.Time) (money.Rate, error) {
	f.fxCalls++
	return 5_000_000, f.err
}

type clock struct{ t time.Time }

func (c *clock) now() time.Time          { return c.t }
func (c *clock) advance(d time.Duration) { c.t = c.t.Add(d) }

func setup() (*Service, *fakeProvider, *clock) {
	p := &fakeProvider{q: Quote{BTCBRL: 60_000_000, BTCUSD: 11_000_000}}
	c := &clock{t: time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)}
	s := New(p, &memStore{})
	s.now = c.now
	return s, p, c
}

var ctx = context.Background()

func TestStatusLifecycle(t *testing.T) {
	s, p, c := setup()

	st, _ := s.Status()
	if st.State != StateUnavailable || st.Snapshot != nil {
		t.Fatalf("initial: %+v", st)
	}

	// first failure with no cache → unavailable with reason
	p.err = &Error{Kind: KindNetwork}
	st, _ = s.Refresh(ctx)
	if st.State != StateUnavailable || st.ErrorKind != KindNetwork || st.ErrorMessage == "" {
		t.Fatalf("fail no cache: %+v", st)
	}

	// cooldown blocks the provider
	c.advance(10 * time.Second)
	p.err = nil
	st, _ = s.Refresh(ctx)
	if p.calls != 1 || st.NextRefreshAt == nil {
		t.Fatalf("cooldown not enforced: calls=%d %+v", p.calls, st)
	}

	// success → ok
	c.advance(Cooldown)
	st, _ = s.Refresh(ctx)
	if st.State != StateOK || st.Snapshot.BTCBRL != 60_000_000 || st.ErrorKind != "" {
		t.Fatalf("ok: %+v", st)
	}

	// failure with cache → stale, snapshot kept
	c.advance(Cooldown)
	p.err = &Error{Kind: KindServer}
	st, _ = s.Refresh(ctx)
	if st.State != StateStale || st.Snapshot == nil || st.ErrorKind != KindServer {
		t.Fatalf("stale: %+v", st)
	}

	// old snapshot → stale even without error
	c.advance(Cooldown)
	p.err = nil
	_, _ = s.Refresh(ctx)
	c.advance(StaleAfter + time.Minute)
	st, _ = s.Status()
	if st.State != StateStale || st.ErrorKind != "" {
		t.Fatalf("aged: %+v", st)
	}
}

func TestRateLimitRetryAfter(t *testing.T) {
	s, p, c := setup()
	p.err = &Error{Kind: KindRateLimited, RetryAfter: 5 * time.Minute}
	st, _ := s.Refresh(ctx)
	if st.NextRefreshAt == nil || !st.NextRefreshAt.Equal(c.t.Add(5*time.Minute)) {
		t.Fatalf("retry-after not honored: %+v", st.NextRefreshAt)
	}
	c.advance(time.Minute) // past cooldown, before retry-after
	p.err = nil
	_, _ = s.Refresh(ctx)
	if p.calls != 1 {
		t.Fatal("refreshed during rate limit")
	}
	c.advance(5 * time.Minute)
	st, _ = s.Refresh(ctx)
	if p.calls != 2 || st.State != StateOK {
		t.Fatalf("did not recover: %+v", st)
	}
}

func TestRejectsImplausibleQuote(t *testing.T) {
	s, p, c := setup()
	_, _ = s.Refresh(ctx)
	c.advance(Cooldown)
	p.q = Quote{BTCBRL: 1_000_000, BTCUSD: 11_000_000} // BRL dropped 60x
	st, _ := s.Refresh(ctx)
	if st.State != StateStale || st.ErrorKind != KindBadResponse || st.Snapshot.BTCBRL != 60_000_000 {
		t.Fatalf("bad quote accepted: %+v", st)
	}
	c.advance(Cooldown)
	p.q = Quote{BTCBRL: 0, BTCUSD: 1}
	if st, _ := s.Refresh(ctx); st.ErrorKind != KindBadResponse {
		t.Fatalf("zero accepted: %+v", st)
	}
}

func TestHistoricalWindowAndCache(t *testing.T) {
	s, p, c := setup()
	old := c.t.AddDate(-2, 0, 0)
	if _, err := s.HistoricalUSDBRL(ctx, old); KindOf(err) != KindOutOfRange || p.fxCalls != 0 {
		t.Fatalf("out-of-range should fail fast: %v calls=%d", err, p.fxCalls)
	}
	recent := c.t.AddDate(0, -1, 0)
	r1, err := s.HistoricalUSDBRL(ctx, recent)
	r2, _ := s.HistoricalUSDBRL(ctx, recent)
	if err != nil || r1 != r2 || p.fxCalls != 1 {
		t.Fatalf("cache: %v %d %d calls=%d", err, r1, r2, p.fxCalls)
	}
}
