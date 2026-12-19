package main

import ("regexp";"strings")

var cpuText = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9 ®™()@._+-]{0,95}$")
var cpuPrivate = regexp.MustCompile("(?i)serial|hostname|uuid|machine[-_ ]?id|[0-9a-f]{12}|[0-9]{8}|[0-9]+([._-][0-9]+){3}|[^0-9]\\.|\\.([^0-9]|$)|[^ ]@|@[^ ]")
var cpuBrand = regexp.MustCompile("(?i)^([0-9]{1,2}(th|st|nd|rd) gen intel|intel|amd|arm|ampere|neoverse|cortex|apple|qemu|virtual cpu|common kvm|kvm|hyper-v|hygon|zhaoxin|qualcomm|snapdragon|broadcom|loongson|mediatek|nvidia|power|ibm|kunpeng|huawei|via|risc-v|microsoft|authenticamd|genuineintel|alibaba|graviton|phytium|rockchip|aarch64|x86-64)")
var coreSuffix = regexp.MustCompile("(?i) [0-9]+ (virtual |physical )?cores?$")

func cpuLabel(s string) string {
 if len(s)>128||strings.ContainsAny(s,"\n\r\x00"){return ""}
 s=coreSuffix.ReplaceAllString(strings.Join(strings.Fields(s)," "),"")
 if len(s)>96||!cpuBrand.MatchString(s)||!cpuText.MatchString(s)||cpuPrivate.MatchString(s){return ""}
 return s
}
