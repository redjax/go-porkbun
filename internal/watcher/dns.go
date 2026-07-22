package watcher

import (
	"fmt"
	"time"

	"github.com/redjax/go-porkbun/internal/api"
)

type DNSState struct {
	Record      api.DNSRecord
	LastChecked time.Time
}

type DNSChangeType string

const (
	DNSChangeAdded   DNSChangeType = "ADDED"
	DNSChangeUpdated DNSChangeType = "UPDATED"
	DNSChangeRemoved DNSChangeType = "REMOVED"
)

type DNSChange struct {
	Domain     string
	RecordID   string
	Name       string
	Type       string
	Old        *api.DNSRecord
	New        *api.DNSRecord
	ChangeType DNSChangeType
	OccurredAt time.Time
}

type DNSPollResult struct {
	Records []api.DNSRecord
	Changes []DNSChange
}

type DNSPoller struct {
	client *api.Client
	state  map[string]DNSState
}

func NewDNS(client *api.Client) *DNSPoller {
	return &DNSPoller{
		client: client,
		state:  make(map[string]DNSState),
	}
}

func (p *DNSPoller) Poll(domain string) (*DNSPollResult, error) {
	resp, err := p.client.ListDNSRecords(domain)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	changes := []DNSChange{}
	current := make(map[string]api.DNSRecord)

	previous := make(map[string]DNSState, len(p.state))
	for k, v := range p.state {
		previous[k] = v
	}

	for _, record := range resp.Records {
		key := dnsRecordKey(record)
		current[key] = record

		prev, exists := previous[key]
		switch {
		case !exists:
			newCopy := record
			changes = append(changes, DNSChange{
				Domain:     domain,
				RecordID:   record.ID,
				Name:       record.Name,
				Type:       record.Type,
				New:        &newCopy,
				ChangeType: DNSChangeAdded,
				OccurredAt: now,
			})
		case !dnsRecordEqual(prev.Record, record):
			oldCopy := prev.Record
			newCopy := record
			changes = append(changes, DNSChange{
				Domain:     domain,
				RecordID:   record.ID,
				Name:       record.Name,
				Type:       record.Type,
				Old:        &oldCopy,
				New:        &newCopy,
				ChangeType: DNSChangeUpdated,
				OccurredAt: now,
			})
		}

		p.state[key] = DNSState{
			Record:      record,
			LastChecked: now,
		}
	}

	for key, prev := range previous {
		if _, exists := current[key]; !exists {
			oldCopy := prev.Record
			changes = append(changes, DNSChange{
				Domain:     domain,
				RecordID:   oldCopy.ID,
				Name:       oldCopy.Name,
				Type:       oldCopy.Type,
				Old:        &oldCopy,
				New:        nil,
				ChangeType: DNSChangeRemoved,
				OccurredAt: now,
			})
			delete(p.state, key)
		}
	}

	return &DNSPollResult{
		Records: resp.Records,
		Changes: changes,
	}, nil
}

func dnsRecordKey(r api.DNSRecord) string {
	if r.ID != "" {
		return "id:" + r.ID
	}
	return "fallback:" + r.Name + ":" + r.Type + ":" + r.Content
}

func dnsRecordEqual(a, b api.DNSRecord) bool {
	return a.Name == b.Name &&
		a.Type == b.Type &&
		a.Content == b.Content &&
		a.TTL == b.TTL &&
		a.Prio == b.Prio &&
		fmt.Sprint(a.Notes) == fmt.Sprint(b.Notes)
}
