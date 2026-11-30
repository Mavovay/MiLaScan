package main

import (
	"fmt"
	"net"

	"github.com/jackpal/gateway"
)

// Discover local device for outbound traffic
func getLocalIP() (net.IP, error) {
	// Get local device interface and source address
	connection, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return nil, err
	}
	defer connection.Close()

	return connection.LocalAddr().(*net.UDPAddr).IP, nil
}

func getDeviceDetails(ip net.IP) (IpNet *net.IPNet, err error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	for _, iface := range interfaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ipNet, isIPNet := addr.(*net.IPNet)
			if !isIPNet {
				continue
			}
			if ipNet.IP.Equal(ip) {
				return ipNet, nil
			}
		}
	}

	return nil, fmt.Errorf("no interface found with IP %s", ip)
}

// Get device gateway
func getDeviceGateway() (net.IP, error) {
	gateway, err := gateway.DiscoverGateway()
	if err != nil {
		return nil, err
	} else {
		return gateway, nil
	}
}

// Get deive interface
func getDeviceInterface() (deviceInt any, err error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return err, nil
	}

	for _, iface := range interfaces {
		return iface.Name, err
	}

	return err, nil
}
