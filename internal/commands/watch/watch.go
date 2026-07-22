package watch

import (
	"fmt"
	"os"
	"time"

	"github.com/redjax/go-porkbun/internal/api"
)

const defaultInterval = 5 * time.Minute

func Execute(client *api.Client) error {
	if len(os.Args) < 3 {
		usage()
		return nil
	}

	interval := defaultInterval
	domain := ""

	for i := 3; i < len(os.Args); i++ {
		switch os.Args[i] {

		case "--interval":
			if i+1 >= len(os.Args) {
				return fmt.Errorf("--interval requires a duration")
			}

			d, err := time.ParseDuration(os.Args[i+1])
			if err != nil {
				return fmt.Errorf("invalid interval %q: %w", os.Args[i+1], err)
			}

			interval = d
			i++

		case "--domain":
			if i+1 >= len(os.Args) {
				return fmt.Errorf("--domain requires a domain name")
			}

			domain = os.Args[i+1]
			i++

		case "-h", "--help":
			usage()
			return nil

		default:
			return fmt.Errorf("unknown option: %s", os.Args[i])
		}
	}

	switch os.Args[2] {

	case "transfers":
		return Transfers(client, interval, domain)

	case "availability":
		return Availability(client, interval)

	default:
		usage()
		return nil
	}
}

func usage() {
	fmt.Println(`
Usage:

  porkbun-cli watch transfers [options]

Options:

  --interval <duration>    Poll interval (default 5m)
  --domain <domain>        Watch a single transfer
  -h, --help               Show this help

Examples:

  porkbun-cli watch transfers

  porkbun-cli watch transfers --interval 30s

  porkbun-cli watch transfers --domain techobyte.xyz

  porkbun-cli watch transfers --domain techobyte.xyz --interval 15s`)
}
