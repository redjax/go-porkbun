package watch

import (
	"fmt"
	"time"

	"github.com/redjax/go-porkbun/internal/api"
	"github.com/redjax/go-porkbun/internal/notify"
	"github.com/redjax/go-porkbun/internal/watcher"
)

func Expiration(client *api.Client, interval time.Duration, thresholdDays int) error {
	if interval <= 0 {
		interval = defaultInterval
	}

	if thresholdDays <= 0 {
		thresholdDays = 30
	}

	notifiers, err := notify.NewFromEnv()
	if err != nil {
		return err
	}

	fmt.Printf("Loaded %d notifier(s)\n", len(notifiers))

	notifier := notify.NewMulti(notifiers)
	poller := watcher.NewExpiration(client)

	fmt.Printf("[%s] Starting expiration watcher\n", time.Now().Format(time.RFC3339))
	fmt.Printf("Alert threshold: %d days\n", thresholdDays)
	fmt.Println()

	result, err := poller.Poll(thresholdDays)
	if err != nil {
		return err
	}

	printExpiringDomains(result.Domains)

	fmt.Println()
	fmt.Printf("Watching domain expirations (interval: %s)\n", interval)
	fmt.Println()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		fmt.Printf("\n[%s] Checking domain expirations\n", time.Now().Format(time.RFC3339))

		result, err := poller.Poll(thresholdDays)
		if err != nil {
			fmt.Printf("Poll error: %v\n", err)
			continue
		}

		if len(result.Domains) == 0 {
			fmt.Printf("No domains expiring within %d days.\n", thresholdDays)
			continue
		}

		for _, d := range result.Domains {
			printExpiringDomain(d)

			if d.DaysRemaining <= thresholdDays {
				err := notifier.Send(notify.Message{
					Title:    fmt.Sprintf("Domain expiring soon: %s", d.Domain),
					Message:  formatExpirationNotification(d, thresholdDays),
					Priority: expirationPriority(d.DaysRemaining),
				})
				if err != nil {
					fmt.Printf("Notification error: %v\n", err)
				}
			}
		}
	}

	return nil
}

func expirationPriority(daysRemaining int) int {
	switch {
	case daysRemaining <= 0:
		return 10
	case daysRemaining <= 7:
		return 9
	case daysRemaining <= 14:
		return 8
	default:
		return 5
	}
}

func formatExpirationNotification(d watcher.ExpiringDomain, thresholdDays int) string {
	return fmt.Sprintf(
		"Domain: %s\n\nExpire Date: %s\nDays Remaining: %d\nThreshold: %d days\n\nThis domain is approaching expiration.",
		d.Domain,
		d.ExpireDate.Format("2006-01-02 15:04:05"),
		d.DaysRemaining,
		thresholdDays,
	)
}

func printExpiringDomains(domains []watcher.ExpiringDomain) {
	if len(domains) == 0 {
		fmt.Println("No domains expiring soon.")
		return
	}

	for _, d := range domains {
		printExpiringDomain(d)
	}
}

func printExpiringDomain(d watcher.ExpiringDomain) {
	fmt.Printf("Domain: %s\n", d.Domain)
	fmt.Printf("Expire Date: %s\n", d.ExpireDate.Format("2006-01-02 15:04:05"))
	fmt.Printf("Days Remaining: %d\n", d.DaysRemaining)

	if d.DaysRemaining <= 0 {
		fmt.Println("Status: EXPIRED OR EXPIRING NOW")
	} else if d.DaysRemaining <= 7 {
		fmt.Println("Status: CRITICAL")
	} else if d.DaysRemaining <= 14 {
		fmt.Println("Status: WARNING")
	} else {
		fmt.Println("Status: WATCH")
	}

	fmt.Println()
}
