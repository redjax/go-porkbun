package watcher

import (
	"strings"
	"time"

	"github.com/redjax/go-porkbun/internal/api"
)

type TransferState struct {
	Transfer    api.Transfer
	LastChecked time.Time
}

type Change struct {
	Domain     string
	Old        api.Transfer
	New        api.Transfer
	OccurredAt time.Time
}

type PollResult struct {
	Transfers []api.Transfer
	Changes   []Change
}

type Poller struct {
	client *api.Client
	state  map[string]TransferState
}

func New(client *api.Client) *Poller {
	return &Poller{
		client: client,
		state:  make(map[string]TransferState),
	}
}

func (p *Poller) PollTransfers() (*PollResult, error) {
	result, err := p.client.ListTransfers()
	if err != nil {
		return nil, err
	}

	now := time.Now()

	var changes []Change

	// Keep a copy of the previous state before updating anything.
	previousState := make(map[string]TransferState)

	for domain, state := range p.state {
		previousState[domain] = state
	}

	// Track what Porkbun currently reports.
	current := make(map[string]api.Transfer)

	for _, transfer := range result.Transfers {
		current[transfer.Domain] = transfer

		previous, exists := previousState[transfer.Domain]

		if exists && previous.Transfer.Status != transfer.Status {
			changes = append(changes, Change{
				Domain:     transfer.Domain,
				Old:        previous.Transfer,
				New:        transfer,
				OccurredAt: now,
			})
		}

		// Update state with the latest transfer information.
		p.state[transfer.Domain] = TransferState{
			Transfer:    transfer,
			LastChecked: now,
		}
	}

	// Detect transfers that disappeared from active transfers.
	for domain, previous := range previousState {
		if _, exists := current[domain]; !exists {

			removed := api.Transfer{
				Domain:            domain,
				Status:            "REMOVED",
				StatusDescription: "Transfer completed or is no longer active.",
			}

			changes = append(changes, Change{
				Domain:     domain,
				Old:        previous.Transfer,
				New:        removed,
				OccurredAt: now,
			})

			delete(p.state, domain)
		}
	}

	return &PollResult{
		Transfers: result.Transfers,
		Changes:   changes,
	}, nil
}

func (p *Poller) PollTransfer(domain string) (*PollResult, error) {
	result, err := p.client.GetTransfer(domain)
	if err != nil {
		if strings.Contains(err.Error(), "TRANSFER_NOT_FOUND") {
			delete(p.state, domain)
			return &PollResult{
				Transfers: nil,
				Changes:   nil,
			}, nil
		}
		return nil, err
	}

	now := time.Now()
	transfer := result.Transfer

	var changes []Change

	previous, exists := p.state[domain]

	if exists && transfer.Status == "" {
		changes = append(changes, Change{
			Domain: domain,
			Old:    previous.Transfer,
			New: api.Transfer{
				Domain: domain,
				Status: "REMOVED",
			},
			OccurredAt: now,
		})

		delete(p.state, domain)

		return &PollResult{
			Transfers: nil,
			Changes:   changes,
		}, nil
	}

	if exists && previous.Transfer.Status != transfer.Status {
		changes = append(changes, Change{
			Domain:     domain,
			Old:        previous.Transfer,
			New:        transfer,
			OccurredAt: now,
		})
	}

	p.state[domain] = TransferState{
		Transfer:    transfer,
		LastChecked: now,
	}

	return &PollResult{
		Transfers: []api.Transfer{transfer},
		Changes:   changes,
	}, nil
}
