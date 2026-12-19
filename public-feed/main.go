package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

const target = "/run/naiwa-public/live.json"

type server struct {
	ID      int       `json:"id"`
	Hidden  bool      `json:"hide_for_guest"`
	Country string    `json:"country_code"`
	Last    time.Time `json:"last_active"`
	Host    struct {
		Processors []string `json:"cpu"`
		Arch string `json:"arch"`
		Memory uint64 `json:"mem_total"`
		Disk   uint64 `json:"disk_total"`
	} `json:"host"`
	State struct {
		CPU    float64 `json:"cpu"`
		Used   uint64  `json:"mem_used"`
		Disk   uint64  `json:"disk_used"`
		Uptime uint64  `json:"uptime"`
		In     uint64  `json:"net_in_speed"`
		Out    uint64  `json:"net_out_speed"`
	} `json:"state"`
}
type frame struct {
	Now     int64    `json:"now"`
	Servers []server `json:"servers"`
}

func percent(used, total uint64) any {
	if total == 0 {
		return nil
	}
	return min(100.0, float64(used)*100/float64(total))
}

var label = regexp.MustCompile(`^[\p{L}\p{N} _·()（）\[\]／/—-]{1,48}$`)
var address = regexp.MustCompile(`[0-9]{1,3}[ _/-][0-9]{1,3}[ _/-][0-9]{1,3}[ _/-][0-9]{1,3}|[0-9]{8,}`)

func publicName(id int, alias string) string {
	name := strings.TrimSpace(alias)
	if label.MatchString(name) && !address.MatchString(name) {
		return name
	}
	return fmt.Sprintf("节点 %02d", id)
}

type Usage struct {
	Unit    string  `json:"unit"`
	Ceiling int     `json:"ceiling"`
	GB      float64 `json:"gb"`
	Day     int     `json:"day"`
	Mode    string  `json:"mode"`
	Expiry  string  `json:"expiry"`
	Start   string  `json:"start"`
	Since   string  `json:"since"`
	In      uint64  `json:"in"`
	Out     uint64  `json:"out"`
	Total   uint64  `json:"total"`
}
type details struct {
	Name     string `json:"name,omitempty"`
	Usage    *Usage `json:"usage,omitempty"`
	ASN      uint   `json:"asn,omitempty"`
	Country  string `json:"country"`
	Region   string `json:"region,omitempty"`
	Provider string `json:"provider,omitempty"`
	Serial   int    `json:"serial"`
	Mbps     int    `json:"mbps,omitempty"`
}

func render(f frame, raw []byte) ([]byte, error) {
	t := time.UnixMilli(f.Now)
	if time.Since(t).Abs() > 10*time.Second {
		return nil, errors.New("stale frame")
	}
	// An authenticated WebSocket can contain private nodes and may not include
	// the guest visibility flag. Require a recent, separate inventory decision.
	var policy struct {
		Updated int64           `json:"updated"`
		Nodes   map[int]details `json:"nodes"`
	}
	if json.Unmarshal(raw, &policy) != nil || time.Since(time.Unix(policy.Updated, 0)).Abs() > 20*time.Second {
		policy.Nodes = nil
	}
	nodes := make([]map[string]any, 0, 2)
	for _, s := range f.Servers {
		d, listed := policy.Nodes[s.ID]
		if s.ID < 1 || s.Hidden || !listed {
			continue
		}
		live := t.Sub(s.Last).Abs() < 30*time.Second
		row := map[string]any{"id": s.ID, "name": publicName(s.ID, d.Name), "on": live}
		d.Name = ""
		for _, v := range s.Host.Processors {
			if name:=cpuLabel(v);name!=""{row["cpuModel"]=name;break}
		}
		switch s.Host.Arch {
		case "amd64", "x86_64": row["arch"]="x86_64"
		case "aarch64", "arm64": row["arch"]="ARM64"
		}
		if len(s.Country) == 2 && strings.Trim(s.Country, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz") == "" {
			row["cc"] = strings.ToUpper(s.Country)
		}
		valid := true
		for _, v := range []string{d.Country, d.Region, d.Provider} {
			if v != "" && (!label.MatchString(v) || address.MatchString(v)) {
				valid = false
			}
		}
		if valid {
			row["info"] = d
		}
		if live {
			row["down"] = s.State.In
			row["up"] = s.State.Out
			if s.ID != 0 {
				row["cpu"] = s.State.CPU
				row["ram"] = percent(s.State.Used, s.Host.Memory)
				row["disk"] = percent(s.State.Disk, s.Host.Disk)
				row["minutes"] = s.State.Uptime / 60
			}
		}
		nodes = append(nodes, row)
	}
	return json.Marshal(map[string]any{"now": f.Now, "nodes": nodes})
}
func collect(token string) error {
	h := http.Header{}
	h.Set("Authorization", "Bearer "+token)
	h.Set("X-Real-IP", "127.0.0.1")
	d := websocket.Dialer{HandshakeTimeout: 5 * time.Second}
	ws, _, err := d.Dial("ws://127.0.0.1:8008/api/v1/ws/server", h)
	if err != nil {
		return err
	}
	defer ws.Close()
	ws.SetReadLimit(1 << 20)
	for {
		var f frame
		ws.SetReadDeadline(time.Now().Add(12 * time.Second))
		if err = ws.ReadJSON(&f); err != nil {
			return err
		}
		raw, readErr := os.ReadFile("/run/naiwa-join/profile.json")
		if readErr != nil {
			raw = nil
		}
		data, err := render(f, raw)
		if err != nil {
			return err
		}
		if err = os.WriteFile(target+".tmp", data, 0644); err != nil {
			return err
		}
		if err = os.Rename(target+".tmp", target); err != nil {
			return err
		}
	}
}
func main() {
	raw, err := os.ReadFile(filepath.Join(os.Getenv("CREDENTIALS_DIRECTORY"), "read"))
	if err != nil || strings.TrimSpace(string(raw)) == "" {
		log.Fatal("missing read credential")
	}
	for {
		if collect(strings.TrimSpace(string(raw))) != nil {
			os.Remove(target)
			log.Print("metrics stream unavailable; reconnecting")
			time.Sleep(5 * time.Second)
		}
	}
}
