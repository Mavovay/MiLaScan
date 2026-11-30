package main

import (
	"net"
	"sync"
	"time"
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

func sendArp(device []string) (devdetails []string, err error) {
	const worker = 20
	const timeout = 500 * time.Millisecond
	jobs := make(chan string)
	var wg sync.WaitGroup

	for i := 0; i < len(device); i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for addr := range jobs {
				conn, err := net.DialTimeout("tcp", net.JoinHostPort(addr, "80"), timeout)
				if err == nil {
					conn.Close()
				}
			}
		}()
	}

	for _, addr := range device {
		jobs <- addr
	}

	close(jobs)

	wg.Wait()
	time.Sleep(time.Second)

	return devdetails, nil
}
