package watch

import (
	"flag"
	"fmt"
	"os"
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
		return executeTransfers(client, cfg)

	case "dns":
		if len(os.Args) < 4 {
			return fmt.Errorf("usage: porkbun-cli watch dns <domain>")
		}
		return DNS(client, cfg.WatchInterval, os.Args[3])

	default:
		usage()
		return nil
	}
}

func executeTransfers(client *api.Client, cfg *config.Config) error {
	fs := flag.NewFlagSet("watch transfers", flag.ContinueOnError)
	interval := fs.Duration("interval", cfg.WatchInterval, "poll interval")
	domain := fs.String("domain", "", "watch a single transfer")

	if err := fs.Parse(os.Args[3:]); err != nil {
		return err
	}

	if fs.NArg() > 0 && *domain == "" {
		*domain = fs.Arg(0)
	}

	return Transfers(client, *interval, *domain)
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
      Watch DNS record changes`)
}
