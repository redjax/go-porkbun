package commands

import (
	"fmt"

	"github.com/redjax/go-porkbun/internal/api"
)

func Check(client *api.Client, domain string) error {
	result, err := client.CheckDomain(domain)
	if err != nil {
		return err
	}

	fmt.Printf(
		"%s available: %t\n",
		domain,
		result.Available,
	)

	return nil
}
