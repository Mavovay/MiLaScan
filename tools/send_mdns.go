package main

import (
	"fmt"
	"net"
	"strings"
	"time"

	"codeberg.org/miekg/dns"
)

const mdnsAddr = "224.0.0.251:5353"

type DeviceInfo struct {
	IP      string
	Name    string
	Service string
}

func sendMDNS() (device []DeviceInfo, err error) {
	message := dns.NewMsg("_services._dns-sd._udp.local.", dns.TypePTR)
	message.ID = 0
	message.RecursionDesired = false

	if err := message.Pack(); err != nil {
		return nil, fmt.Errorf("pack :%w", err)
	}

	// Listen for mdns
	conn, err := net.ListenPacket("udp4", ":0")
	if nil != err {
		return nil, fmt.Errorf("listen : %w")
	}
	defer conn.Close()

	// send mdns
	dst, err := net.ResolveUDPAddr("udp4", mdnsAddr)
	if nil != err {
		return nil, fmt.Errorf("Resolve : %w", err)
	}

	if _, err := conn.WriteTo(message.Data, dst); err != nil {
		return nil, fmt.Errorf("Write : %w", err)
	}

	// Read response
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	buf := make([]byte, 9000)

	devices := make([]DeviceInfo, 0)
	for {
		n, src, err := conn.ReadFrom(buf)
		if err != nil {
			break // timeout or error, stop reading
		}

		// Parse the response packet
		resp := new(dns.Msg)
		resp.Data = buf[:n] // v2: assign raw bytes to Data
		if err := resp.Unpack(); err != nil {
			continue
		}

		for _, rr := range resp.Answer {
			switch v := rr.(type) {
			case *dns.A:
				devices = append(devices, DeviceInfo{
					IP:      v.A.String(),
					Name:    strings.TrimSuffix(v.Hdr.Name, "."),
					Service: "A",
				})
			case *dns.AAAA:
				devices = append(devices, DeviceInfo{
					IP:      v.AAAA.String(),
					Name:    strings.TrimSuffix(v.Hdr.Name, "."),
					Service: "AAAA",
				})
			case *dns.PTR:
				// PTR records enumerate service types, not hosts directly,
				// but we can record them as discovered services
				devices = append(devices, DeviceInfo{
					IP:      src.String(),
					Name:    strings.TrimSuffix(v.Hdr.Name, "."),
					Service: v.Ptr,
				})
			}
		}
	}

	return devices, err
}
