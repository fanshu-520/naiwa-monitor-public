package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCPUModel(t *testing.T) {
	for raw, want := range map[string]string{
		"  Intel(R)   Xeon(R) Platinum 8370C CPU @ 2.80GHz ": "Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz",
		"AMD EPYC 7B13 64-Core Processor": "AMD EPYC 7B13 64-Core Processor",
		"Neoverse-N1": "Neoverse-N1",
		"ARMv8 Processor rev 1 (v8l)": "ARMv8 Processor rev 1 (v8l)",
		"QEMU Virtual CPU version 2.5+": "QEMU Virtual CPU version 2.5+",
		"Undefined": "",
		"host.example.org": "",
		"CPU 192.0.2.1": "",
		"CPU 2001:db8::1": "",
		"model\nSerial: private": "",
		"CPU serial AB1234": "",
		"CPU 01020304abcdef": "",
		"CPU Hostname example": "",
		strings.Repeat("a", 97): "",
	} {
		if got := cleanCPUModel(raw); got != want {
			t.Errorf("cleanCPUModel(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestCPUModelJSON(t *testing.T) {
	for _, name := range []string{"", "Neoverse-N1"} {
		data, err := json.Marshal(Sample{CPUModel: name})
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]any
		if err := json.Unmarshal(data, &fields); err != nil {
			t.Fatal(err)
		}
		got, present := fields["CPUModel"]
		if present != (name != "") || present && got != name {
			t.Fatalf("unexpected CPUModel field: %v", got)
		}
	}
}
