package main

import "testing"

func TestNumber(t *testing.T) {
	r := registry{map[string]int{}, map[string]allocation{}}
	for _, x := range []struct {
		id, code string
		n        int
	}{{"a", "SG", 1}, {"b", "US", 1}, {"c", "SG", 2}, {"a", "SG", 1}, {"b", "JP", 1}, {"d", "US", 2}} {
		if r.assign(x.id, x.code).Number != x.n {
			t.Fatal("number")
		}
	}
	if provider("Google Ireland Limited") != "GCP" || provider("192.168.123.234") != "" {
		t.Fatal("provider")
	}
}
