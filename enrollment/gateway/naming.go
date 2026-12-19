package main

import (
	"encoding/json"
	"fmt"
	mm "github.com/oschwald/maxminddb-golang"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var publicLabel = regexp.MustCompile(`^[\p{L}\p{N} _·()（）\[\]／/—-]{1,48}$`)
var addressLike = regexp.MustCompile(`[0-9]{1,3}[ _/-][0-9]{1,3}[ _/-][0-9]{1,3}[ _/-][0-9]{1,3}|[0-9]{8,}`)
var generated = regexp.MustCompile(`^[a-z]+-[a-z]+$`)

func validName(name string) bool {
	return publicLabel.MatchString(name) && !addressLike.MatchString(name)
}

type nodeInfo struct {
	State counters  `json:"state"`
	Last  time.Time `json:"last_active"`
	Geo   struct {
		CC string `json:"country_code"`
		IP struct {
			V4 string `json:"ipv4_addr"`
			V6 string `json:"ipv6_addr"`
		} `json:"ip"`
	} `json:"geoip"`
	ID               uint64
	UUID, Name, Note string
	PublicNote       string              `json:"public_note"`
	DisplayIndex     int                 `json:"display_index"`
	Hidden           bool                `json:"hide_for_guest"`
	DDNS             bool                `json:"enable_ddns"`
	Profiles         []uint64            `json:"ddns_profiles"`
	Overrides        map[string][]string `json:"override_ddns_domains"`
}

func dashboard(token, method, path, body string, data any) bool {
	req, err := http.NewRequest(method, "http://127.0.0.1:8008/api/v1/server"+path, strings.NewReader(body))
	if err != nil {
		return false
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Real-IP", "127.0.0.1")
	res, err := verifier.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	out := struct {
		Success bool
		Data    any
	}{Data: data}
	return res.StatusCode == 200 && json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&out) == nil && out.Success
}

type profile struct {
	Name     string `json:"name,omitempty"`
	Usage    *Usage `json:"usage,omitempty"`
	ASN      uint   `json:"asn,omitempty"`
	Country  string `json:"country"`
	State    string `json:"region,omitempty"`
	Provider string `json:"provider,omitempty"`
	Number   int    `json:"serial"`
	Mbps     int    `json:"mbps,omitempty"`
}
type allocation struct {
	Code      string
	Number    int
	Automatic string
}
type registry struct {
	Next  map[string]int
	Slots map[string]allocation
}

var reg = registry{map[string]int{}, map[string]allocation{}}
var titles = map[string]string{}
var places = map[string][]any{}
var settings = map[uint64]int{}
var city, asn *mm.Reader

// An empty or invalid policy must never select all servers.
type publicPolicy struct {
	ids       map[uint64]bool
	usage     bool
	syncNames bool
}

func readPolicy() (publicPolicy, error) {
	p := publicPolicy{ids: make(map[uint64]bool)}
	p.usage = os.Getenv("NAIWA_PUBLIC_USAGE") == "1"
	p.syncNames = os.Getenv("NAIWA_SYNC_NAMES") == "1"
	if list := strings.TrimSpace(os.Getenv("NAIWA_PUBLIC_IDS")); list != "" {
		for _, part := range strings.Split(list, ",") {
			id, err := strconv.ParseUint(strings.TrimSpace(part), 10, 64)
			if err != nil || id == 0 {
				return publicPolicy{}, fmt.Errorf("invalid NAIWA_PUBLIC_IDS")
			}
			p.ids[id] = true
		}
	}
	return p, nil
}

func (p publicPolicy) publish(s nodeInfo, v profile, usage Usage, e *Entry) (profile, bool) {
	if !p.ids[s.ID] || s.Hidden {
		return profile{}, false
	}
	// Prefer labels explicitly chosen for display. Internal names stay private.
	v.Name, v.Usage = "", nil
	if e != nil && e.Active && validName(e.PublicName) {
		v.Name = e.PublicName
	} else if p.syncNames && validName(s.Name) {
		v.Name = s.Name
	} else if v.Country != "" && v.Number > 0 {
		v.Name = v.title()
	}
	if p.usage {
		v.Usage = &usage
	}
	return v, true
}

const root = "/opt/nezha/geo/"
const output = "/run/naiwa-join/profile.json"

func loadFile(path string, v any, optional bool) {
	b, err := os.ReadFile(path)
	if optional && os.IsNotExist(err) {
		return
	}
	if err != nil || json.Unmarshal(b, v) != nil {
		log.Fatal("invalid geography configuration ", path)
	}
}
func persist(path string, b []byte, mode os.FileMode) bool {
	tmp := path + ".next"
	return os.WriteFile(tmp, b, 0600) == nil && os.Chmod(tmp, mode) == nil && os.Rename(tmp, path) == nil
}

var regions = map[string]string{
	"Oregon": "俄勒冈州", "California": "加利福尼亚州", "Washington": "华盛顿州", "Virginia": "弗吉尼亚州", "New York": "纽约州", "Texas": "得克萨斯州", "Iowa": "艾奥瓦州", "South Carolina": "南卡罗来纳州", "Illinois": "伊利诺伊州", "Florida": "佛罗里达州", "Nevada": "内华达州", "Georgia": "佐治亚州", "Ohio": "俄亥俄州", "Arizona": "亚利桑那州", "New Jersey": "新泽西州", "Tokyo": "东京都", "Osaka": "大阪府", "Seoul": "首尔", "England": "英格兰", "Hesse": "黑森州", "Ontario": "安大略省", "New South Wales": "新南威尔士州"}

func provider(org string) string {
	up := strings.ToUpper(org)
	for _, v := range [][2]string{{"ORACLE", "Oracle"}, {"GOOGLE", "GCP"}, {"DATAWAVE", "DataWave"}, {"PCCW IMS", "PCCW"}, {"AMAZON", "AWS"}, {"MICROSOFT", "Azure"}, {"DIGITALOCEAN", "DigitalOcean"}, {"HETZNER", "Hetzner"}, {"ALIBABA", "阿里云"}, {"TENCENT", "腾讯云"}, {"CLOUDFLARE", "Cloudflare"}} {
		if strings.Contains(up, v[0]) {
			return v[1]
		}
	}
	clean := strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '-' || r == ' ' {
			return r
		}
		return -1
	}, org))
	if validName(clean) {
		return clean
	}
	return ""
}
func locate(s nodeInfo) (string, profile) {
	var p profile
	ip := net.ParseIP(s.Geo.IP.V4)
	if ip == nil {
		ip = net.ParseIP(s.Geo.IP.V6)
	}
	cc := strings.ToUpper(s.Geo.CC)
	var loc struct {
		Country struct {
			Code string `maxminddb:"iso_code"`
		} `maxminddb:"country"`
		States []struct {
			Names map[string]string `maxminddb:"names"`
		} `maxminddb:"subdivisions"`
	}
	var network struct {
		ASN uint   `maxminddb:"autonomous_system_number"`
		Org string `maxminddb:"autonomous_system_organization"`
	}
	if ip != nil {
		city.Lookup(ip, &loc)
		asn.Lookup(ip, &network)
		p.ASN = network.ASN
		p.Provider = provider(network.Org)
		if cc == "" || cc == "ZZ" {
			cc = loc.Country.Code
		}
		if cc == loc.Country.Code && cc != "HK" && cc != "MO" && cc != "SG" && len(loc.States) > 0 {
			n := loc.States[0].Names
			state := n["zh-CN"]
			if state == "" {
				state = n["en"]
				if cn := regions[state]; cn != "" {
					state = cn
				}
			}
			if validName(state) {
				p.State = state
			}
		}
	}
	if a := places[cc]; len(a) > 0 {
		p.Country, _ = a[0].(string)
	} else if len(cc) == 2 {
		p.Country = cc
	}
	if !validName(p.Country) || cc == "ZZ" {
		return "", profile{}
	}
	if p.Country == p.State {
		p.State = ""
	}
	return cc, p
}
func (r *registry) assign(id, cc string) allocation {
	a := r.Slots[id]
	if a.Code != cc {
		r.Next[cc]++
		a.Code = cc
		a.Number = r.Next[cc]
		r.Slots[id] = a
	}
	return a
}
func (p profile) title() string {
	loc := p.Country
	if p.State != "" {
		loc += " · " + p.State
	}
	return fmt.Sprintf("%s %02d", loc, p.Number)
}

