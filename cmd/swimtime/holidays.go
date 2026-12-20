package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// sunday is the weekday whose hours and occupancy public holidays follow.
const sunday = 6

// Holiday is one entry of holidays.json: a date on which the pools don't
// follow their usual hours. By default it is a public holiday, with the hours
// and the occupancy of a Sunday.
type Holiday struct {
	Date string `json:"date"`
	Name string `json:"name"`
	// Close is an early closing time on a day that is otherwise a normal
	// weekday, like Christmas Eve.
	Close string `json:"close,omitempty"`
	// Closed marks the days every pool is closed.
	Closed bool `json:"closed,omitempty"`

	close int // Close in minutes since midnight
}

func loadHolidays(path string) (map[string]*Holiday, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	holidays, err := parseHolidays(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return holidays, nil
}

// parseHolidays decodes and validates the contents of holidays.json, and
// returns the holidays by date.
func parseHolidays(b []byte) (map[string]*Holiday, error) {
	var list []*Holiday
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, err
	}
	byDate := make(map[string]*Holiday, len(list))
	for _, h := range list {
		if _, err := time.Parse(time.DateOnly, h.Date); err != nil {
			return nil, fmt.Errorf("fecha no válida %q", h.Date)
		}
		if byDate[h.Date] != nil {
			return nil, fmt.Errorf("fecha repetida %q", h.Date)
		}
		if h.Close != "" {
			m, err := parseClock(h.Close)
			if err != nil || h.Closed {
				return nil, fmt.Errorf("%s: cierre no válido %q", h.Date, h.Close)
			}
			h.close = m
		}
		byDate[h.Date] = h
	}
	return byDate, nil
}

// holidayOn returns the holiday on the date of t, or nil.
func (p *Pool) holidayOn(t time.Time) *Holiday {
	return p.holidays[t.Format(time.DateOnly)]
}

// DayOn returns the weekday (Monday first) whose occupancy the date of t
// follows: its own, or Sunday on public holidays.
func (p *Pool) DayOn(t time.Time) int {
	if h := p.holidayOn(t); h != nil && h.Close == "" {
		return sunday
	}
	return weekday(t)
}

// spansOn returns the opening spans on the date of t.
func (p *Pool) spansOn(t time.Time) []span {
	if p.ClosedOn(t) {
		return nil
	}
	spans := p.week[p.DayOn(t)]
	h := p.holidayOn(t)
	switch {
	case h == nil:
		return spans
	case h.Closed:
		return nil
	case h.Close == "":
		return spans
	}
	var out []span
	for _, s := range spans {
		if s.close = min(s.close, h.close); s.open < s.close {
			out = append(out, s)
		}
	}
	return out
}

// QuietOn returns the quiet stretches for the date of day: those of the weekday
// it follows, picked again within the opening hours when it closes early.
func (st *Stats) QuietOn(day time.Time) []Stretch {
	if st.Pool.ClosedOn(day) {
		return nil
	}
	d, h := st.Pool.DayOn(day), st.Pool.holidayOn(day)
	switch {
	case h == nil:
		return st.Quiet[d]
	case h.Closed:
		return nil
	case h.Close == "":
		return st.Quiet[d]
	}
	n, spans := st.N[d], st.Pool.spansOn(day)
	for s := range n {
		if !slotWithin(spans, s) {
			n[s] = 0
		}
	}
	return quietStretches(&st.Med[d], &n)
}
