package watch

import (
	"fmt"
	"time"

	"github.com/redjax/go-porkbun/internal/api"
	"github.com/redjax/go-porkbun/internal/notify"
	"github.com/redjax/go-porkbun/internal/watcher"
)

func DNS(client *api.Client, interval time.Duration, domain string) error {
	if interval <= 0 {
		interval = defaultInterval
	}

	notifiers, err := notify.NewFromEnv()
	if err != nil {
		return err
	}

	fmt.Printf("Loaded %d notifier(s)\n", len(notifiers))

	notifier := notify.NewMulti(notifiers)
	poller := watcher.NewDNS(client)

	fmt.Printf(
		"[%s] Starting DNS watcher\n",
		time.Now().Format(time.RFC3339),
	)

	fmt.Printf("Watching domain: %s\n", domain)
	fmt.Println()

	result, err := poller.Poll(domain)
	if err != nil {
		return err
	}

	printDNSRecords(result.Records)

	fmt.Println()
	fmt.Printf("Watching DNS records (interval: %s)\n", interval)
	fmt.Println()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		fmt.Printf("\n[%s] Checking DNS records\n", time.Now().Format(time.RFC3339))

		result, err := poller.Poll(domain)
		if err != nil {
			fmt.Printf("Poll error: %v\n", err)
			continue
		}

		if len(result.Changes) == 0 {
			fmt.Println("No DNS changes.")
		}

		for _, change := range result.Changes {
			printDNSChange(change)

			if shouldNotifyDNS(change) {
				err := notifier.Send(notify.Message{
					Title:    fmt.Sprintf("DNS update: %s", change.Domain),
					Message:  formatDNSNotification(change),
					Priority: 5,
				})
				if err != nil {
					fmt.Printf("Notification error: %v\n", err)
				}
			}
		}

		if len(result.Records) == 0 {
			fmt.Println("No DNS records.")
		} else {
			printDNSRecords(result.Records)
		}
	}

	return nil
}

func shouldNotifyDNS(change watcher.DNSChange) bool {
	return true
}

func formatDNSNotification(change watcher.DNSChange) string {
	switch change.ChangeType {
	case watcher.DNSChangeAdded:
		return fmt.Sprintf("Domain: %s\n\nAdded:\n%s", change.Domain, change.New.Summary())
	case watcher.DNSChangeRemoved:
		return fmt.Sprintf("Domain: %s\n\nRemoved:\n%s", change.Domain, change.Old.Summary())
	default:
		return fmt.Sprintf(
			"Domain: %s\n\nChanged:\n%s\n→\n%s",
			change.Domain,
			change.Old.Summary(),
			change.New.Summary(),
		)
	}
}

func printDNSChange(change watcher.DNSChange) {
	fmt.Printf(
		"\n[%s] DNS record changed\n",
		change.OccurredAt.Format(time.RFC3339),
	)

	fmt.Printf("Domain: %s\n", change.Domain)
	fmt.Printf("Record ID: %s\n", change.RecordID)
	fmt.Printf("Name: %s\n", change.Name)
	fmt.Printf("Type: %s\n", change.Type)
	fmt.Printf("Change: %s\n", change.ChangeType)

	switch change.ChangeType {
	case watcher.DNSChangeAdded:
		if change.New != nil {
			fmt.Printf("New: %s\n", change.New.Summary())
		}
	case watcher.DNSChangeRemoved:
		if change.Old != nil {
			fmt.Printf("Old: %s\n", change.Old.Summary())
		}
	default:
		if change.Old != nil {
			fmt.Printf("Old: %s\n", change.Old.Summary())
		}
		if change.New != nil {
			fmt.Printf("New: %s\n", change.New.Summary())
		}
	}

	fmt.Println()
}

func printDNSRecords(records []api.DNSRecord) {
	if len(records) == 0 {
		fmt.Println("No DNS records.")
		return
	}

	for _, r := range records {
		fmt.Printf("ID: %s\n", r.ID)
		fmt.Printf("Name: %s\n", r.Name)
		fmt.Printf("Type: %s\n", r.Type)
		fmt.Printf("Content: %s\n", r.Content)
		fmt.Printf("TTL: %s\n", r.TTL)

		if r.Prio != "" {
			fmt.Printf("Priority: %s\n", r.Prio)
		}

		if r.Notes != nil {
			fmt.Printf("Notes: %v\n", r.Notes)
		}

		fmt.Println()
	}
}
