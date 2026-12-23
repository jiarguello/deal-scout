package deal

import "slices"

// History summarises the lowest effective price of each past day.
// Today is left out, so an offer is never compared with itself.
type History struct {
	Days         int
	LowestCents  int64
	HighestCents int64
	MedianCents  int64
}

// Summarize builds a History from one price per day, in any order.
func Summarize(dailyLows []int64) History {
	if len(dailyLows) == 0 {
		return History{}
	}
	sorted := slices.Sorted(slices.Values(dailyLows))
	mid := len(sorted) / 2
	median := sorted[mid]
	if len(sorted)%2 == 0 {
		median = (sorted[mid-1] + sorted[mid]) / 2
	}
	return History{
		Days:         len(sorted),
		LowestCents:  sorted[0],
		HighestCents: sorted[len(sorted)-1],
		MedianCents:  median,
	}
}
