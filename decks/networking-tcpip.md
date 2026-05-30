---
name: Networking & TCP/IP
tags: [network, web]
---

# The 7 OSI layers (bottom to top)
**P**hysical, **D**ata link, **N**etwork, **T**ransport, **S**ession, **P**resentation, **A**pplication. "Please Do Not Throw Sausage Pizza Away."

---

# TCP/IP 4-layer model and OSI mapping
Link (OSI 1-2), Internet (OSI 3), Transport (OSI 4), Application (OSI 5-7). Fewer layers, same job.

---

# IPv4 vs IPv6 address sizes
IPv4 = **32 bits** (~4.3 billion addresses). IPv6 = **128 bits** (~3.4 × 10^38). IPv6 written as 8 groups of 4 hex digits.

---

# How many addresses in a `/24`?
**256** (2^(32-24)). Usable hosts: 254 (network + broadcast reserved).

---

# Private IPv4 ranges (RFC 1918)
`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`. Not routable on the public internet.

---

# Loopback address
`127.0.0.1` (IPv4) / `::1` (IPv6). The whole `127.0.0.0/8` block loops back to the local host.

---

# Link-local IPv4 range
`169.254.0.0/16`. Auto-assigned when DHCP fails (APIPA). Seeing one usually means "no DHCP".

---

# Q: TCP vs UDP — which is true?
- [ ] UDP is connection-oriented
- [ ] TCP has no ordering guarantees
- [x] TCP is reliable and ordered; UDP is best-effort and unordered
- [ ] UDP has a larger header than TCP
> TCP header is 20+ bytes; UDP only 8. TCP trades overhead for reliability.

---

# TCP 3-way handshake
1. Client → Server: **SYN**
2. Server → Client: **SYN-ACK**
3. Client → Server: **ACK**
Connection ESTABLISHED.

---

# TCP 4-way close
Each side sends **FIN** and waits for **ACK** independently: FIN, ACK, FIN, ACK. Either end can initiate.

---

# What does `TIME_WAIT` mean?
The side that closed actively waits ~2×MSL to absorb late packets and ensure the final ACK arrived before the socket can be reused.

---

# What does `CLOSE_WAIT` indicate?
The peer sent FIN; **your** app hasn't called close yet. Lots of `CLOSE_WAIT` sockets = app bug (leaked socket).

---

# Q: Default SSH port?
- [ ] 21
- [x] 22
- [ ] 23
- [ ] 80
> 21 = FTP, 23 = Telnet, 80 = HTTP.

---

# Mail ports: SMTP, submission, IMAPS, POP3S
SMTP relay **25**, submission **587**, IMAPS **993**, POP3S **995**. Plain IMAP 143, plain POP3 110.

---

# Database default ports: MySQL, Postgres, Redis
MySQL **3306**, Postgres **5432**, Redis **6379**.

---

# Ports: HTTP, HTTPS, DNS, alt-HTTP
HTTP **80**, HTTPS **443**, DNS **53** (UDP + TCP), alt-HTTP **8080**.

---

# DNS record: `A` vs `AAAA`
`A` maps a name to an **IPv4** address. `AAAA` maps to **IPv6**.

---

# DNS record: `CNAME`
**Canonical name** — alias from one DNS name to another. Cannot coexist with other records at the same node, and not allowed at zone apex.

---

# DNS record: `MX`
**Mail exchange** — hostname(s) that accept mail for the domain, each with a priority (lower = preferred).

---

# DNS records: `TXT`, `NS`, `SOA`, `PTR`
`TXT` arbitrary text (SPF/DKIM/verification). `NS` authoritative nameservers. `SOA` zone metadata (serial, refresh). `PTR` reverse lookup (IP → name).

---

# DNS resolution flow (recursive)
Stub resolver → recursive resolver → root → TLD (e.g. `.com`) → authoritative server → answer. Cached at each step.

---

# HTTP idempotent methods
`GET`, `HEAD`, `PUT`, `DELETE`, `OPTIONS` (and `TRACE`) are idempotent. `POST` and `PATCH` are **not**.

---

# Q: Which method is NOT idempotent?
- [ ] GET
- [ ] PUT
- [ ] DELETE
- [x] POST
> Repeating a POST typically creates multiple resources; repeating a PUT lands at the same final state.

---

# HTTP/1.1 vs HTTP/2 — key win
HTTP/2 adds **binary framing + multiplexing**: many requests on one TCP connection without head-of-line blocking at the HTTP layer.

---

# HTTP/3 transport
Runs over **QUIC**, which is on **UDP**. Eliminates TCP head-of-line blocking and merges TLS into the handshake.

---

# TLS handshake (high level)
1. ClientHello (ciphers, random)
2. ServerHello + certificate
3. Key exchange (ECDHE)
4. Finished — both sides have a symmetric session key, then encrypted application data flows.

---

# Typical Ethernet MTU and the MSS formula
**MTU = 1500** bytes. **MSS = MTU − IP header (20) − TCP header (20) = 1460** for IPv4 TCP.

---

# What does NAT do?
**Network Address Translation** rewrites source IP/port so many private hosts share one public IP. Maintains a translation table per flow.

---

# MAC vs IP address
**MAC** is layer-2, burned into the NIC, used within a LAN segment. **IP** is layer-3, routable across networks. MACs don't cross routers; IPs do.

---

# What is ARP?
**Address Resolution Protocol**: maps an IPv4 address to a MAC on the local network ("who has 192.168.1.1? tell me your MAC").

---

# What protocol does `ping` use?
**ICMP** (Echo Request / Echo Reply). Not TCP or UDP — it has no ports.

---

# How does `traceroute` work?
Sends packets with increasing **TTL** (1, 2, 3, ...). Each router that decrements TTL to 0 returns an ICMP Time Exceeded, revealing the path.

---

# Role of a default gateway
The router a host sends packets to when the destination is **not on the local subnet**. Without one, you can't reach the internet.

---

# Public vs private IP
**Public** is globally routable and unique on the internet. **Private** (RFC 1918) is only valid within a LAN; needs NAT to reach the outside.

---

# What does `localhost` resolve to?
`127.0.0.1` (IPv4) and/or `::1` (IPv6), via `/etc/hosts` before DNS. Always refers to the local machine.

---

# Q: A `/16` IPv4 network contains how many addresses?
- [ ] 256
- [ ] 1024
- [x] 65536
- [ ] 16777216
> 2^(32−16) = 65,536. `/8` = ~16.7M, `/24` = 256.
