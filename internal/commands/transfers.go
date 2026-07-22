package commands

import (
	"fmt"

	"github.com/redjax/go-porkbun/internal/api"
)

func Transfers(client *api.Client) error {
	transfers, err := client.ListTransfers()
	if err != nil {
		return err
	}

	for _, t := range transfers.Transfers {
		fmt.Printf("%s\n", t.Domain)
		fmt.Printf("  Status: %s\n", t.DisplayStatus())
		fmt.Printf("  API Status: %s\n", t.Status)
		fmt.Printf("  Details: %s\n", t.StatusDescription)
		fmt.Printf("  Date: %s\n", t.TransferDate)
		fmt.Printf("  Order ID: %s\n", t.OrderID)
		fmt.Println()
	}

	return nil
}
