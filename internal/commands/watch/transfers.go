package watch

import (
	"fmt"
	"time"

	"github.com/redjax/go-porkbun/internal/api"
	"github.com/redjax/go-porkbun/internal/notify"
	"github.com/redjax/go-porkbun/internal/watcher"
)

func Transfers(client *api.Client, interval time.Duration, domain string) error {
	if interval <= 0 {
		interval = defaultInterval
	}

	notifiers, err := notify.NewFromEnv()
	if err != nil {
		return err
	}

	fmt.Printf("Loaded %d notifier(s)\n", len(notifiers))

	notifier := notify.NewMulti(notifiers)

	poller := watcher.New(client)

	fmt.Printf(
		"[%s] Starting transfer watcher\n",
		time.Now().Format(time.RFC3339),
	)

	if domain != "" {
		fmt.Printf("Watching domain: %s\n", domain)
	}

	fmt.Println()

	// Initial check immediately.
	result, err := pollTransfers(poller, domain)
	if err != nil {
		return err
	}

	printTransfers(result.Transfers)

	fmt.Println()
	fmt.Printf(
		"Watching transfers (interval: %s)\n",
		interval,
	)
	fmt.Println()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		fmt.Printf(
			"\n[%s] Checking transfers\n",
			time.Now().Format(time.RFC3339),
		)

		result, err := pollTransfers(poller, domain)
		if err != nil {
			fmt.Printf("Poll error: %v\n", err)
			continue
		}

		if len(result.Changes) == 0 {
			fmt.Println("No transfer changes.")
		}

		for _, change := range result.Changes {
			printChange(change)

			if shouldNotify(change) {
				err := notifier.Send(notify.Message{
					Title: fmt.Sprintf(
						"Transfer update: %s",
						change.Domain,
					),
					Message:  formatTransferNotification(change),
					Priority: 5,
				})

				if err != nil {
					fmt.Printf(
						"Notification error: %v\n",
						err,
					)
				}
			}
		}

		if len(result.Transfers) == 0 {
			fmt.Println("No active transfers.")
		} else {
			fmt.Printf(
				"Active transfers remaining: %d\n",
				len(result.Transfers),
			)

			printTransfers(result.Transfers)
		}
	}

	return nil
}

func pollTransfers(
	poller *watcher.Poller,
	domain string,
) (*watcher.PollResult, error) {
	if domain == "" {
		return poller.PollTransfers()
	}

	return poller.PollTransfer(domain)
}

func shouldNotify(change watcher.Change) bool {
	switch change.New.Status {
	case "COMPLETED",
		"FAILED",
		"CANCELLED",
		"REMOVED":
		return true

	default:
		return false
	}
}

func formatTransferNotification(change watcher.Change) string {
	if change.New.Status == "REMOVED" {
		return fmt.Sprintf(
			`Domain: %s

Status:
%s
→
Completed

The transfer is no longer active in Porkbun.`,
			change.Domain,
			change.Old.DisplayStatus(),
		)
	}

	return fmt.Sprintf(
		`Domain: %s

Status:
%s
→
%s

Details:
%s

Transfer Date:
%s

Order ID:
%s`,
		change.New.Domain,
		change.Old.DisplayStatus(),
		change.New.DisplayStatus(),
		change.New.StatusDescription,
		change.New.TransferDate,
		change.New.OrderID,
	)
}

func printChange(change watcher.Change) {
	fmt.Printf(
		"\n[%s] Transfer changed\n",
		change.OccurredAt.Format(time.RFC3339),
	)

	fmt.Printf("Domain: %s\n", change.Domain)

	fmt.Printf(
		"Status: %s → %s\n",
		change.Old.DisplayStatus(),
		change.New.DisplayStatus(),
	)

	fmt.Printf(
		"API Status: %s → %s\n",
		change.Old.Status,
		change.New.Status,
	)

	if change.New.StatusDescription != "" {
		fmt.Printf(
			"Details: %s\n",
			change.New.StatusDescription,
		)
	}

	if change.New.TransferDate != "" {
		fmt.Printf(
			"Transfer Date: %s\n",
			change.New.TransferDate,
		)
	}

	if change.New.OrderID != "" {
		fmt.Printf(
			"Order ID: %s\n",
			change.New.OrderID,
		)
	}

	fmt.Println()
}

func printTransfers(transfers []api.Transfer) {
	if len(transfers) == 0 {
		fmt.Println("No active transfers.")
		return
	}

	for _, t := range transfers {
		fmt.Printf("Domain: %s\n", t.Domain)
		fmt.Printf("Status: %s\n", t.DisplayStatus())
		fmt.Printf("API Status: %s\n", t.Status)

		if t.StatusDescription != "" {
			fmt.Printf(
				"Details: %s\n",
				t.StatusDescription,
			)
		}

		if t.TransferDate != "" {
			fmt.Printf(
				"Transfer Date: %s\n",
				t.TransferDate,
			)
		}

		if t.OrderID != "" {
			fmt.Printf(
				"Order ID: %s\n",
				t.OrderID,
			)
		}

		fmt.Println()
	}
}
