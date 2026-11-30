package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Structur for return result from scanPort
type portProbRes struct {
	Host    string
	MacAddr string
	Port    []string
}

// Structure of port.json to be read by decoder
type PortEntry struct {
	Port     int    `json:"port"`
	Protocol string `json:"protocol"`
	Service  string `json:"service"`
}

// scanPort checks if a TCP port is open on the given host.
func scanPort(activeIP []string) (detail []portProbRes, err error) {
	// Opening the port.json file
	file, err := os.Open("port.json")
	if err != nil {
		return nil, err
	}

	defer file.Close()

	// Decode port.json file into entries
	var entries []PortEntry
	if err := json.NewDecoder(file).Decode(&entries); err != nil {
		return nil, err
	}

	// Get arp table from arp command line
	var active []portProbRes
	arpTable, err := exec.Command("arp", "-a").Output()
	if err != nil {
		return nil, err
	}

	// Stringify the output of arpTable
	arpData := string(arpTable)

	// Initialize workers to scan port and channel
	const maxWorkers = 100
	sem := make(chan struct{}, maxWorkers)

	for _, ip := range activeIP {
		// Compile arpData using regexp
		re := regexp.MustCompile(`(?m)^[ \t]*` + regexp.QuoteMeta(ip) + `[ \t]+([0-9a-fA-F]{2}(?:[-:][0-9a-fA-F]{2}){5})`)

		mac := "unknown"

		// Find matching ip in arpTable using regexp, then return MAC Address
		if m := re.FindStringSubmatch(arpData); m != nil {
			mac = strings.ReplaceAll(strings.ToLower(m[1]), "-", ":")
		}

		// found[i] tracks whether entries[i]'s port is open for this host
		found := make([]bool, len(entries))

		var wgIP sync.WaitGroup
		for i := 0; i < len(entries); i++ {
			dataColl := entries[i]
			port := strconv.Itoa(dataColl.Port)
			service := dataColl.Service

			wgIP.Add(1)
			sem <- struct{}{}

			// Check many ip at once
			go func(ip, mac, port, service string, i int, dataColl PortEntry) {
				defer wgIP.Done()
				defer func() { <-sem }()

				conn, err := net.DialTimeout("tcp", net.JoinHostPort(ip, port), 1*time.Second)
				if err != nil {
					return
				}
				defer conn.Close()
				found[i] = true
			}(ip, mac, port, service, i, dataColl)
		}
		wgIP.Wait()

		// Build one row per host, listing every open port
		var open []string
		for i := 0; i < len(entries); i++ {
			if found[i] {
				open = append(open, fmt.Sprintf("%d [%s]", entries[i].Port, entries[i].Service))
			}
		}
		if len(open) == 0 {
			open = []string{"none"}
		}

		active = append(active, portProbRes{
			Host:    ip,
			MacAddr: mac,
			Port:    open,
		})

	}

	return active, err
}
