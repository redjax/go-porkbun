package watcher

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/redjax/go-porkbun/internal/api"
)

type ExpiringDomain struct {
	Domain        string
	ExpireDate    time.Time
	DaysRemaining int
}

type ExpirationChange struct {
	Domain     string
	OldDays    int
	NewDays    int
	ExpireDate time.Time
	OccurredAt time.Time
}

type ExpirationPollResult struct {
	Domains []ExpiringDomain
	Changes []ExpirationChange
}

type ExpirationPoller struct {
	client *api.Client
	state  map[string]ExpiringDomain
}

func NewExpiration(client *api.Client) *ExpirationPoller {
	return &ExpirationPoller{
		client: client,
		state:  make(map[string]ExpiringDomain),
	}
}

func (p *ExpirationPoller) Poll(thresholdDays int) (*ExpirationPollResult, error) {
	resp, err := p.client.ListDomains()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	result := &ExpirationPollResult{
		Domains: make([]ExpiringDomain, 0, len(resp.Domains)),
		Changes: []ExpirationChange{},
	}

	previous := make(map[string]ExpiringDomain, len(p.state))
	for k, v := range p.state {
		previous[k] = v
	}

	for _, d := range resp.Domains {
		expireDate, err := parsePorkbunDate(d.ExpireDate)
		if err != nil {
			continue
		}

		days := daysUntil(expireDate, now)
		current := ExpiringDomain{
			Domain:        d.Domain,
			ExpireDate:    expireDate,
			DaysRemaining: days,
		}

		result.Domains = append(result.Domains, current)

		prev, existed := previous[d.Domain]
		if existed && prev.DaysRemaining != current.DaysRemaining {
			result.Changes = append(result.Changes, ExpirationChange{
				Domain:     d.Domain,
				OldDays:    prev.DaysRemaining,
				NewDays:    current.DaysRemaining,
				ExpireDate: expireDate,
				OccurredAt: now,
			})
		}

		p.state[d.Domain] = current
	}

	for domain, prev := range previous {
		found := false
		for _, d := range resp.Domains {
			if d.Domain == domain {
				found = true
				break
			}
		}
		if !found {
			delete(p.state, domain)
			result.Changes = append(result.Changes, ExpirationChange{
				Domain:     domain,
				OldDays:    prev.DaysRemaining,
				NewDays:    -1,
				ExpireDate: prev.ExpireDate,
				OccurredAt: now,
			})
		}
	}

	filtered := make([]ExpiringDomain, 0, len(result.Domains))
	for _, d := range result.Domains {
		if d.DaysRemaining <= thresholdDays {
			filtered = append(filtered, d)
		}
	}
	result.Domains = filtered

	return result, nil
}

func parsePorkbunDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("empty date")
	}

	layouts := []string{
		"2006-01-02 15:04:05",
		"2006-01-02",
		time.RFC3339,
		time.RFC3339Nano,
	}

	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, nil
		}
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}

	if unix, err := strconv.ParseInt(s, 10, 64); err == nil {
		return time.Unix(unix, 0), nil
	}

	return time.Time{}, fmt.Errorf("unsupported date format: %q", s)
}

func daysUntil(expireDate, now time.Time) int {
	d := expireDate.Sub(now)
	return int(d.Hours() / 24)
}
