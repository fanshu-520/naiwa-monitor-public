package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestPublic(t *testing.T) {
	var f frame
	err := json.Unmarshal([]byte(`{"servers":[
		{"id":3,"name":"private","addr":"192.0.2.1","uuid":"OMIT","state":{"cpu":18,"net_in_speed":850,"private":"OMIT"},"host":{"cpu":["OMIT"]}},
		{"id":4,"hide_for_guest":true,"public_note":"OMIT"},
		{"id":5,"name":"private"}
	]}`), &f)
	if err != nil { t.Fatal(err) }
	f.Now = time.Now().UnixMilli()
	for i := range f.Servers { f.Servers[i].Last = time.Now() }
	payload, err := json.Marshal(map[string]any{
		"updated": time.Now().Unix(),
		"nodes": map[int]details{3: {Name: "示例 02"}, 4: {Name: "OMIT"}},
	})
	if err != nil { t.Fatal(err) }
	b, err := render(f, payload)
	if err != nil { t.Fatal(err) }
	s := string(b)
	for _, forbidden := range []string{"192.0", "OMIT", "private", "usage", "uuid"} {
		if strings.Contains(s, forbidden) { t.Fatal("unexpected private field") }
	}
	if !strings.Contains(s, "示例 02") || !strings.Contains(s, "850") || strings.Count(s, `"id"`) != 1 {
		t.Fatal("incorrect public selection")
	}
}

func TestUnavailablePolicy(t *testing.T) {
	f := frame{Now: time.Now().UnixMilli(), Servers: []server{{ID: 3}}}
	for _, raw := range []string{"", "{", `{"updated":1,"nodes":{"3":{}}}`, `{"3":{}}`} {
		b, err := render(f, []byte(raw))
		if err != nil || !strings.Contains(string(b), `"nodes":[]`) { t.Fatal("expected empty list") }
	}
	if _, err := render(frame{}, nil); err == nil { t.Fatal("stale frame") }
	for _, name := range []string{"192.0.2.1", "2001:db8::1", "192 0 2 1", "user@example.org"} {
		if publicName(3, name) != "节点 03" { t.Fatal("expected anonymous fallback") }
	}
}
