package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	pb "github.com/nezhahq/agent/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"io"
	"log"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

const adminPath = "/dashboard/naiwa/"
const db = "nodes.json"

var mu sync.Mutex
var records = map[string]*Entry{}
var upstream string
var api pb.NezhaServiceClient
var fmtKey = regexp.MustCompile("^[a-f0-9]{64}$")
var digestTools map[string]string

type Entry struct {
	Contract        Plan
	Auto            bool
	Mbps            int
	PublicName      string
	ID, Label, Kind string
	Created         int64
	Active          bool
	Hash            string
	pipe            *pipe
}
type View struct {
	ID, Label, Kind string
	Created         int64
	Active          bool
	Last            int64
}
type pipe struct {
	model string
	lock      sync.Mutex
	revoked   bool
	last      time.Time
	refreshed time.Time
	cancel    context.CancelFunc
	stream    pb.NezhaService_ReportSystemStateClient
}

func (p *pipe) close() {
	if p.cancel != nil {
		p.cancel()
	}
	p.stream = nil
	p.cancel = nil
}
func (p *pipe) expire() {
	p.lock.Lock()
	defer p.lock.Unlock()
	if time.Since(p.last) > 20*time.Second {
		p.close()
	}
}
func random(n int) []byte {
	v := make([]byte, n)
	if _, err := rand.Read(v); err != nil {
		panic(err)
	}
	return v
}
func uuid() string {
	v := random(16)
	v[6] = v[6]&15 | 64
	v[8] = v[8]&63 | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", v[:4], v[4:6], v[6:8], v[8:10], v[10:])
}
func hash(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func commit(id string, n *Entry) error {
	next := map[string]*Entry{}
	for k, v := range records {
		if k != id && (v.Active || v.Created+600 > time.Now().Unix()) {
			next[k] = v
		}
	}
	if n != nil {
		next[id] = n
	}
	raw, err := json.Marshal(next)
	if err != nil {
		return err
	}
	if err = os.WriteFile(db+".tmp", raw, 0600); err != nil {
		return err
	}
	if err = os.Rename(db+".tmp", db); err == nil {
		records = next
	}
	return err
}
func lookup(key string, active bool) *Entry {
	if !fmtKey.MatchString(key) {
		return nil
	}
	h := hash(key)
	for _, e := range records {
		if e.Hash == h && e.Active == active && (active || e.Created+600 > time.Now().Unix()) {
			return e
		}
	}
	return nil
}

var verifier = http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func admin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if !((origin == "https://monitor.example.com" && r.Host == "monitor.example.com") || (origin == "http://127.0.0.1:18080" && r.Host == "127.0.0.1:18080")) || r.Header.Get("X-Naiwa") != "1" {
		return false
	}
	cookie, err := r.Cookie("nz-jwt")
	if err != nil {
		return false
	}
	q, _ := http.NewRequestWithContext(r.Context(), "GET", "http://127.0.0.1:8008/api/v1/profile", nil)
	q.AddCookie(cookie)
	q.Header.Set("X-Real-IP", r.Header.Get("X-Naiwa-IP"))
	res, err := verifier.Do(q)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	var obj struct {
		Success bool
		Data    struct {
			Role *int
			ID   int
		}
	}
	return res.StatusCode == 200 && json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&obj) == nil && obj.Success && obj.Data.Role != nil && *obj.Data.Role == 0 && obj.Data.ID == 1
}
func send(w http.ResponseWriter, val any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(val)
}
func manage(w http.ResponseWriter, r *http.Request) {
	if !admin(r) {
		w.WriteHeader(403)
		return
	}
	var req struct {
		Contract                    *Plan
		Server                      uint64
		Auto                        bool
		Mbps                        int
		ID, Label, PublicName, Kind string
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		w.WriteHeader(400)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	switch r.URL.Path {
	case adminPath + "plans":
		planRequest(w, req.Server, req.Contract)
	case adminPath + "list":
		rows := []View{}
		for _, e := range records {
			var last int64
			if !e.Active && e.Created+600 <= time.Now().Unix() {
				continue
			}
			if e.pipe != nil {
				e.pipe.lock.Lock()
				if !e.pipe.last.IsZero() {
					last = e.pipe.last.Unix()
				}
				e.pipe.lock.Unlock()
			}
			name := e.Label
			if e.Auto && titles[e.ID] != "" {
				name = titles[e.ID]
			}
			rows = append(rows, View{e.ID, name, e.Kind, e.Created, e.Active, last})
		}
		send(w, rows)
	case adminPath + "issue":
		if req.Contract == nil {
			req.Contract = &Plan{}
		}
		if !req.Contract.valid() {
			w.WriteHeader(400)
			return
		}
		req.Label = strings.TrimSpace(req.Label)
		if req.Mbps < 0 || req.Mbps > 1000000 {
			w.WriteHeader(400)
			return
		}
		if req.Auto && req.Label == "" {
			req.Label = "自动命名 · " + strings.ToUpper(req.Kind)
		}
		req.PublicName = strings.TrimSpace(req.PublicName)
		if req.PublicName != "" && !validName(req.PublicName) {
			w.WriteHeader(400)
			return
		}
		if len(req.Label) < 1 || len(req.Label) > 120 || len(records) > 1000 || (req.Kind != "linux" && req.Kind != "windows" && req.Kind != "docker") {
			w.WriteHeader(400)
			return
		}
		code := hex.EncodeToString(random(32))
		e := &Entry{Contract: *req.Contract, Auto: req.Auto, Mbps: req.Mbps, PublicName: req.PublicName, ID: uuid(), Hash: hash(code), Label: req.Label, Kind: req.Kind, Created: time.Now().Unix()}
		if commit(e.ID, e) != nil {
			w.WriteHeader(500)
			return
		}
		send(w, map[string]any{"code": code, "id": e.ID, "digest": digestTools[req.Kind]})
	case adminPath + "revoke":
		e := records[req.ID]
		if e == nil {
			w.WriteHeader(404)
			return
		}
		if commit(req.ID, nil) != nil {
			w.WriteHeader(500)
			return
		}
		if p := e.pipe; p != nil {
			p.lock.Lock()
			p.revoked = true
			p.close()
			p.lock.Unlock()
		}
		send(w, true)
	default:
		w.WriteHeader(404)
	}
}
func claim(w http.ResponseWriter, r *http.Request, key string) {
	var in struct{ Key string }
	if json.NewDecoder(r.Body).Decode(&in) != nil || !fmtKey.MatchString(in.Key) || in.Key == key {
		w.WriteHeader(400)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	e := lookup(key, false)
	if e == nil || lookup(in.Key, true) != nil || lookup(in.Key, false) != nil {
		w.WriteHeader(401)
		return
	}
	n := *e
	n.Active = true
	n.Hash = hash(in.Key)
	n.pipe = &pipe{}
	if commit(e.ID, &n) != nil {
		w.WriteHeader(500)
		return
	}
	w.WriteHeader(204)
}

type Sample struct {
	CPUModel string
	Platform, Arch                                       string
	CPU                                                  float64
	Memory, Used, Disk, Space, In, Out, Down, Up, Uptime uint64
}

func (p *pipe) report(id, ip string, m Sample) error {
	ctx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("client-secret", upstream, "client-uuid", id))
	model := cpuLabel(m.CPUModel)
	if p.stream == nil || p.model != model || time.Since(p.refreshed) > 10*time.Minute {
		short, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		var processors []string
		if model != "" { processors = []string{model} }
		_, err := api.ReportSystemInfo2(short, &pb.Host{Cpu: processors, Platform: m.Platform, Arch: m.Arch, Version: "2.12.0-naiwa", MemTotal: m.Memory, DiskTotal: m.Disk, BootTime: uint64(time.Now().Unix()) - m.Uptime})
		if err != nil {
			return err
		}
		if addr, err := netip.ParseAddr(ip); err == nil && addr.IsGlobalUnicast() && !addr.IsPrivate() {
			geo := &pb.IP{}
			if addr.Is4() {
				geo.Ipv4 = addr.String()
			} else {
				geo.Ipv6 = addr.String()
			}
			api.ReportGeoIP(short, &pb.GeoIP{Ip: geo, Use6: addr.Is6()})
		}
		p.model = model
		p.refreshed = time.Now()
	}
	if p.stream == nil {
		streamCtx, cancel := context.WithCancel(ctx)
		s, err := api.ReportSystemState(streamCtx)
		if err != nil {
			cancel()
			return err
		}
		p.stream = s
		p.cancel = cancel
	}
	timer := time.AfterFunc(5*time.Second, p.cancel)
	defer timer.Stop()
	err := p.stream.Send(&pb.State{Cpu: m.CPU, MemUsed: m.Used, DiskUsed: m.Space, NetInTransfer: m.In, NetOutTransfer: m.Out, NetInSpeed: m.Down, NetOutSpeed: m.Up, Uptime: m.Uptime})
	if err == nil {
		_, err = p.stream.Recv()
	}
	if err != nil {
		p.close()
	} else {
		p.last = time.Now()
	}
	return err
}
func push(w http.ResponseWriter, r *http.Request, key string) {
	mu.Lock()
	e := lookup(key, true)
	mu.Unlock()
	if e == nil {
		w.WriteHeader(401)
		return
	}
	var m Sample
	if json.NewDecoder(r.Body).Decode(&m) != nil || (m.Platform != "linux" && m.Platform != "windows") || (m.Arch != "amd64" && m.Arch != "arm64") || m.CPU < 0 || m.CPU > 101 || m.Uptime > 315360000 || m.In > 1<<62 || m.Out > 1<<62 || m.Down > 1<<50 || m.Up > 1<<50 || m.Memory > 1<<60 || m.Disk > 1<<62 || m.Used > m.Memory || m.Space > m.Disk {
		w.WriteHeader(400)
		return
	}
	p := e.pipe
	if !p.lock.TryLock() {
		w.WriteHeader(429)
		return
	}
	defer p.lock.Unlock()
	if p.revoked {
		w.WriteHeader(401)
		return
	}
	if time.Since(p.last) < time.Second {
		w.WriteHeader(429)
		return
	}
	if p.report(e.ID, r.Header.Get("X-Naiwa-IP"), m) != nil {
		w.WriteHeader(503)
		return
	}
	w.WriteHeader(204)
}
func serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" {
		w.WriteHeader(405)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if strings.HasPrefix(r.URL.Path, adminPath) {
		manage(w, r)
		return
	}
	key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		w.WriteHeader(401)
		return
	}
	switch r.URL.Path {
	case "/probe/v1/claim":
		claim(w, r, key)
	case "/probe/v1/push":
		push(w, r, key)
	default:
		w.WriteHeader(404)
	}
}
func main() {
	raw, err := os.ReadFile(filepath.Join(os.Getenv("CREDENTIALS_DIRECTORY"), "master"))
	if err != nil {
		log.Fatal("credential unavailable")
	}
	upstream = strings.TrimSpace(string(raw))
	if len(upstream) != 32 {
		log.Fatal("bad credential")
	}
	digestTools = map[string]string{}
	for _, k := range []string{"windows", "linux", "docker"} {
		file := "install.sh"
		if k == "windows" {
			file = "install.ps1"
		}
		b, err := os.ReadFile("/opt/nezha/dist/" + file)
		if err != nil {
			log.Fatal(err)
		}
		digestTools[k] = hash(string(b))
	}
	if b, e := os.ReadFile(db); e == nil {
		if json.Unmarshal(b, &records) != nil {
			log.Fatal("invalid state")
		}
	} else if !os.IsNotExist(e) {
		log.Fatal(e)
	}
	for _, e := range records {
		if e.Active {
			e.pipe = &pipe{}
		}
	}
	c, err := grpc.NewClient("127.0.0.1:8008", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	api = pb.NewNezhaServiceClient(c)
	go naming()
	go func() {
		for range time.Tick(5 * time.Second) {
			mu.Lock()
			var pipes []*pipe
			for _, e := range records {
				if e.pipe != nil {
					pipes = append(pipes, e.pipe)
				}
			}
			mu.Unlock()
			for _, p := range pipes {
				p.expire()
			}
		}
	}()
	s := http.Server{Addr: "127.0.0.1:18183", Handler: http.HandlerFunc(serve), ReadTimeout: 8 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	log.Fatal(s.ListenAndServe())
}
