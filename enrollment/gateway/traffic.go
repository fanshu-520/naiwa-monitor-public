package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"time"
)

var zone = time.FixedZone("UTC+8", 8*3600)

type Plan struct {
	Unit    string  `json:"unit"`
	Ceiling int     `json:"ceiling"`
	GB      float64 `json:"gb"`
	Day     int     `json:"day"`
	Mode    string  `json:"mode"`
	Expiry  string  `json:"expiry"`
}

func (p Plan) valid() bool {
	if p.Unit != "" && p.Unit != "GB" && p.Unit != "GiB" && p.Unit != "TB" && p.Unit != "TiB" {
		return false
	}
	if p.Expiry != "" {
		if _, err := time.Parse("2006-01-02", p.Expiry); err != nil || p.Expiry < "2000-01-01" || p.Expiry > "2199-12-31" {
			return false
		}
	}
	return p.Ceiling >= 0 && p.Ceiling <= 1000000 && p.GB >= 0 && p.GB <= 1e7 && p.Day >= 0 && p.Day <= 31 && (p.Mode == "" || p.Mode == "both" || p.Mode == "out" || p.Mode == "in")
}

type counters struct {
	In  uint64 `json:"net_in_transfer"`
	Out uint64 `json:"net_out_transfer"`
	Up  uint64 `json:"uptime"`
}
type pair struct{ In, Out uint64 }
type meter struct {
	Prev     counters
	Last     int64
	Start    string
	Days     map[string]pair
	Archived pair
}
type Usage struct {
	Plan
	Start string `json:"start"`
	Since string `json:"since"`
	In    uint64 `json:"in"`
	Out   uint64 `json:"out"`
	Total uint64 `json:"total"`
}

var meters = map[string]*meter{}
var plans = map[string]Plan{}

type planRow struct {
	ID   uint64
	Name string
	Plan Plan
	key  string
}

var rowsByID = map[uint64]planRow{}

func planRequest(w http.ResponseWriter, id uint64, p *Plan) {
	if p == nil {
		list := make([]planRow, 0, len(rowsByID))
		for _, v := range rowsByID {
			list = append(list, v)
		}
		sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
		send(w, list)
		return
	}
	row, ok := rowsByID[id]
	if !ok || !p.valid() {
		w.WriteHeader(400)
		return
	}
	next := map[string]Plan{}
	for k, v := range plans {
		next[k] = v
	}
	next[row.key] = *p
	raw, _ := json.Marshal(next)
	if !persist("plans.json", raw, 0600) {
		w.WriteHeader(500)
		return
	}
	plans = next
	row.Plan = *p
	rowsByID[id] = row
	send(w, true)
}
func cycle(t time.Time, d int) string {
	t = t.In(zone)
	if d < 1 {
		d = 1
	}
	first := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, zone)
	at := func(f time.Time) time.Time { return f.AddDate(0, 0, min(d, f.AddDate(0, 1, -1).Day())-1) }
	if t.Before(at(first)) {
		first = first.AddDate(0, -1, 0)
	}
	return at(first).Format(time.DateOnly)
}
func delta(now, old uint64, reboot bool) uint64 {
	if reboot {
		return now
	}
	if now < old {
		return 0
	}
	return now - old
}
func (m *meter) sample(v counters, last time.Time, now time.Time) {
	if v.Up == 0 || last.Unix() <= m.Last || now.Sub(last).Abs() > time.Minute {
		return
	}
	day := last.In(zone).Format(time.DateOnly)
	if m.Start == "" {
		m.Start = day
	}
	if m.Days == nil {
		m.Days = map[string]pair{}
	}
	if m.Last != 0 {
		x := m.Days[day]
		reset := v.Up+2 < m.Prev.Up
		x.In += delta(v.In, m.Prev.In, reset)
		x.Out += delta(v.Out, m.Prev.Out, reset)
		m.Days[day] = x
	}
	m.Prev = v
	m.Last = last.Unix()
}
func (m *meter) summary(p Plan, t time.Time) Usage {
	if p.Day == 0 {
		p.Day = 1
	}
	if p.Mode == "" {
		p.Mode = "both"
	}
	u := Usage{Plan: p, Since: cycle(t, p.Day), Start: m.Start, Total: m.Archived.In + m.Archived.Out}
	cut := t.In(zone).AddDate(0, 0, -70).Format(time.DateOnly)
	for d, x := range m.Days {
		if d >= u.Since {
			u.In += x.In
			u.Out += x.Out
		}
		u.Total += x.In + x.Out
		if d < cut {
			m.Archived.In += x.In
			m.Archived.Out += x.Out
			delete(m.Days, d)
		}
	}
	return u
}

var savedAt time.Time

func saveUsage(t time.Time) {
	if t.Sub(savedAt) < time.Minute {
		return
	}
	raw, err := json.Marshal(meters)
	if err != nil || !persist("traffic.json", raw, 0600) {
		log.Print("traffic checkpoint failed")
		return
	}
	savedAt = t
}
