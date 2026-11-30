package main

import (
	"fmt"
	"sort"
	"sync"
	"time"

	probing "github.com/prometheus-community/pro-bing"
)

// Package probing from given IP Address
func sendPing(ip string) (bool, error) {
	// Probing an ip address
	pinger, err := probing.NewPinger(ip)
	if err != nil {
		return false, err
	}

	// Send raw ICMP
	pinger.SetPrivileged(true)

	// Ping count and timeout
	pinger.Count = 2
	pinger.Timeout = 2 * time.Second

	// Run pinger (packet probing) and check
	if err := pinger.Run(); err != nil {
		return false, err
	}

	// Return the number of packet received
	return pinger.Statistics().PacketsRecv > 0, nil
}

// Send ping to every IP on the given data
func pingIterate(deviceColl []string) (device []string, err error) {
	const worker = 20

	// Make channel
	jobs := make(chan string)
	results := make(chan string)
	var wg sync.WaitGroup

	for w := 0; w < worker; w++ {
		wg.Add(1)

		// Invoke sendPing function
		go func() {
			defer wg.Done()

			for ip := range jobs {
				alive, pingErr := sendPing(ip)

				// Check if sendPing throw an error
				if pingErr != nil {
					fmt.Println("Error : ", pingErr)
					continue
				}

				// Check if packet received and send to channel
				if alive {
					results <- ip
				}
			}
		}()
	}

	go func() {
		for _, ip := range deviceColl {
			jobs <- ip
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	for ip := range results {
		device = append(device, ip)
	}
	sort.Strings(device)

	return device, nil
}
