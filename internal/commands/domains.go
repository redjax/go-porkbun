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
		fmt.Printf(
			"%s (%s) expires %s\n",
			d.Domain,
			d.Status,
			d.ExpireDate,
		)
	}

	return nil
}
