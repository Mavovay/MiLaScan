package main

import (
	"fmt"
	"sort"
	"sync"
	"time"

	probing "github.com/prometheus-community/pro-bing"
)

func sendPing(ip string) (bool, error) {
	pinger, err := probing.NewPinger(ip)
	if err != nil {
		return false, err
	}

	pinger.SetPrivileged(true)
	pinger.Count = 2
	pinger.Timeout = 2 * time.Second

	if err := pinger.Run(); err != nil {
		return false, err
	}

	return pinger.Statistics().PacketsRecv > 0, nil
}

func pingIterate(deviceColl []string) (device []string, err error) {
	const worker = 20

	jobs := make(chan string)
	results := make(chan string)
	var wg sync.WaitGroup

	for w := 0; w < worker; w++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for ip := range jobs {
				alive, pingErr := sendPing(ip)

				if pingErr != nil {
					fmt.Println("Error : ", pingErr)
					continue
				}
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
