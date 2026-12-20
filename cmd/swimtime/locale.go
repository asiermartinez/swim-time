package main

import (
	"fmt"
	"time"
)

// locale holds what differs between the language versions of the report:
// the prose lives in one README template per language, the rest here.
type locale struct {
	Code           string // charts and calendars go in a directory with this name
	ReadmePath     string // relative to the repository root
	Readme         string // name of the README template
	CalendarReadme string // name of the template for calendar/<Code>/README.md

	// Chart text. Title and the no-data messages also serve as the charts'
	// accessible names, so they are full phrases.
	Days         [7]string
	Title        string // takes the pool name
	SummaryTitle string
	Max          string // top of the summary's legend
	NoData       string // summary header without data
	NoDataWeeks  string // pool chart without data
	NoDataRow    string // summary row without data
	Closed       string // pool chart and summary row of a closed pool

	Months     [12]string
	DateFormat string // takes the day, the month and the year

	// Calendar text.
	WeekDays   [7]string
	CalName    string // takes the pool name
	CalDesc    string // takes the pool name
	EventTitle string // takes the time range
	EventDesc  string // takes the pool name, the weekday and the people
	// EventHoliday replaces EventDesc on public holidays, which follow Sunday.
	EventHoliday  string // takes the pool name, the weekday and the people
	EventAforo    string // takes the capacity
	EventBest     string // the quietest hour of a longer stretch; takes its time range and the people
	EventQuietest string // added to the stretch with the quietest hour of the day
	ClosureTitle  string // takes the reason
	ClosureDesc   string // takes the pool name and the first closed day
}

// date writes the date of t, like "1 January 2027".
func (l locale) date(t time.Time) string {
	return fmt.Sprintf(l.DateFormat, t.Day(), l.Months[t.Month()-1], t.Year())
}

// reason returns the reason of a closure in the language of l.
func (l locale) reason(c *Closure) string {
	if l.Code == en.Code {
		return c.ReasonEN
	}
	return c.Reason
}

func localeByCode(code string) locale {
	if code == en.Code {
		return en
	}
	return es
}

// locales lists every version `swimtime render` writes.
var locales = []locale{en, es}

var en = locale{
	Code:           "en",
	ReadmePath:     "README.md",
	Readme:         "README.en.md.tmpl",
	CalendarReadme: "calendar.en.md.tmpl",
	Days:           [7]string{"MON", "TUE", "WED", "THU", "FRI", "SAT", "SUN"},
	Title:          "Typical occupancy of %s",
	SummaryTitle:   "Typical occupancy of the indoor municipal pools",
	Max:            "max.",
	NoData:         "No data",
	NoDataWeeks:    "No data in recent weeks",
	NoDataRow:      "no data",
	Closed:         "closed",

	Months:     [12]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
	DateFormat: "%d %s %d",

	WeekDays:      [7]string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"},
	CalName:       "%s pool",
	CalDesc:       "Quietest hours of %s, based on the typical occupancy of each day of the week.",
	EventTitle:    "Pool (Quiet %s)",
	EventDesc:     "%s: on a typical %s there are about %.0f people",
	EventHoliday:  "%s: public holiday. On a typical %s there are about %.0f people",
	EventAforo:    " (capacity %d)",
	EventBest:     " The quietest hour is %s, with about %.0f.",
	EventQuietest: " It is the quietest time of the day.",
	ClosureTitle:  "Pool closed for %s",
	ClosureDesc:   "%s: closed from %s until further notice. This calendar will show quiet hours again when it reopens.",
}

var es = locale{
	Code:           "es",
	ReadmePath:     "es/README.md",
	Readme:         "README.es.md.tmpl",
	CalendarReadme: "calendar.es.md.tmpl",
	Days:           [7]string{"LUN", "MAR", "MIÉ", "JUE", "VIE", "SÁB", "DOM"},
	Title:          "Ocupación típica de %s",
	SummaryTitle:   "Ocupación típica de las piscinas municipales cubiertas",
	Max:            "máx.",
	NoData:         "Sin datos",
	NoDataWeeks:    "Sin datos en las últimas semanas",
	NoDataRow:      "sin datos",
	Closed:         "cerrada",

	Months:     [12]string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"},
	DateFormat: "%d de %s de %d",

	WeekDays:      [7]string{"lunes", "martes", "miércoles", "jueves", "viernes", "sábado", "domingo"},
	CalName:       "Piscina %s",
	CalDesc:       "Horas más tranquilas de %s, según la ocupación típica de cada día de la semana.",
	EventTitle:    "Piscina (Tranquila %s)",
	EventDesc:     "%s: un %s típico hay unas %.0f personas",
	EventHoliday:  "%s: festivo. Un %s típico hay unas %.0f personas",
	EventAforo:    " (aforo %d)",
	EventBest:     " La hora más tranquila es %s, con unas %.0f.",
	EventQuietest: " Es el momento más tranquilo del día.",
	ClosureTitle:  "Piscina cerrada por %s",
	ClosureDesc:   "%s: cerrada desde el %s hasta nuevo aviso. Este calendario volverá a mostrar horas tranquilas cuando reabra.",
}
