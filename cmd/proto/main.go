package main

import (
	"fmt"
	"log"

	"github.com/redjax/go-porkbun/internal/api"
)

func main() {
	client, err := api.New()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(client)

	fmt.Println("Testing connectivity & API key authentication")

	result, err := client.TestConnectivity()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Connectivity tests passed")

	fmt.Printf("Public IP: %s\n", result.IPResponse.YourIP)
	fmt.Printf("Authenticated request check status: %s\n", result.DomainCheckResponse.Status)

	fmt.Println("Listing domain transfers")
	transfers, err := client.ListTransfers()
	if err != nil {
		log.Fatal(err)
	}

	for _, t := range transfers.Transfers {
		fmt.Printf("Domain: %s\n", t.Domain)
		fmt.Printf("Status: %s\n", t.DisplayStatus())
		fmt.Printf("API Status: %s\n", t.Status)
		fmt.Printf("Details: %s\n", t.StatusDescription)
		fmt.Printf("Date: %s\n", t.TransferDate)
		fmt.Printf("Order ID: %s\n", t.OrderID)
		fmt.Println()
	}
}
