package monitor
import (
 "context"
 "encoding/xml"
 "fmt"
 "io"
 "net/http"
 "strings"
 "time"
 "sync"
 "log"
)
const serviceWAN="urn:schemas-upnp-org:service:WANCommonInterfaceConfig:1"
var wanClient=&http.Client{Timeout:1400*time.Millisecond,Transport:&http.Transport{DisableKeepAlives:true},CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
func readWAN(ctx context.Context,dir string)(uint64,error){
 method:="GetTotalBytes"+dir
 body:=fmt.Sprintf(`<?xml version="1.0"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/" s:encodingStyle="http://schemas.xmlsoap.org/soap/encoding/"><s:Body><u:%s xmlns:u="%s"/></s:Body></s:Envelope>`,method,serviceWAN)
 req,err:=http.NewRequestWithContext(ctx,"POST","http://192.0.2.1:1900/ifc",strings.NewReader(body));if err!=nil{return 0,err}
 req.Header.Set("Content-Type","text/xml; charset=\"utf-8\"")
 req.Header.Set("SOAPAction","\"" +serviceWAN+"#"+method+"\"")
 resp,err:=wanClient.Do(req);if err!=nil{return 0,err};defer resp.Body.Close()
 if resp.StatusCode!=200{return 0,fmt.Errorf("IGD HTTP %d",resp.StatusCode)}
 dec:=xml.NewDecoder(io.LimitReader(resp.Body,16384))
 for{t,e:=dec.Token();if e!=nil{return 0,e}
 if el,ok:=t.(xml.StartElement);ok&&el.Name.Local=="NewTotalBytes"+dir{
 var n uint64;err=dec.DecodeElement(&n,&el);return n,err}}
}
var wan struct{sync.Mutex;last,total [2]uint64;started bool;fail int}
func wanCounters(ctx context.Context)([]uint64,error){
 wan.Lock();defer wan.Unlock()
 var next [2]uint64
 for i,d:=range []string{"Received","Sent"}{
 v,err:=readWAN(ctx,d);if err!=nil{
 wan.fail++;if wan.fail==1{log.Printf("WAN counters unavailable: %v",err)}
 if wan.fail>=5{log.Fatal("WAN unavailable, reconnecting")};return nil,err};next[i]=v}
 if !wan.started{log.Printf("WAN IGD counters online: %d %d",next[0],next[1]);wan.started=true
 }else{for i,v:=range next{
 if v>=wan.last[i]{wan.total[i]+=v-wan.last[i]}else if wan.last[i]>3<<30&&wan.last[i]<1<<32&&v<1<<30{wan.total[i]+=(1<<32)-wan.last[i]+v}
 }}
 wan.fail=0;wan.last=next;return []uint64{wan.total[0],wan.total[1]},nil
}
func init(){nicStateProbe=wanCounters}
