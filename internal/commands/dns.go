package commands

import (
	"fmt"

	"github.com/redjax/go-porkbun/internal/api"
)

func DNS(client *api.Client, domain string) error {
	resp, err := client.ListDNSRecords(domain)
	if err != nil {
		return err
	}

	fmt.Printf("Domain: %s\n", domain)
	fmt.Printf("Cloudflare: %s\n", resp.Cloudflare)
	fmt.Println()

	for _, r := range resp.Records {
		fmt.Println(r.Summary())
		fmt.Printf("ID: %s\n", r.ID)
		fmt.Printf("TTL: %s\n", r.TTL)

		if r.Prio != "" {
			fmt.Printf("Priority: %s\n", r.Prio)
		}

		if r.Notes != nil {
			fmt.Printf("Notes: %v\n", r.Notes)
		}

		fmt.Println()
	}

	return nil
}
