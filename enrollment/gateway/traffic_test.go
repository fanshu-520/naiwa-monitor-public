package main

import (
	"encoding/json"
	"testing"
	"time"
)

func TestBilling(t *testing.T) {
	a := time.Date(2026, 2, 28, 0, 0, 0, 0, zone)
	if cycle(a, 31) != "2026-02-28" || cycle(a.Add(-time.Second), 31) != "2026-01-31" {
		t.Fatal("month clamp")
	}
	m := meter{}
	m.sample(counters{100, 200, 99}, a, a)
	a = a.Add(time.Second * 5)
	m.sample(counters{130, 220, 104}, a, a)
	raw, _ := json.Marshal(m)
	var restored meter
	json.Unmarshal(raw, &restored)
	a = a.Add(5 * time.Second)
	restored.sample(counters{7, 8, 4}, a, a)
	u := restored.summary(Plan{}, a)
	if u.In != 37 || u.Out != 28 || u.Total != 65 {
		t.Fatal(u)
	}
	u = restored.summary(Plan{}, a.AddDate(0, 0, 1))
	if u.In != 0 || u.Total != 65 {
		t.Fatal(u)
	}
	if (Plan{Expiry: "2027-02-29"}).valid() || (Plan{GB: -1}).valid() || (Plan{Day: 32}).valid() {
		t.Fatal("validation")
	}
}
