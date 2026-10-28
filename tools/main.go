package main

import "fmt"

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
	// devDetails := runCheck(sendArp(localDevice))
	iteratePing := runCheck(pingIterate(localDevice))
	sendMDNS()

	fmt.Println("Available Host :", localDevice)
	// fmt.Println("Local Network Device : ", "\n", devDetails)
	fmt.Println("Ping Results : ", iteratePing)
}
