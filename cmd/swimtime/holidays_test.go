package main

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// holidayPools is twoPools with three holidays in the week of Monday
// 2026-12-21: an early closing on Thursday, a closed Friday, and a public
// holiday on Tuesday.
func holidayPools(t *testing.T) []*Pool {
	t.Helper()
	holidays, err := parseHolidays([]byte(`[
	  {"date": "2026-12-22", "name": "Festivo"},
	  {"date": "2026-12-24", "name": "Nochebuena", "close": "14:30"},
	  {"date": "2026-12-25", "name": "Navidad", "closed": true}
	]`))
	if err != nil {
		t.Fatal(err)
	}
	pools := testPools(t, twoPools)
	for _, p := range pools {
		p.holidays = holidays
	}
	return pools
}

func TestRepoHolidaysJSON(t *testing.T) {
	pools, err := loadPools("../../" + poolsFile)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range pools {
		for _, tt := range []struct {
			at   time.Time
			want bool
		}{
			{at(2026, 12, 24, 14, 29), true},
			{at(2026, 12, 24, 14, 30), false},
			{at(2026, 12, 25, 12, 0), false},
			{at(2027, 1, 1, 12, 0), false},
			{at(2027, 1, 6, 7, 0), false}, // Wednesday: Mendizorrotza usually opens at 06:00
			{at(2027, 1, 6, 8, 0), true},
		} {
			want := tt.want && !p.ClosedOn(tt.at)
			if got := p.OpenAt(tt.at); got != want {
				t.Errorf("%s open at %s = %v, want %v", p.Slug, tt.at.Format("2006-01-02 15:04"), got, want)
			}
		}
	}
}

func TestParseHolidaysErrors(t *testing.T) {
	tests := []struct{ name, doc, want string }{
		{"not json", `{`, "unexpected"},
		{"bad date", `[{"date":"2026-13-01"}]`, "fecha no válida"},
		{"duplicate date", `[{"date":"2026-12-25"},{"date":"2026-12-25"}]`, "fecha repetida"},
		{"bad close", `[{"date":"2026-12-24","close":"14h"}]`, "cierre no válido"},
		{"closed and close", `[{"date":"2026-12-24","close":"14:30","closed":true}]`, "cierre no válido"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseHolidays([]byte(tt.doc)); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %v, want error containing %q", err, tt.want)
			}
		})
	}
}

func TestOpenAtHolidays(t *testing.T) {
	big := holidayPools(t)[0] // 06:00 on weekdays, 08:00 on weekends
	tests := []struct {
		name      string
		day, h, m int
		want      bool
	}{
		{"normal Monday", 21, 6, 0, true},
		{"holiday before the Sunday opening", 22, 7, 59, false},
		{"holiday opening", 22, 8, 0, true},
		{"holiday closing", 22, 21, 29, true},
		{"early closing keeps the weekday opening", 24, 6, 0, true},
		{"last minute before the early closing", 24, 14, 29, true},
		{"early closing", 24, 14, 30, false},
		{"closed", 25, 12, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := big.OpenAt(at(2026, 12, tt.day, tt.h, tt.m)); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestComputeStatsHolidays(t *testing.T) {
	big := computeStats(holidayPools(t), []Sample{
		// Public holiday on a Tuesday: counts as a Sunday, from 08:00.
		{T: at(2026, 12, 22, 7, 0), Pool: "big", Count: 99},
		{T: at(2026, 12, 22, 10, 0), Pool: "big", Count: 5},
		// Early closing on a Thursday: still a Thursday, until 14:30.
		{T: at(2026, 12, 24, 10, 0), Pool: "big", Count: 7},
		{T: at(2026, 12, 24, 15, 0), Pool: "big", Count: 99},
		{T: at(2026, 12, 25, 10, 0), Pool: "big", Count: 99}, // closed
	})[0]
	if big.Samples != 2 {
		t.Errorf("Samples = %d, want 2", big.Samples)
	}
	if big.N[1][20] != 0 || big.Med[sunday][20] != 5 {
		t.Errorf("holiday: Tuesday n=%d, Sunday median=%v; want 0 and 5", big.N[1][20], big.Med[sunday][20])
	}
	if big.Med[3][20] != 7 {
		t.Errorf("Thursday median = %v, want 7", big.Med[3][20])
	}
}

func TestBuildCalendarHolidays(t *testing.T) {
	st := &Stats{Pool: holidayPools(t)[1]}
	for d := range 7 {
		for s := 16; s < 43; s++ { // 08:00–21:30, quieter every slot
			st.Med[d][s], st.N[d][s] = float64(100-s), 1
		}
	}
	st.Med[sunday][20], st.Med[sunday][21] = 1, 1 // Sundays are quietest at 10:00
	st.derive()

	s := strings.ReplaceAll(string(buildCalendar(en, st, nil, at(2026, 12, 21, 22, 0))), "\r\n ", "")
	for _, frag := range []string{
		"DTEND;TZID=Europe/Madrid:20261221T213000\r\n",   // normal Monday
		"DTSTART;TZID=Europe/Madrid:20261222T093000\r\n", // holiday, as a Sunday
		"Pequeña: public holiday. On a typical Sunday there are about 40 people",
		"The quietest hour is 10:00–11:00\\, with about 1.",
		"DTEND;TZID=Europe/Madrid:20261224T143000\r\n", // early closing
		"on a typical Thursday",
		"DTEND;TZID=Europe/Madrid:20261226T213000\r\n",
	} {
		if !strings.Contains(s, frag) {
			t.Errorf("feed lacks %q", frag)
		}
	}
	if strings.Contains(s, ":20261225T") {
		t.Error("feed has events on a closed day")
	}
	for _, w := range st.QuietOn(at(2026, 12, 24, 0, 0)) {
		if w.End*slotMinutes > 14*60+30 {
			t.Errorf("quiet stretch %s ends after the early closing", clockRange(w.Start, w.End))
		}
	}
	if got := st.QuietOn(at(2026, 12, 23, 0, 0)); !slices.Equal(got, st.Quiet[2]) {
		t.Errorf("normal day: got %+v, want %+v", got, st.Quiet[2])
	}
}
