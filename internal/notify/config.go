package notify

import (
	"os"
	"strconv"
)

func NewFromEnv() ([]Notifier, error) {
	var notifiers []Notifier

	if enabled("NOTIFY_GOTIFY") {
		gotify, err := NewGotify()
		if err != nil {
			return nil, err
		}

		notifiers = append(notifiers, gotify)
	}

	// Ntfy notifications
	// if enabled("NOTIFY_NTFY") {
	//     ntfy, err := NewNtfy()
	//     if err != nil {
	//         return nil, err
	//     }
	//
	//     notifiers = append(notifiers, ntfy)
	// }

	return notifiers, nil
}

func enabled(name string) bool {
	value := os.Getenv(name)

	enabled, err := strconv.ParseBool(value)
	if err != nil {
		return false
	}

	return enabled
}
