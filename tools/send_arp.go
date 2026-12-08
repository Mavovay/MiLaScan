package main

import (
	"net"
)

func lookupIP(ip *net.IPNet) (device []string, err error) {
	ones, bits := ip.Mask.Size()
	hostbits := bits - ones
	total := 1 << hostbits

	deviceIP := ip.IP.To4()
	base := deviceIP.Mask(ip.Mask)

	for i := 1; i <= total; i++ {
		last := int(base[3]) + i
		if last > 255 {
			break
		}

		addr := make(net.IP, 4)
		copy(addr, base)
		addr[3] = byte(last)

		if !ip.Contains(addr) {
			break
		}

		device = append(device, addr.String())
	}

	return device, nil
}
