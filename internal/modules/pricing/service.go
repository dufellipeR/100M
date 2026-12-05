package pricing

import (
	"context"
	"errors"
	"sync"
	"time"

	"twentyonem/internal/shared/money"
)

const (
	// Cooldown is the minimum interval between refreshes.
	Cooldown = 30 * time.Second
	// StaleAfter is the snapshot age after which the price is flagged stale.
	StaleAfter = 24 * time.Hour
	// HistoryWindow is how far back the free provider plan serves history.
	HistoryWindow = 364 * 24 * time.Hour
	// maxJump rejects quotes that moved more than 10x from the last snapshot
	// (a >90 % drop or a 10x jump almost certainly means a broken response).
	maxJump = 10
)

// Service implements the pricing use cases.
type Service struct {
	mu       sync.Mutex
	provider Provider
	store    Store
	now      func() time.Time

	fxMu    sync.Mutex
	fxCache map[string]money.Rate
}

// New returns a pricing Service.
func New(p Provider, s Store) *Service {
	return &Service{provider: p, store: s, now: time.Now, fxCache: map[string]money.Rate{}}
}

// Refresh fetches a new quote unless refreshing is currently blocked
// (cooldown or provider rate limit). It always returns the resulting Status;
// the error is only for storage failures.
func (s *Service) Refresh(ctx context.Context) (Status, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.store.Load()
	if err != nil {
		return Status{}, err
	}
	now := s.now()
	if next := nextRefresh(st); next != nil && now.Before(*next) {
		status := s.status(st)
		if status.ErrorKind == "" {
			status.ErrorKind = KindCooldown
			status.ErrorMessage = KindCooldown.Message()
		}
		return status, nil
	}

	q, ferr := s.provider.Spot(ctx)
	if ferr == nil {
		ferr = validate(q, st.LastSnapshot)
	}
	att := &Attempt{At: now.UTC(), OK: ferr == nil}
	if ferr != nil {
		att.ErrorKind = KindOf(ferr)
		var pe *Error
		if errors.As(ferr, &pe) && pe.RetryAfter > 0 {
			t := now.Add(pe.RetryAfter).UTC()
			att.RetryAfter = &t
		}
	} else {
		st.LastSnapshot = &Snapshot{BTCBRL: q.BTCBRL, BTCUSD: q.BTCUSD, FetchedAt: now.UTC()}
	}
	st.LastAttempt = att
	if err := s.store.Save(st); err != nil {
		return Status{}, err
	}
	return s.status(st), nil
}

// Status returns the current health without contacting the provider.
func (s *Service) Status() (Status, error) {
	st, err := s.store.Load()
	if err != nil {
		return Status{}, err
	}
	return s.status(st), nil
}

// Latest returns the last valid snapshot, or nil if none.
func (s *Service) Latest() (*Snapshot, error) {
	st, err := s.store.Load()
	if err != nil {
		return nil, err
	}
	return st.LastSnapshot, nil
}

// HistoricalUSDBRL returns the BRL-per-USD rate of day. Days outside the free
// plan window fail fast with KindOutOfRange; results are cached in memory.
func (s *Service) HistoricalUSDBRL(ctx context.Context, day time.Time) (money.Rate, error) {
	key := day.Format("2006-01-02")
	s.fxMu.Lock()
	r, ok := s.fxCache[key]
	s.fxMu.Unlock()
	if ok {
		return r, nil
	}
	if s.now().Sub(day) > HistoryWindow {
		return 0, &Error{Kind: KindOutOfRange}
	}
	r, err := s.provider.HistoricalUSDBRL(ctx, day)
	if err != nil {
		return 0, err
	}
	if r <= 0 {
		return 0, &Error{Kind: KindBadResponse, Detail: "non-positive rate"}
	}
	s.fxMu.Lock()
	s.fxCache[key] = r
	s.fxMu.Unlock()
	return r, nil
}

func (s *Service) status(st State) Status {
	out := Status{Snapshot: st.LastSnapshot}
	if a := st.LastAttempt; a != nil {
		at := a.At
		out.LastAttemptAt = &at
		if !a.OK {
			out.ErrorKind = a.ErrorKind
			out.ErrorMessage = a.ErrorKind.Message()
		}
	}
	out.NextRefreshAt = nextRefresh(st)
	if out.NextRefreshAt != nil && !s.now().Before(*out.NextRefreshAt) {
		out.NextRefreshAt = nil
	}
	switch {
	case st.LastSnapshot == nil:
		out.State = StateUnavailable
	case out.ErrorKind != "" || s.now().Sub(st.LastSnapshot.FetchedAt) > StaleAfter:
		out.State = StateStale
	default:
		out.State = StateOK
	}
	return out
}

func nextRefresh(st State) *time.Time {
	a := st.LastAttempt
	if a == nil {
		return nil
	}
	next := a.At.Add(Cooldown)
	if a.RetryAfter != nil && a.RetryAfter.After(next) {
		next = *a.RetryAfter
	}
	return &next
}

func validate(q Quote, last *Snapshot) error {
	if q.BTCBRL <= 0 || q.BTCUSD <= 0 {
		return &Error{Kind: KindBadResponse, Detail: "non-positive price"}
	}
	if last != nil && (jumped(q.BTCBRL, last.BTCBRL) || jumped(q.BTCUSD, last.BTCUSD)) {
		return &Error{Kind: KindBadResponse, Detail: "implausible price jump"}
	}
	return nil
}

func jumped(now, before money.Cents) bool {
	if before <= 0 {
		return false
	}
	return int64(now) > int64(before)*maxJump || int64(now)*maxJump < int64(before)
}
