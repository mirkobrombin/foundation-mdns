package main

import (
	"encoding/hex"
	"fmt"
	"net"
	"os"

	"github.com/miekg/dns"
)

// Prints a query for a service and the reply a Cast device sends, with
// names compressed, both as hex.
func main() {
	q := new(dns.Msg)
	q.Id = 0
	q.RecursionDesired = false
	q.Question = []dns.Question{{Name: "_googlecast._tcp.local.", Qtype: dns.TypePTR, Qclass: dns.ClassINET | 1<<15}}
	qb, _ := q.Pack()
	fmt.Println("query", hex.EncodeToString(qb))

	r := new(dns.Msg)
	r.Response = true
	r.Authoritative = true
	inst := "Chromecast-0123456789abcdef._googlecast._tcp.local."
	host := "0123-4567-89ab.local."
	r.Answer = []dns.RR{&dns.PTR{Hdr: dns.RR_Header{Name: "_googlecast._tcp.local.", Rrtype: dns.TypePTR, Class: dns.ClassINET, Ttl: 120}, Ptr: inst}}
	r.Extra = []dns.RR{
		&dns.TXT{Hdr: dns.RR_Header{Name: inst, Rrtype: dns.TypeTXT, Class: dns.ClassINET | 1<<15, Ttl: 4500},
			Txt: []string{"id=0123456789abcdef", "md=Chromecast", "fn=Living Room TV", "ca=201221", "st=0"}},
		&dns.SRV{Hdr: dns.RR_Header{Name: inst, Rrtype: dns.TypeSRV, Class: dns.ClassINET | 1<<15, Ttl: 120}, Priority: 0, Weight: 0, Port: 8009, Target: host},
		&dns.A{Hdr: dns.RR_Header{Name: host, Rrtype: dns.TypeA, Class: dns.ClassINET | 1<<15, Ttl: 120}, A: net.ParseIP("192.168.1.42")},
		&dns.AAAA{Hdr: dns.RR_Header{Name: host, Rrtype: dns.TypeAAAA, Class: dns.ClassINET | 1<<15, Ttl: 120}, AAAA: net.ParseIP("fe80::1")},
	}
	r.Compress = true
	rb, err := r.Pack()
	if err != nil {
		panic(err)
	}
	fmt.Println("reply", hex.EncodeToString(rb))
	if len(os.Args) > 1 {
		os.Exit(0)
	}
}
