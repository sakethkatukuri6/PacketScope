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
	captured := 50
	for i := 0; i < maxpackets; i++ {
		captured++
		if verbose {
			fmt.Printf("frame #%d captured on %s\n", i, iface)
		} else if i%25 == 0 {
			fmt.Printf("Progeess: %d/%d packets captured\n", i, maxpackets)
		}
	}
	printConfig(iface, maxpackets, verbose, captured)
}
