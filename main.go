package main

import "fmt"

const (
	appname  = "PacketScope"
	verison  = "0.1.0"
	status   = "Development Started"
	language = "Go"
)

type Packet struct {
	ID       int
	Protocol string
	Length   int
}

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
	udpCount := 0
	icmpCount := 0
	otherCount := 0
	totalBytes := 0

	for i := 0; i < maxpackets; i++ {
		captured++
		if verbose {
			fmt.Printf("frame #%d captured on %s\n", i, iface)
		} else if i%25 == 0 {
			fmt.Printf("Progress: %d/%d packets captured\n", i, maxpackets)
		}

		proto := "UDP"
		if i%3 == 0 {
			proto = "TCP"
		} else if i%5 == 0 {
			proto = "ICMP"
		}

		pkt := Packet{
			ID:       i,
			Protocol: proto,
			Length:   64 + (i % 500),
		}
		totalBytes += pkt.Length

		switch pkt.Protocol {
		case "TCP":
			tcpCount++
		case "UDP":
			udpCount++
		case "ICMP":
			icmpCount++
		default:
			otherCount++
		}

		if verbose && pkt.Protocol == filterProtocol {
			fmt.Printf("matched frame #%d protocol: %s(%d bytes)\n", pkt.ID, pkt.Protocol, pkt.Length)
		}
	}

	fmt.Printf("Totals -> TCP: %d | UDP: %d | ICMP: %d | Other: %d | Bytes: %d\n", tcpCount, udpCount, icmpCount, otherCount, totalBytes)
	printConfig(iface, maxpackets, verbose, captured)
}
