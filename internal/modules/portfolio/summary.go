package portfolio

import (
	"slices"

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
	return compute(st.Transactions, goal, q), nil
}

// compute derives every dashboard number. It is pure, for easy testing.
func compute(txs []Transaction, goal money.Sats, q *Quote) Summary {
	sum := Summary{TxCount: len(txs), GoalSats: goal}

	var costUSD money.Cents
	for _, t := range txs {
		sum.TotalSats += t.Sats
		sum.CostBRL += t.PaidBRL
		switch {
		case t.PaidBRL == 0:
			// free sats cost nothing in any currency
		case t.USDBRLRate == nil:
			sum.PendingRateCount++
		default:
			costUSD += money.BRLToUSD(t.PaidBRL, *t.USDBRLRate)
		}
	}

	sum.RemainingSats = max(goal-sum.TotalSats, 0)
	sum.ProgressPPM = money.RatioPPM(int64(sum.TotalSats), int64(goal))
	sum.Milestones = milestones(sum.TotalSats, goal)

	usdComplete := sum.PendingRateCount == 0
	if usdComplete {
		sum.CostUSD = ptr(costUSD)
	}
	if sum.TotalSats > 0 {
		sum.AvgPriceBRL = ptr(money.PricePerBTC(sum.CostBRL, sum.TotalSats))
		if usdComplete {
			sum.AvgPriceUSD = ptr(money.PricePerBTC(costUSD, sum.TotalSats))
		}
	}

	if q == nil {
		return sum
	}
	sum.HasPrice = true
	at := q.FetchedAt
	sum.PriceAt = &at
	sum.PriceBRL, sum.PriceUSD = ptr(q.BTCBRL), ptr(q.BTCUSD)

	valueBRL := money.ValueOf(sum.TotalSats, q.BTCBRL)
	valueUSD := money.ValueOf(sum.TotalSats, q.BTCUSD)
	sum.ValueBRL, sum.ValueUSD = ptr(valueBRL), ptr(valueUSD)
	sum.RemainingCostBRL = ptr(money.ValueOf(sum.RemainingSats, q.BTCBRL))

	pnl := valueBRL - sum.CostBRL
	sum.PnLBRL = ptr(pnl)
	if sum.CostBRL > 0 {
		sum.PnLBRLPPM = ptr(money.RatioPPM(int64(pnl), int64(sum.CostBRL)))
	}
	if usdComplete {
		pnlUSD := valueUSD - costUSD
		sum.PnLUSD = ptr(pnlUSD)
		if costUSD > 0 {
			sum.PnLUSDPPM = ptr(money.RatioPPM(int64(pnlUSD), int64(costUSD)))
		}
	}
	return sum
}

func milestones(total, goal money.Sats) []Milestone {
	out := make([]Milestone, len(Milestones))
	for i, p := range Milestones {
		// total/goal >= p/100  ⇔  total*100 >= goal*p (no overflow: ≤ 2.1e17)
		out[i] = Milestone{Percent: p, Reached: goal > 0 && int64(total)*100 >= int64(goal)*int64(p)}
	}
	return out
}

func totalSats(txs []Transaction) money.Sats {
	var t money.Sats
	for _, tx := range txs {
		t += tx.Sats
	}
	return t
}

func timeline(txs []Transaction) []Point {
	sorted := slices.Clone(txs)
	slices.SortStableFunc(sorted, func(a, b Transaction) int {
		switch {
		case a.Date < b.Date:
			return -1
		case a.Date > b.Date:
			return 1
		}
		return 0
	})
	out := []Point{}
	var cum money.Sats
	for _, t := range sorted {
		cum += t.Sats
		if n := len(out); n > 0 && out[n-1].Date == t.Date {
			out[n-1].DaySats += t.Sats
			out[n-1].CumSats = cum
			continue
		}
		out = append(out, Point{Date: t.Date, DaySats: t.Sats, CumSats: cum})
	}
	return out
}

func ptr[T any](v T) *T { return &v }
