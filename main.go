package main

import "fmt"
const (
	appname = "PacketScope"
	verison = "0.1.0"
	status = "Development Started"
	language = "Go"
)
func printheader() {
	fmt.Println("Application:", appname)
	fmt.Println("Version:", verison)
	fmt.Println("Status:", status)
	fmt.Println("Language:", language)


}

func main(){
	printheader()
}