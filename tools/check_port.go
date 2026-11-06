package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

type portProbRes struct {
	Host    string
	MacAddr string
	Port    string
	Service string
}

type PortEntry struct {
	Port     int    `json:"port"`
	Protocol string `json:"protocol"`
	Service  string `json:"service"`
}

var servicePorts = map[string]string{
	"80":   "http",
	"443":  "https",
	"8080": "https-alt",
	"3306": "mysql",
	"5432": "postgresql",
	"1433": "mssql",
	"1434": "mssql browser",
	"53":   "dns",
	"22":   "ssh",
	"139":  "netbios file sharing",
	"445":  "dns",
}

// scanPort checks if a TCP port is open on the given host.
func scanPort(activeIP []string) (detail []portProbRes, err error) {
	file, err := os.Open("port.json")
	if err != nil {
		return nil, err
	}

	defer file.Close()

	var entries []PortEntry
	if err := json.NewDecoder(file).Decode(&entries); err != nil {
		return nil, err
	}
	fmt.Println(entries)

	var active []portProbRes
	arpTable, err := exec.Command("arp", "-a").Output()
	arpData := string(arpTable)

	for _, ip := range activeIP {
		re := regexp.MustCompile(`(?m)^[ \t]*` + regexp.QuoteMeta(ip) + `[ \t]+([0-9a-fA-F]{2}(?:[-:][0-9a-fA-F]{2}){5})`)
		mac := "unknown"
		if m := re.FindStringSubmatch(arpData); m != nil {
			mac = strings.ReplaceAll(strings.ToLower(m[1]), "-", ":")
		}

		for port, service := range servicePorts {
			addr := net.JoinHostPort(ip, port)
			conn, err := net.DialTimeout("tcp", addr, 1*time.Second)
			if err != nil {
				continue
			}
			defer conn.Close()
			active = append(active, portProbRes{Host: ip, MacAddr: mac, Port: port, Service: service})
		}
	}

	return active, err
}
