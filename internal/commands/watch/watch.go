package watch

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/redjax/go-porkbun/internal/api"
	"github.com/redjax/go-porkbun/internal/config"
)

const defaultInterval = 5 * time.Minute

func Execute(client *api.Client) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if len(os.Args) < 3 {
		usage()
		return nil
	}

	switch os.Args[2] {
	case "transfers":
		domain := ""
		if len(os.Args) > 3 {
			domain = os.Args[3]
		}
		return Transfers(client, cfg.WatchInterval, domain)

	case "dns":
		if len(os.Args) < 4 {
			return fmt.Errorf("usage: porkbun-cli watch dns <domain>")
		}
		return DNS(client, cfg.WatchInterval, os.Args[3])

	case "domains":
		thresholdDays := 30
		if len(os.Args) > 3 {
			if n, err := strconv.Atoi(os.Args[3]); err == nil {
				thresholdDays = n
			} else {
				return fmt.Errorf("usage: porkbun-cli watch domains [threshold-days]")
			}
		}
		return Expiration(client, cfg.WatchInterval, thresholdDays)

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

  porkbun-cli watch transfers --domain techobyte.xyz --interval 15s

  porkbun-cli watch dns <domain>
      Watch DNS record changes

  porkbun-cli watch domains [threshold-days]
      Watch domains expiring soon (default threshold: 30 days)`)
}