func syncNames(token string, policy publicPolicy) {
	var nodes []nodeInfo
	if !dashboard(token, "GET", "", "", &nodes) {
		os.Remove(output)
		log.Print("name sync unavailable")
		return
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].ID < nodes[j].ID })
	old, _ := json.Marshal(reg)
	profiles := map[uint64]profile{}
	display := map[string]string{}
	curr := map[uint64]planRow{}
	now := time.Now()
	for _, s := range nodes {
		if s.ID == 0 || s.UUID == "" {
			continue
		}
		mu.Lock()
		e := records[s.UUID]
		mu.Unlock()
		cc, p := locate(s)
		if cc != "" {
			a := reg.assign(s.UUID, cc)
			p.Number = a.Number
			p.Mbps = settings[s.ID]
			if e != nil && e.Mbps > 0 {
				p.Mbps = e.Mbps
			}
		}
		mu.Lock()
		contract, has := plans[s.UUID]
		mu.Unlock()
		if !has && e != nil {
			contract = e.Contract
		}
		m := meters[s.UUID]
		if m == nil {
			m = &meter{}
			meters[s.UUID] = m
		}
		m.sample(s.State, s.Last, now)
		usage := m.summary(contract, now)
		if visible, ok := policy.publish(s, p, usage, e); ok {
			profiles[s.ID] = visible
		}
		curr[s.ID] = planRow{s.ID, s.Name, usage.Plan, s.UUID}
		display[s.UUID] = s.Name
		if !policy.syncNames || e == nil || !e.Active {
			continue
		}
		a := reg.Slots[s.UUID]
		name := e.PublicName
		auto := e.Auto && name == ""
		if auto && cc != "" {
			name = p.title()
		}
		if !validName(name) {
			continue
		}
		if a.Automatic != "" && s.Name != a.Automatic {
			continue
		}
		if a.Automatic == "" && !generated.MatchString(s.Name) {
			continue
		}
		if s.Note != "" || s.PublicNote != "" || s.Hidden || s.DisplayIndex != 0 || s.DDNS || len(s.Profiles) > 0 || len(s.Overrides) > 0 {
			continue
		}
		if s.Name != name {
			body, _ := json.Marshal(map[string]string{"name": name})
			if !dashboard(token, "PATCH", fmt.Sprintf("/%d", s.ID), string(body), nil) {
				log.Print("name update failed")
				continue
			}
		}
		display[s.UUID] = name
		if auto {
			a.Automatic = name
			reg.Slots[s.UUID] = a
		} else {
			mu.Lock()
			if records[e.ID] == e {
				next := *e
				next.PublicName = ""
				next.Auto = false
				if commit(e.ID, &next) != nil {
					log.Print("name persistence failed")
				}
			}
			mu.Unlock()
		}
	}
	mu.Lock()
	for id, v := range curr {
		if val, ok := plans[v.key]; ok {
			v.Plan = val
			curr[id] = v
		}
	}
	rowsByID = curr
	titles = display
	mu.Unlock()
	saveUsage(now)
	b, _ := json.Marshal(reg)
	if string(old) != string(b) && !persist("allocation.json", b, 0600) {
		log.Fatal("allocation persistence failed")
	}
	// Renew even when metrics do not change. The reader rejects stale policies.
	snapshot, err := json.Marshal(map[string]any{"updated": now.Unix(), "nodes": profiles})
	if err != nil || !persist(output, snapshot, 0644) {
		os.Remove(output)
		log.Print("public profile write failed")
	}
}
func naming() {
	policy, err := readPolicy()
	if err != nil {
		log.Fatal(err)
	}
	os.Remove(output)
	raw, err := os.ReadFile(filepath.Join(os.Getenv("CREDENTIALS_DIRECTORY"), "naming"))
	if err != nil || strings.TrimSpace(string(raw)) == "" {
		log.Fatal("missing naming credential")
	}
	token := strings.TrimSpace(string(raw))
	loadFile(root+"places.json", &places, false)
	loadFile(root+"bandwidth.json", &settings, true)
	loadFile("plans.json", &plans, true)
	loadFile("traffic.json", &meters, true)
	loadFile("allocation.json", &reg, true)
	city, err = mm.Open(root + "city.mmdb")
	if err != nil {
		log.Fatal(err)
	}
	asn, err = mm.Open(root + "asn.mmdb")
	if err != nil {
		log.Fatal(err)
	}
	for {
		syncNames(token, policy)
		time.Sleep(5 * time.Second)
	}
}
