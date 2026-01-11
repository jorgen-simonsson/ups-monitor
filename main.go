package main

import (
	"fmt"
	"log"
	"os"

	nut "github.com/robbiet480/go.nut"
)

func main() {
	// Connect to NUT server (default localhost:3493)
	host := "localhost"
	port := 3493

	if len(os.Args) > 1 {
		host = os.Args[1]
	}

	client, err := nut.Connect(host, port)
	if err != nil {
		log.Fatalf("Failed to connect to NUT server: %v", err)
	}
	defer client.Disconnect()

	fmt.Printf("Connected to NUT server at %s:%d\n\n", host, port)

	// Get list of UPS devices
	upsList, err := client.GetUPSList()
	if err != nil {
		log.Fatalf("Failed to get UPS list: %v", err)
	}

	if len(upsList) == 0 {
		fmt.Println("No UPS devices found")
		return
	}

	// Display info for each UPS
	for _, ups := range upsList {
		fmt.Printf("=== UPS: %s ===\n", ups.Name)
		fmt.Printf("Description: %s\n\n", ups.Description)

		// Display key variables
		displayVar(ups.Variables, "device.model", "Model")
		displayVar(ups.Variables, "device.mfr", "Manufacturer")
		displayVar(ups.Variables, "ups.status", "Status")
		displayVar(ups.Variables, "battery.charge", "Battery Charge")
		displayVar(ups.Variables, "battery.voltage", "Battery Voltage")
		displayVar(ups.Variables, "battery.runtime", "Runtime (sec)")
		displayVar(ups.Variables, "input.voltage", "Input Voltage")
		displayVar(ups.Variables, "output.voltage", "Output Voltage")
		displayVar(ups.Variables, "ups.load", "Load")
		displayVar(ups.Variables, "ups.temperature", "Temperature")

		fmt.Println()
	}
}

func displayVar(vars []nut.Variable, name, label string) {
	for _, v := range vars {
		if v.Name == name {
			fmt.Printf("%-20s: %v\n", label, v.Value)
			return
		}
	}
}
