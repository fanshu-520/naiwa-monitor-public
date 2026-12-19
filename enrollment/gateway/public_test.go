package main

import "testing"

func TestVisibilityPolicy(t *testing.T) {
	t.Setenv("NAIWA_PUBLIC_IDS", "")
	t.Setenv("NAIWA_PUBLIC_USAGE", "0")
	t.Setenv("NAIWA_SYNC_NAMES", "0")
	n := nodeInfo{ID: 3, Name: "Private"}
	base := profile{Name: "Private", Country: "示例", Number: 2, Usage: &Usage{}}
	p, err := readPolicy()
	if err != nil { t.Fatal(err) }
	if _, ok := p.publish(n, base, Usage{}, nil); ok { t.Fatal("empty selection") }

	t.Setenv("NAIWA_PUBLIC_IDS", "2, 3")
	p, err = readPolicy()
	if err != nil { t.Fatal(err) }
	got, ok := p.publish(n, base, Usage{}, nil)
	if !ok || got.Name != "示例 02" || got.Usage != nil {
		t.Fatal("expected generated alias without billing")
	}
	n.Hidden = true
	if _, ok := p.publish(n, base, Usage{}, nil); ok { t.Fatal("hidden server") }
	n.Hidden = false
	t.Setenv("NAIWA_PUBLIC_USAGE", "1")
	p, err = readPolicy()
	if err != nil { t.Fatal(err) }
	got, ok = p.publish(n, base, Usage{Total: 42}, &Entry{Active: true, PublicName: "公开"})
	if !ok || got.Name != "公开" || got.Usage == nil || got.Usage.Total != 42 {
		t.Fatal("explicit alias and billing opt-in")
	}
}

func TestInvalidSelection(t *testing.T) {
	for _, invalid := range []string{"*", "0", "3,x", "-1", "3,"} {
		t.Setenv("NAIWA_PUBLIC_IDS", invalid)
		if _, err := readPolicy(); err == nil { t.Fatal("invalid selection accepted") }
	}
}
