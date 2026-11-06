package main

import (
	"fmt"
	"net"
	"strings"
	"time"

	"codeberg.org/miekg/dns"
)

const mdnsAddr = "224.0.0.251:5353"

func buildQuery(name string) ([]byte, error) {
	message := dns.NewMsg(name, dns.TypePTR)
	message.ID = 0
	message.RecursionDesired = false

	if err := message.Pack(); err != nil {
		return nil, fmt.Errorf("pack :%w", err)
	}
	return message.Data, nil
}

type DeviceInfo struct {
	IP      string
	Name    string
	Service string
}

func sendMDNS() (device []DeviceInfo, err error) {
	const servicesName = "_service._dns-sd._udp.local."

	dst, err := net.ResolveUDPAddr("udp4", mdnsAddr)
	if nil != err {
		return nil, fmt.Errorf("Resolve : ", err)
	}

	conn, err := net.ListenMulticastUDP("udp4", nil, dst)
	if nil != err {
		return nil, fmt.Errorf("Listen : ", err)
	}

	defer conn.Close()

	query, err := buildQuery(servicesName)
	if err != nil {
		return nil, err
	}
	if _, err := conn.WriteTo(query, dst); err != nil {
		return nil, fmt.Errorf("Write : ", err)
	}

	devices := make([]DeviceInfo, 0)
	seen := map[DeviceInfo]struct{}{}
	serviceTypes := map[string]struct{}{}

	// Read response (your loop, wrapped so it can run for both phases)
	readFor := func(d time.Duration) {
		_ = conn.SetReadDeadline(time.Now().Add(d))
		buf := make([]byte, 9000)

		for {
			n, src, err := conn.ReadFrom(buf)
			if err != nil {
				break // timeout or error, stop reading
			}
			srcIP := src.String()
			if u, ok := src.(*net.UDPAddr); ok {
				srcIP = u.IP.String()
			}

			// Parse the response packet
			resp := new(dns.Msg)
			resp.Data = append([]byte(nil), buf[:n]...) // copy, buf is reused
			if err := resp.Unpack(); err != nil {
				fmt.Println("unpack error:", err) // FIX: don't hide it while debugging
				continue
			}

			// FIX 2: A/AAAA records usually come in the Additional section (Extra),
			// not in Answer, so read both.
			records := make([]dns.RR, 0, len(resp.Answer)+len(resp.Extra))
			records = append(records, resp.Answer...)
			records = append(records, resp.Extra...)

			add := func(d DeviceInfo) {
				if _, ok := seen[d]; !ok {
					seen[d] = struct{}{}
					devices = append(devices, d)
				}
			}

			for _, rr := range records {
				switch v := rr.(type) {
				case *dns.A:
					add(DeviceInfo{
						IP:      v.A.String(),
						Name:    strings.TrimSuffix(v.Hdr.Name, "."),
						Service: "A",
					})
				case *dns.AAAA:
					add(DeviceInfo{
						IP:      v.AAAA.String(),
						Name:    strings.TrimSuffix(v.Hdr.Name, "."),
						Service: "AAAA",
					})
				case *dns.PTR:
					// PTR records enumerate service types, not hosts directly,
					// but we can record them as discovered services
					if strings.EqualFold(v.Hdr.Name, servicesName) {
						serviceTypes[v.Ptr] = struct{}{} // remember for phase 2
					}
					add(DeviceInfo{
						IP:      srcIP,
						Name:    strings.TrimSuffix(v.Hdr.Name, "."),
						Service: v.Ptr,
					})
				}
			}
		}
	}

	readFor(1500 * time.Millisecond)

	// FIX 3: phase 2. The enumeration query only returns service TYPES.
	// Query each type to get instances; responders include their A/AAAA
	// (host name + IP) in the same reply.
	for t := range serviceTypes {
		q, err := buildQuery(t)
		if err != nil {
			continue
		}
		_, _ = conn.WriteTo(q, dst)
	}
	readFor(2 * time.Second)
	return devices, nil
}
