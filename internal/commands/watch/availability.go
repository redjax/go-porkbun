package watch

import (
	"fmt"
	"time"

	"github.com/redjax/go-porkbun/internal/api"
)

func Availability(client *api.Client, interval time.Duration) error {
	_ = client
	_ = interval

	fmt.Println("Availability watcher not implemented yet")
	return nil
}
