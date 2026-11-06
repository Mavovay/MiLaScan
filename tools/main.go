package main

import (
	"fmt"
)

func runCheck[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func main() {
	ip := runCheck(getLocalIP())
	ipNet := runCheck(getDeviceDetails(ip))
	localDevice := runCheck(lookupIP(ipNet))
	iteratePing := runCheck(pingIterate(localDevice))
	deviceIface := runCheck(getDeviceInterface())
	portActive := runCheck(scanPort(iteratePing))

	fmt.Println("Ping Results : ", iteratePing)
	fmt.Println("Interface : ", deviceIface)
	fmt.Println("Results active : ", portActive)
}
