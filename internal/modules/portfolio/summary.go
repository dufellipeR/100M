package portfolio

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"twentyonem/internal/shared/money"
)

func (s *Service) summarize(st State) (Summary, error) {
	goal, err := s.goal.Goal()
	if err != nil {
		return Summary{}, err
	}
	q, err := s.prices.Latest()
	if err != nil {
		return Summary{}, err
	}
	return compute(st.Transactions, goal, q)
}

// BalanceError means a sale would leave the holdings negative on its day.
type BalanceError struct {
	SaleID  string
	Date    string     // YYYY-MM-DD of the sale
	Missing money.Sats // how much is lacking
}

func (e *BalanceError) Error() string {
	d, _ := time.Parse(dateLayout, e.Date)
	return fmt.Sprintf("saldo insuficiente para a venda de %s (faltam %s BTC)",
		d.Format("02/01/2006"), e.Missing.BTCString())
}

// chrono returns txs in ledger order: by day, buys before sales on the same
// day (exchange statements often list a day newest first), then by
// registration time.
func chrono(txs []Transaction) []Transaction {
	out := slices.Clone(txs)
	slices.SortStableFunc(out, func(a, b Transaction) int {
		if c := strings.Compare(a.Date, b.Date); c != 0 {
			return c
		}
		if a.IsSell() != b.IsSell() {
			if a.IsSell() {
				return 1
			}
			return -1
		}
		return a.CreatedAt.Compare(b.CreatedAt)
	})
	return out
}

// ledger replays the transactions in chronological order with the average
// cost method (the one the Receita Federal uses for crypto): a sale writes
// off cost × sold/held and leaves the average price of the rest unchanged.
type ledger struct {
	held, bought, sold money.Sats
	sells, pending     int
	costBRL, costUSD   money.Cents
	realBRL, realUSD   money.Cents
}

func replay(txs []Transaction) (ledger, error) {
	var l ledger
	for _, t := range chrono(txs) {
		paid := t.Paid()
		var paidUSD money.Cents
		switch {
		case paid == 0:
		case t.USDBRLRate == nil:
			l.pending++
		default:
			paidUSD = money.BRLToUSD(paid, *t.USDBRLRate)
		}

		if !t.IsSell() {
			l.held += t.Sats
			l.bought += t.Sats
			l.costBRL += paid
			l.costUSD += paidUSD
			continue
		}
		if t.Sats > l.held {
			return l, &BalanceError{SaleID: t.ID, Date: t.Date, Missing: t.Sats - l.held}
		}
		outBRL := money.Cents(money.MulDiv(int64(l.costBRL), int64(t.Sats), int64(l.held)))
		outUSD := money.Cents(money.MulDiv(int64(l.costUSD), int64(t.Sats), int64(l.held)))
		l.realBRL += paid - outBRL
		l.realUSD += paidUSD - outUSD
		l.costBRL -= outBRL
		l.costUSD -= outUSD
		l.held -= t.Sats
		l.sold += t.Sats
		l.sells++
	}
	return l, nil
}

// compute derives every dashboard number. It is pure, for easy testing.
func compute(txs []Transaction, goal money.Sats, q *Quote) (Summary, error) {
	l, err := replay(txs)
	if err != nil {
		return Summary{}, err
	}
	sum := Summary{
		TxCount: len(txs), SellCount: l.sells, GoalSats: goal,
		TotalSats: l.held, BoughtSats: l.bought, SoldSats: l.sold,
		PendingRateCount: l.pending,
		CostBRL:          l.costBRL,
		RealizedBRL:      l.realBRL,
	}

	sum.ProgressPPM = money.RatioPPM(int64(sum.TotalSats), int64(goal))
	sum.Milestones = milestones(sum.TotalSats, goal)

	usdComplete := l.pending == 0
	if usdComplete {
		sum.CostUSD = ptr(l.costUSD)
		sum.RealizedUSD = ptr(l.realUSD)
	}
	if sum.TotalSats > 0 {
		sum.AvgPriceBRL = ptr(money.PricePerBTC(sum.CostBRL, sum.TotalSats))
		if usdComplete {
			sum.AvgPriceUSD = ptr(money.PricePerBTC(l.costUSD, sum.TotalSats))
		}
	}

	if q == nil {
		return sum, nil
	}
	sum.HasPrice = true
	at := q.FetchedAt
	sum.PriceAt = &at
	sum.PriceBRL, sum.PriceUSD = ptr(q.BTCBRL), ptr(q.BTCUSD)

	valueBRL := money.ValueOf(sum.TotalSats, q.BTCBRL)
	valueUSD := money.ValueOf(sum.TotalSats, q.BTCUSD)
	sum.ValueBRL, sum.ValueUSD = ptr(valueBRL), ptr(valueUSD)

	pnl := valueBRL - sum.CostBRL
	sum.PnLBRL = ptr(pnl)
	if sum.CostBRL > 0 {
		sum.PnLBRLPPM = ptr(money.RatioPPM(int64(pnl), int64(sum.CostBRL)))
	}
	if usdComplete {
		pnlUSD := valueUSD - l.costUSD
		sum.PnLUSD = ptr(pnlUSD)
		if l.costUSD > 0 {
			sum.PnLUSDPPM = ptr(money.RatioPPM(int64(pnlUSD), int64(l.costUSD)))
		}
	}
	return sum, nil
}

func milestones(total, goal money.Sats) []Milestone {
	out := make([]Milestone, len(Milestones))
	for i, p := range Milestones {
		// total/goal >= p/100  ⇔  total*100 >= goal*p (no overflow: ≤ 2.1e17)
		out[i] = Milestone{Percent: p, Reached: goal > 0 && int64(total)*100 >= int64(goal)*int64(p)}
	}
	return out
}

// totalSats is the current holdings (order does not matter for the total).
func totalSats(txs []Transaction) money.Sats {
	var t money.Sats
	for _, tx := range txs {
		t += tx.Delta()
	}
	return t
}

func timeline(txs []Transaction) []Point {
	out := []Point{}
	var cum money.Sats
	for _, t := range chrono(txs) {
		cum += t.Delta()
		if n := len(out); n > 0 && out[n-1].Date == t.Date {
			out[n-1].DaySats += t.Delta()
			out[n-1].CumSats = cum
			continue
		}
		out = append(out, Point{Date: t.Date, DaySats: t.Delta(), CumSats: cum})
	}
	return out
}

func ptr[T any](v T) *T { return &v }
