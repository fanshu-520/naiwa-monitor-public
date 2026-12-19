package main
import(
 "bytes"
 "context"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "log"
 "net/http"
 "os"
 "runtime"
 "strings"
 "time"
 "github.com/shirou/gopsutil/v4/cpu"
 "github.com/shirou/gopsutil/v4/disk"
 "github.com/shirou/gopsutil/v4/host"
 "github.com/shirou/gopsutil/v4/mem"
 network "github.com/shirou/gopsutil/v4/net"
)
const base="https://monitor.example.com/probe/v1/"
type Sample struct{
 Platform,Arch string
 CPUModel string `json:"CPUModel,omitempty"`
 CPU float64
 Memory,Used,Disk,Space,In,Out,Down,Up,Uptime uint64
}
var httpc=http.Client{Timeout:15*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
func send(ctx context.Context,path,key string,data any) int {
 body,err:=json.Marshal(data);if err!=nil{return 0}
 req,err:=http.NewRequestWithContext(ctx,"POST",base+path,bytes.NewReader(body));if err!=nil{return 0}
 req.Header.Set("Content-Type","application/json")
 req.Header.Set("Authorization","Bearer "+key)
 req.Header.Set("User-Agent","Naiwa-Monitor/1.0")
 r,err:=httpc.Do(req);if err!=nil{return 0}
 defer r.Body.Close();io.Copy(io.Discard,io.LimitReader(r.Body,2048))
 return r.StatusCode
}
func enroll(path string){
 raw,err:=io.ReadAll(io.LimitReader(os.Stdin,128));if err!=nil{log.Fatal("input error")}
 code:=strings.TrimSpace(string(raw));if len(code)!=64{log.Fatal("invalid enrollment code")}
 key:=make([]byte,32);if _,err=rand.Read(key);err!=nil{log.Fatal("random source unavailable")}
 secret:=hex.EncodeToString(key)
 f,err:=os.OpenFile(path,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if err!=nil{log.Fatal("key exists or cannot create key")}
 _,err=f.WriteString(secret);closeErr:=f.Close();if err!=nil||closeErr!=nil{os.Remove(path);log.Fatal("cannot save key")}
 status:=send(context.Background(),"claim",code,map[string]string{"key":secret})
 if status!=204{os.Remove(path);log.Fatalf("registration failed (%d); check network and generate a new command",status)}
 fmt.Println("Naiwa: paired")
}
func speed(cur,prev uint64,dt float64)uint64{if dt<=0||cur<prev{return 0};return uint64(float64(cur-prev)/dt)}
func run(ctx context.Context,path string){
 b,err:=os.ReadFile(path);if err!=nil||len(b)!=64{log.Fatal("missing credential")}
 key:=string(b)
 root:="/";if runtime.GOOS=="windows"{root="C:\\"}
 var last time.Time;var prev Sample
 model:=readCPUModel(ctx)
 backoff:=time.Second*3;online:=false
 for ctx.Err()==nil {
 now:=time.Now()
 m:=Sample{Platform:runtime.GOOS,Arch:runtime.GOARCH,CPUModel:model}
 if v,e:=cpu.Percent(0,false);e==nil&&len(v)>0{m.CPU=v[0]}
 if v,e:=mem.VirtualMemory();e==nil{m.Memory=v.Total;m.Used=v.Used}
 if v,e:=disk.Usage(root);e==nil{m.Disk=v.Total;m.Space=v.Used}
 m.Uptime,_=host.Uptime()
 if net,e:=network.IOCounters(true);e==nil{
 for _,n:=range net{
 name:=strings.ToLower(n.Name)
 if name=="lo"||strings.Contains(name,"loopback")||strings.HasPrefix(name,"veth")||strings.HasPrefix(name,"docker")||strings.HasPrefix(name,"br-"){continue}
 m.In+=n.BytesRecv;m.Out+=n.BytesSent}
 if !last.IsZero(){dt:=now.Sub(last).Seconds();m.Down=speed(m.In,prev.In,dt);m.Up=speed(m.Out,prev.Out,dt)}
 prev=m;last=now}
 status:=send(ctx,"push",key,m)
 if status==204{if !online{log.Print("telemetry online")};online=true;backoff=3*time.Second}else{
 if status==401||status==403{backoff=5*time.Minute}else{backoff=min(backoff*2,60*time.Second)}
 if online||backoff<=6*time.Second||status==401{log.Printf("telemetry unavailable (%d)",status)};online=false}
 select{case <-ctx.Done():return;case <-time.After(backoff):}
 }
}
func main(){
 if len(os.Args)!=3{log.Fatal("expected enroll, run or service and key file")}
 switch os.Args[1]{case "enroll":enroll(os.Args[2]);case "run":run(context.Background(),os.Args[2]);case "service":service(os.Args[2]);default:log.Fatal("bad mode")}
}
