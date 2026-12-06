# mdns

One-shot multicast DNS queries for Foundation programs: find the devices that offer a service on
the local network, such as `_googlecast._tcp.local`.

- `Query(kind)` writes a query for the instances of a service with the unicast-response bit
  set. Sent to `QueryAddress()` from a port other than 5353, responders answer the address and
  port it came from.
- `ReadInstance(reply, kind)` reads the first instance a reply names, with the port and host of
  its SRV record, the strings of its TXT record (`Get(key)` returns one value) and the IPv4 and
  then IPv6 addresses of the host, taken from the records that came in the same reply.
  Compressed names are followed; pointers that loop or leave the message are refused.

## Use

```
dependency mdns ^0.1.0 registry foundation
```

```foundation
import mdns
import std.bytes

fn nameOf(reply bytes.Bytes) String {
    match mdns.ReadInstance(reply, "_googlecast._tcp.local") {
        Ok(found): found.Get("fn")
        Err(reason): ""
    }
}
```

The test vectors come from `github.com/miekg/dns`: `go run .` in `gen/` prints the query and a
compressed reply with PTR, TXT, SRV, A and AAAA records.
