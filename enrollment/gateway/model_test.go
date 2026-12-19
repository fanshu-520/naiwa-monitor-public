package main
import "testing"
func TestModelLabels(t *testing.T){
 for raw,want:=range map[string]string{"13th Gen Intel(R) Core(TM) i7-13700":"13th Gen Intel(R) Core(TM) i7-13700","Neoverse-N1 1 Virtual Core":"Neoverse-N1","Cortex-A73 4 Virtual Core":"Cortex-A73","Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz":"Intel(R) Xeon(R) Platinum 8370C CPU @ 2.80GHz","AMD EPYC 7B13":"AMD EPYC 7B13","Intel 192.0.2.1":"","Intel 2001:db8::1":"","Intel host.example.org":"","SECRET":"","AMD serial ABCD":""}{
 if cpuLabel(raw)!=want{t.Fatal(raw)}
 }
}
