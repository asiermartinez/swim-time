package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// closingPools is an open pool and one that closes on Friday 2027-01-01.
const closingPools = `[
  {"code": "1", "slug": "works", "name": "Works", "url": "https://example.com/pool", "hours": {"mon-sun": "08:00-21:30"},
   "closure": {"from": "2027-01-01", "reason": "obras", "reason_en": "building works", "url": "https://example.com/news"}},
  {"code": "2", "slug": "open", "name": "Open", "hours": {"mon-sun": "08:00-21:30"}}
]`

// closingSamples are readings of both pools in the week before the closure;
// "works" is the quietest.
func closingSamples() []Sample {
	var out []Sample
	for d := 25; d <= 31; d++ {
		for h := 8; h < 21; h++ {
			for _, m := range []int{0, 30} {
				out = append(out, Sample{T: at(2026, 12, d, h, m), Pool: "works", Count: h},
					Sample{T: at(2026, 12, d, h, m), Pool: "open", Count: 10 * h})
			}
		}
	}
	return out
}

func TestClosureOpenAt(t *testing.T) {
	p := testPools(t, closingPools)[0]
	for _, tt := range []struct {
		at   time.Time
		want bool
	}{
		{at(2026, 12, 31, 21, 29), true},
		{at(2027, 1, 1, 12, 0), false},
		{at(2028, 3, 1, 12, 0), false},
	} {
		if got := p.OpenAt(tt.at); got != tt.want {
			t.Errorf("open at %v = %v, want %v", tt.at, got, tt.want)
		}
	}
}

func TestClosureFeed(t *testing.T) {
	pools := testPools(t, closingPools)
	feed := func(l locale, prev []byte, now time.Time) []byte {
		for _, st := range buildReport(pools, closingSamples(), now).Stats {
			if st.Pool.Slug == "works" {
				return buildCalendar(l, st, prev, now)
			}
		}
		t.Fatal("no stats")
		return nil
	}
	const uid = "works-closed-20270101@swim-time"
	before := feed(en, nil, at(2026, 12, 30, 22, 0))
	s := strings.ReplaceAll(string(before), "\r\n ", "")
	for _, frag := range []string{
		"DTSTART;TZID=Europe/Madrid:20261231T080000\r\n",
		"UID:" + uid + "\r\n",
		"DTSTART;VALUE=DATE:20270101\r\nDTEND;VALUE=DATE:20270102\r\n",
		"SUMMARY:Pool closed for building works\r\n",
		"DESCRIPTION:Works: closed from 1 January 2027 until further notice.",
		"URL:https://example.com/news\r\n",
	} {
		if !strings.Contains(s, frag) {
			t.Errorf("feed lacks %q", frag)
		}
	}
	if strings.Contains(s, "Madrid:2027") {
		t.Error("feed has quiet hours after the closure")
	}

	// While closed: past quiet hours stay, and the notice is there once.
	for _, now := range []time.Time{at(2027, 1, 1, 22, 0), at(2027, 1, 20, 22, 0), at(2027, 6, 1, 22, 0)} {
		before = feed(en, before, now)
		n := 0
		for _, u := range uids(before) {
			if u == uid {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%v: %d closure events, want 1", now, n)
		}
		if kept := strings.Contains(string(before), "Madrid:20261231T"); kept != now.Before(at(2027, 1, 28, 0, 0)) {
			t.Errorf("%v: past quiet hours kept = %v", now, kept)
		}
	}

	if s := string(feed(es, nil, at(2027, 1, 1, 22, 0))); !strings.Contains(s, "SUMMARY:Piscina cerrada por obras\r\n") ||
		!strings.Contains(strings.ReplaceAll(s, "\r\n ", ""), "cerrada desde el 1 de enero de 2027 hasta nuevo aviso") {
		t.Error("Spanish feed lacks the closure notice")
	}
}

func TestClosureReport(t *testing.T) {
	pools := testPools(t, closingPools)
	for _, tt := range []struct {
		name      string
		now       time.Time
		l         locale
		order     string
		note, svg string
		listed    bool
	}{
		{"before", at(2026, 12, 31, 22, 0), en, "works,open", "Closes for building works on 1 January 2027, until further notice.", ">MON<", true},
		{"before es", at(2026, 12, 31, 22, 0), es, "works,open", "Cierra por obras el 1 de enero de 2027, hasta nuevo aviso.", ">LUN<", true},
		{"after", at(2027, 1, 1, 22, 0), en, "open,works", "Closed for building works since 1 January 2027, until further notice.", ">closed<", false},
		{"after es", at(2027, 1, 1, 22, 0), es, "open,works", "Cerrada por obras desde el 1 de enero de 2027, hasta nuevo aviso.", ">cerrada<", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := buildReport(pools, closingSamples(), tt.now)
			if got := r.Stats[0].Pool.Slug + "," + r.Stats[1].Pool.Slug; got != tt.order {
				t.Errorf("order = %s, want %s", got, tt.order)
			}
			dir := t.TempDir()
			readme := filepath.Join(dir, "README.md")
			if err := writeReport(r, tt.l, dir, readme); err != nil {
				t.Fatal(err)
			}
			if err := writeCalendarIndex(r, tt.l, filepath.Join(dir, "cal")); err != nil {
				t.Fatal(err)
			}
			read := func(path string) string {
				b, err := os.ReadFile(filepath.Join(dir, path))
				if err != nil {
					t.Fatal(err)
				}
				return string(b)
			}
			md := read("README.md")
			if strings.Count(md, "\n\n"+tt.note+"\n") != 1 || strings.Contains(md, "No data") || strings.Contains(md, "Sin datos") {
				t.Errorf("README should have only the note %q", tt.note)
			}
			if !strings.Contains(read("works.svg"), tt.svg) {
				t.Errorf("chart lacks %q", tt.svg)
			}
			if got := strings.Contains(read("cal/README.md"), "works.ics"); got != tt.listed {
				t.Errorf("listed in the calendar page = %v, want %v", got, tt.listed)
			}
		})
	}
}
