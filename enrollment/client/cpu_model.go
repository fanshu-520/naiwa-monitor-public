package main

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
)

// Only use the processor's model label. Never fall back to system or device IDs.
func readCPUModel(parent context.Context) string {
	ctx, cancel := context.WithTimeout(parent, 4*time.Second)
	defer cancel()
	info, err := cpu.InfoWithContext(ctx)
	if err != nil {
		return ""
	}
	for _, c := range info {
		if model := cleanCPUModel(c.ModelName); model != "" {
			return model
		}
	}
	return ""
}

var (
	modelText = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9 ®™()@._+-]*$`)
	privateText = regexp.MustCompile(`(?i)serial|hostname|uuid|machine[-_ ]?id|[0-9a-f]{12}|[0-9]{8}|[0-9]+([._-][0-9]+){3}|[^0-9]\.|\.([^0-9]|$)|[^ ]@|@[^ ]`)
)

func cleanCPUModel(raw string) string {
	if strings.ContainsAny(raw, "\r\n\x00") {
		return ""
	}
	name := strings.Join(strings.Fields(raw), " ")
	switch strings.ToLower(name) {
	case "", "unknown", "undefined", "not available", "none":
		return ""
	}
	if len(name) > 96 || !modelText.MatchString(name) || privateText.MatchString(name) {
		return ""
	}
	return name
}
