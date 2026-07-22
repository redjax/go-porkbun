package notify

import "fmt"

type Multi struct {
	notifiers []Notifier
}

func NewMulti(notifiers []Notifier) *Multi {
	return &Multi{
		notifiers: notifiers,
	}
}

func (m *Multi) Send(message Message) error {
	if len(m.notifiers) == 0 {
		return fmt.Errorf("no notification providers configured")
	}

	for _, notifier := range m.notifiers {
		if err := notifier.Send(message); err != nil {
			return err
		}
	}

	return nil
}
