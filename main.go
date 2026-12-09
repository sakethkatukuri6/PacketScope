package main

import "fmt"

const (
	appname  = "PacketScope"
	verison  = "0.1.0"
	status   = "Development Started"
	language = "Go"
)

func printheader() {
	fmt.Println("Application:", appname)
	fmt.Println("Version:", verison)
	fmt.Println("Status:", status)
	fmt.Println("Language:", language)

}
func printConfig(iface string, maxpackets int, verbose bool, captured int) {

	fmt.Println("Network Interface:", iface)
	fmt.Println("MAX Packets:", maxpackets)
	fmt.Println("Verbose:", verbose)
	fmt.Println("Captured:", captured)
}
func main() {
	printheader()
	iface := "Wi-fi"
	maxpackets := 100
	verbose := true
	captured := 0
	filterProtocol := "TCP"
	tcpCount := 0
	otherCount := 0
	for i := 0; i < maxpackets; i++ {
		captured++
		if verbose {
			fmt.Printf("frame #%d captured on %s\n", i, iface)
		} else if i%25 == 0 {
			fmt.Printf("Progeess: %d/%d packets captured\n", i, maxpackets)
		}
		proto := "UDP"
		if i%3 == 0 {
			proto = "TCP"
		} else if i%5 == 0 {
			proto = "ICMP"
		}
		if proto == filterProtocol {
			tcpCount++
		} else {
			otherCount++
		}
		if verbose && proto == filterProtocol {
			fmt.Printf("matched frame #%d protocol: %s\n", i, proto)

		}
	}
	fmt.Printf("Matched(%s): %d | Other: %d\n", filterProtocol, tcpCount, otherCount)
	printConfig(iface, maxpackets, verbose, captured)
}
