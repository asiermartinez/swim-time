package main

import (
	"fmt"
	"time"
)

// Closure is a long closure of one pool, like building works, without a known
// end. Delete it from pools.json when the pool reopens.
type Closure struct {
	From string `json:"from"` // first closed day
	// Reason completes "cerrada por …"; ReasonEN completes "closed for …".
	Reason   string `json:"reason"`
	ReasonEN string `json:"reason_en"`
	URL      string `json:"url,omitempty"` // announcement

	from time.Time
}

// parse validates the closure and fills from.
func (c *Closure) parse() error {
	t, err := time.ParseInLocation(time.DateOnly, c.From, loc)
	if err != nil {
		return fmt.Errorf("fecha de cierre no válida %q", c.From)
	}
	if c.Reason == "" || c.ReasonEN == "" {
		return fmt.Errorf("cierre sin motivo en los dos idiomas")
	}
	c.from = t
	return nil
}

// Date returns the first closed day as text in the language with this code.
func (c *Closure) Date(lang string) string { return localeByCode(lang).date(c.from) }

// ClosedOn reports whether the pool's closure covers the date of t.
func (p *Pool) ClosedOn(t time.Time) bool {
	return p.Closure != nil && !t.Before(p.Closure.from)
}
