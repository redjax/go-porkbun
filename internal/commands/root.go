package commands

import (
	"fmt"
	"os"

	"github.com/redjax/go-porkbun/internal/api"
	"github.com/redjax/go-porkbun/internal/commands/watch"
)

func Execute() error {
	client, err := api.New()
	if err != nil {
		return err
	}

	if len(os.Args) < 2 {
		usage()
		return nil
	}

	switch os.Args[1] {
	case "transfers":
		return Transfers(client)

	case "domains":
		return Domains(client)

	case "dns":
		if len(os.Args) < 3 {
			return fmt.Errorf("usage: porkbun-cli dns <domain>")
		}
		return DNS(client, os.Args[2])

	case "check":
		if len(os.Args) < 3 {
			return fmt.Errorf("usage: porkbun-cli check <domain>")
		}
		return Check(client, os.Args[2])

	case "watch":
		return watch.Execute(client)

	default:
		usage()
		return nil
	}
}

func usage() {
	fmt.Println(`
Usage:

  porkbun-cli transfers
      List active transfers

  porkbun-cli domains
      List domains

  porkbun-cli dns <domain>
      List DNS records for a domain

  porkbun-cli check <domain>
      Check domain availability

  porkbun-cli watch
      Watch transfer status changes`)
}
