package main

import (
	"slices"
	"testing"
)

func TestMedian(t *testing.T) {
	tests := []struct {
		in   []int
		want float64
	}{
		{nil, 0},
		{[]int{4}, 4},
		{[]int{9, 1, 5}, 5},
		{[]int{8, 2, 4, 6}, 5},
	}
	for _, tt := range tests {
		if got := median(tt.in); got != tt.want {
			t.Errorf("median(%v) = %v, want %v", tt.in, got, tt.want)
		}
	}
	in := []int{3, 1, 2}
	median(in)
	if in[0] != 3 {
		t.Error("median must not reorder its input")
	}
}

func TestComputeStats(t *testing.T) {
	pools := testPools(t, twoPools)
	samples := []Sample{
		// Monday 21: two readings in the 10:00 slot and one at 10:30.
		{T: at(2026, 9, 21, 10, 0), Pool: "big", Count: 10},
		{T: at(2026, 9, 21, 10, 15), Pool: "big", Count: 20},
		{T: at(2026, 9, 21, 10, 30), Pool: "big", Count: 4},
		// Monday 28: another reading in the 10:00 slot.
		{T: at(2026, 9, 28, 10, 5), Pool: "big", Count: 60},
		// Saturday 26 at 07:00 is outside the weekend hours: ignored.
		{T: at(2026, 9, 26, 7, 0), Pool: "big", Count: 99},
		// Unknown pool: ignored.
		{T: at(2026, 9, 21, 10, 0), Pool: "ghost", Count: 1},
		// "small" is closed all day on the 22nd (only zeros): dropped.
		{T: at(2026, 9, 22, 10, 0), Pool: "small", Count: 0},
		{T: at(2026, 9, 22, 11, 0), Pool: "small", Count: 0},
	}
	stats := computeStats(pools, samples)
	big, small := stats[0], stats[1]

	if big.Samples != 4 {
		t.Errorf("big.Samples = %d, want 4", big.Samples)
	}
	if got := big.Med[0][20]; got != 20 || big.N[0][20] != 3 { // median of 10, 20, 60
		t.Errorf("Monday 10:00 = %v (n=%d), want 20 (n=3)", got, big.N[0][20])
	}
	if got := big.Med[0][21]; got != 4 {
		t.Errorf("Monday 10:30 = %v, want 4", got)
	}
	if big.N[5][14] != 0 {
		t.Error("readings outside opening hours must be ignored")
	}
	if big.Max != 20 {
		t.Errorf("Max = %v, want 20", big.Max)
	}
	if big.DayMed[20] != 20 || big.DayN[20] != 3 {
		t.Errorf("DayMed[10:00] = %v (n=%d)", big.DayMed[20], big.DayN[20])
	}
	if got := big.Overall; got != 15 { // median of 4, 10, 20, 60
		t.Errorf("Overall = %v, want 15", got)
	}
	if small.HasData() {
		t.Error("a day with only zeros must be dropped as closed")
	}

	// The only full hour with data is Monday 10:00–11:00.
	only := []Stretch{{Start: 20, End: 22, Value: 12, Best: Window{Slot: 20, Value: 12}}}
	if want := only; !slices.Equal(big.Quiet[0], want) {
		t.Errorf("Quiet[Mon] = %+v, want %+v", big.Quiet[0], want)
	}
	if len(big.Quiet[1]) != 0 {
		t.Errorf("Quiet[Tue] = %+v, want none", big.Quiet[1])
	}
	if want := only; !slices.Equal(big.DayQuiet, want) {
		t.Errorf("DayQuiet = %+v, want %+v", big.DayQuiet, want)
	}
	if big.DayMax != 20 {
		t.Errorf("DayMax = %v, want 20", big.DayMax)
	}
}

func TestQuietStretches(t *testing.T) {
	var med [slotsPerDay]float64
	var n [slotsPerDay]int
	for s := 16; s < 43; s++ { // 08:00–21:30
		med[s], n[s] = 50, 1
	}
	// 26 hours start in the day, so the limit is the 7th quietest. Five are
	// in 14:00–17:00 and two in 09:00–10:30.
	for s, v := range map[int]float64{28: 10, 29: 10, 30: 4, 31: 6, 32: 10, 33: 10, 18: 20, 19: 20, 20: 20} {
		med[s] = v
	}
	got := quietStretches(&med, &n)
	want := []Stretch{
		{Start: 28, End: 34, Value: 50.0 / 6, Best: Window{Slot: 30, Value: 5}},
		{Start: 18, End: 21, Value: 20, Best: Window{Slot: 18, Value: 20}},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	for i, w := range want {
		g := got[i]
		if g.Start != w.Start || g.End != w.End || g.Best != w.Best || !near(g.Value, w.Value) {
			t.Errorf("stretch %d = %+v, want %+v (quietest first)", i, g, w)
		}
	}
}

func TestQuietStretchesEdgeCases(t *testing.T) {
	var med [slotsPerDay]float64
	var n [slotsPerDay]int
	set := func(slot int, v float64) { med[slot], n[slot] = v, 1 }

	if got := quietStretches(&med, &n); len(got) != 0 {
		t.Errorf("no data should give no stretches, got %+v", got)
	}

	set(16, 5) // 08:00, alone: not a full hour
	if got := quietStretches(&med, &n); len(got) != 0 {
		t.Errorf("half an hour should give no stretches, got %+v", got)
	}

	set(20, 9)
	set(21, 1) // 10:00–11:00 averages 5
	set(30, 4)
	set(31, 6) // 15:00–16:00 also averages 5, later
	got := quietStretches(&med, &n)
	if len(got) != 2 || got[0].Start != 20 || got[1].Start != 30 {
		t.Errorf("got %+v; want both ties, the earliest first", got)
	}

	set(17, 5) // 08:00–09:00 is now an hour too, next to a gap
	for _, q := range quietStretches(&med, &n) {
		for s := q.Start; s < q.End; s++ {
			if n[s] == 0 {
				t.Errorf("stretch %+v covers slot %d, which has no data", q, s)
			}
		}
	}
}
