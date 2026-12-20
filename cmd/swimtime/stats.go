package main

import (
	"math"
	"sort"
	"time"
)

// Stats is the aggregated occupancy of one pool over the analysis window.
type Stats struct {
	Pool *Pool
	// Med and N are the median occupancy and sample count per weekday
	// (Monday first) and 30-minute slot. Slots with N == 0 have no data.
	Med [7][slotsPerDay]float64
	N   [7][slotsPerDay]int
	// DayMed and DayN aggregate all weekdays per slot, for the summary.
	DayMed  [slotsPerDay]float64
	DayN    [slotsPerDay]int
	Overall float64 // median of every kept sample
	Max     float64 // highest value of Med
	DayMax  float64 // highest value of DayMed
	// Quiet and DayQuiet are the quiet stretches of each weekday and of the
	// combined day, the one with the quietest hour first.
	Quiet    [7][]Stretch
	DayQuiet []Stretch
	Samples  int
	// Closed is whether the pool's closure has begun. The stats are then
	// empty: what was typical before no longer applies.
	Closed bool
}

// quietShare is the share of a day's hours that count as quiet. Hours start
// every 30 minutes, so they overlap.
const quietShare = 0.25

// Window is a one-hour block (two consecutive slots) starting at Slot.
type Window struct {
	Slot  int
	Value float64 // mean of the two slots' medians
}

// Stretch is a run of quiet slots [Start, End), at least an hour long.
type Stretch struct {
	Start, End int
	Value      float64 // mean of the slots' medians
	Best       Window  // its quietest hour
}

// BestStandsOut reports whether the quietest hour reads as quieter than the
// whole stretch. The mean of a short stretch can be below that of its quietest
// hour. Values are rounded like %.0f does.
func (q Stretch) BestStandsOut() bool {
	return math.RoundToEven(q.Best.Value) < math.RoundToEven(q.Value)
}

func (s *Stats) HasData() bool { return s.Samples > 0 }

// computeStats aggregates samples per pool. Days on which a pool reported
// zero people all day are treated as closed and dropped. Public holidays count
// as Sundays.
func computeStats(pools []*Pool, samples []Sample) []*Stats {
	type dayKey struct {
		pool string
		date string
	}
	byDay := map[dayKey][]Sample{}
	for _, s := range samples {
		k := dayKey{s.Pool, s.T.Format(time.DateOnly)}
		byDay[k] = append(byDay[k], s)
	}

	type bucket struct {
		cells [7][slotsPerDay][]int
		day   [slotsPerDay][]int
		all   []int
	}
	buckets := map[string]*bucket{}
	for _, p := range pools {
		buckets[p.Slug] = &bucket{}
	}
	poolBySlug := map[string]*Pool{}
	for _, p := range pools {
		poolBySlug[p.Slug] = p
	}
	for k, day := range byDay {
		b, p := buckets[k.pool], poolBySlug[k.pool]
		if b == nil || allZero(day) {
			continue
		}
		d, spans := p.DayOn(day[0].T), p.spansOn(day[0].T)
		for _, s := range day {
			slot := minuteOfDay(s.T) / slotMinutes
			if !slotWithin(spans, slot) {
				continue
			}
			b.cells[d][slot] = append(b.cells[d][slot], s.Count)
			b.day[slot] = append(b.day[slot], s.Count)
			b.all = append(b.all, s.Count)
		}
	}

	out := make([]*Stats, len(pools))
	for i, p := range pools {
		b := buckets[p.Slug]
		st := &Stats{Pool: p, Samples: len(b.all), Overall: median(b.all)}
		for d := range 7 {
			for s := range slotsPerDay {
				if v := b.cells[d][s]; len(v) > 0 {
					st.Med[d][s], st.N[d][s] = median(v), len(v)
				}
			}
		}
		for s := range slotsPerDay {
			if v := b.day[s]; len(v) > 0 {
				st.DayMed[s], st.DayN[s] = median(v), len(v)
			}
		}
		st.derive()
		out[i] = st
	}
	return out
}

// derive fills the fields computed from Med, N, DayMed and DayN.
func (st *Stats) derive() {
	st.Max, st.DayMax = 0, 0
	for d := range 7 {
		for s := range slotsPerDay {
			st.Max = max(st.Max, st.Med[d][s])
		}
		st.Quiet[d] = quietStretches(&st.Med[d], &st.N[d])
	}
	for s := range slotsPerDay {
		st.DayMax = max(st.DayMax, st.DayMed[s])
	}
	st.DayQuiet = quietStretches(&st.DayMed, &st.DayN)
}

// quietStretches returns the quiet stretches of a day: every hour among the
// quietest quietShare of its hours, with the ones that touch or overlap joined.
// The stretch with the quietest hour goes first. Ties go to the earliest.
func quietStretches(med *[slotsPerDay]float64, n *[slotsPerDay]int) []Stretch {
	var hours []Window
	for s := 0; s+1 < slotsPerDay; s++ {
		if n[s] > 0 && n[s+1] > 0 {
			hours = append(hours, Window{Slot: s, Value: (med[s] + med[s+1]) / 2})
		}
	}
	if len(hours) == 0 {
		return nil
	}
	values := make([]float64, len(hours))
	for i, h := range hours {
		values[i] = h.Value
	}
	sort.Float64s(values)
	limit := values[int(float64(len(values))*quietShare)]

	var out []Stretch
	for _, h := range hours {
		if h.Value > limit {
			continue
		}
		if last := len(out) - 1; last >= 0 && h.Slot <= out[last].End {
			out[last].End = h.Slot + 2
			if h.Value < out[last].Best.Value {
				out[last].Best = h
			}
			continue
		}
		out = append(out, Stretch{Start: h.Slot, End: h.Slot + 2, Best: h})
	}
	for i := range out {
		st := &out[i]
		for s := st.Start; s < st.End; s++ {
			st.Value += med[s] / float64(st.End-st.Start)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Best.Value < out[j].Best.Value })
	return out
}

func allZero(samples []Sample) bool {
	for _, s := range samples {
		if s.Count != 0 {
			return false
		}
	}
	return true
}

func median(v []int) float64 {
	if len(v) == 0 {
		return 0
	}
	c := append([]int(nil), v...)
	sort.Ints(c)
	m := len(c) / 2
	if len(c)%2 == 1 {
		return float64(c[m])
	}
	return float64(c[m-1]+c[m]) / 2
}
