package main

import (
	"fmt"
)

// Check error on go function
func runCheck[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func main() {
	// Get local device IP Address
	ip := runCheck(getLocalIP())

	// Get local device IP Address along with subnet prefix
	ipNet := runCheck(getDeviceDetails(ip))

	// List of available IP address on the network
	localDevice := runCheck(lookupIP(ipNet))

	// Discover active ip address on the list of available ip address
	iteratePing := runCheck(pingIterate(localDevice))

	// Get local device Interface
	deviceIface := runCheck(getDeviceInterface())

	// Get active port in list of active ip address in local network
	portActive := runCheck(scanPort(iteratePing))

	fmt.Println("Ping Results : ", iteratePing)
	fmt.Println("Interface : ", deviceIface)
	fmt.Println("Results active : ", portActive)
}
