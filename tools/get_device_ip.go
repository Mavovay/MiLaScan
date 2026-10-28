package main

import (
	"fmt"
	"net"

	"github.com/jackpal/gateway"
)

func getLocalIP() (net.IP, error) {
	connection, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return nil, err
	}
	defer connection.Close()

	return connection.LocalAddr().(*net.UDPAddr).IP, nil
}

func getDeviceDetails(ip net.IP) (*net.IPNet, error) {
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

func getDeviceGateway() (net.IP, error) {
	gateway, err := gateway.DiscoverGateway()
	if err != nil {
		return nil, err
	} else {
		return gateway, nil
	}
}

// func main() {
// 	ip, err := getLocalIP()
// 	if err != nil {
// 		panic(err)
// 	}
//
// 	ipNet, err := getDeviceDetails(ip)
// 	if err != nil {
// 		panic(err)
// 	}
//
// 	gateway, err := getDeviceGateway()
// 	if err != nil {
// 		panic(err)
// 	}
//
// 	fmt.Println("Local IP:", ip)
// 	ones, _ := ipNet.Mask.Size()
// 	fmt.Println("Subnet mask:", net.IP(ipNet.Mask))
// 	fmt.Println("Prefix:", ones)
// 	fmt.Println("Network:", ipNet.IP.Mask(ipNet.Mask))
// 	fmt.Println("Gateway:", gateway.String())
// }
