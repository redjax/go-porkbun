package commands

import (
	"fmt"

	"github.com/redjax/go-porkbun/internal/api"
)

func Domains(client *api.Client) error {
	domains, err := client.ListDomains()
	if err != nil {
		return err
	}

	for _, d := range domains.Domains {
		fmt.Printf("%s\n", d.Domain)
		fmt.Printf("  Status: %s\n", d.Status)
		fmt.Printf("  TLD: %s\n", d.TLD)
		fmt.Printf("  Create Date: %s\n", d.CreateDate)
		fmt.Printf("  Expire Date: %s\n", d.ExpireDate)
		fmt.Printf("  Auto Renew: %d\n", d.AutoRenew)
		fmt.Printf("  API Enabled: %d\n", d.APIEnabled)
		fmt.Println()
	}

	return nil
}
