package main
import("context";"log";"golang.org/x/sys/windows/svc")
type handler string
func (h handler) Execute(_ []string,requests <-chan svc.ChangeRequest,changes chan<- svc.Status)(bool,uint32){
 changes<-svc.Status{State:svc.StartPending}
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 go run(ctx,string(h))
 changes<-svc.Status{State:svc.Running,Accepts:svc.AcceptStop|svc.AcceptShutdown}
 for r:=range requests{switch r.Cmd{case svc.Interrogate:changes<-r.CurrentStatus;case svc.Stop,svc.Shutdown:changes<-svc.Status{State:svc.StopPending};return false,0}}
 return false,0
}
func service(path string){if err:=svc.Run("NaiwaMonitor",handler(path));err!=nil{log.Fatal(err)}}
