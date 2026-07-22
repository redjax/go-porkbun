package api

import (
	"fmt"
	"net/http"
)

type DNSRecord struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Content string `json:"content"`
	TTL     string `json:"ttl"`
	Prio    string `json:"prio"`
	Notes   any    `json:"notes"`
}

type ListDNSRecordsResponse struct {
	Status     string      `json:"status"`
	Cloudflare string      `json:"cloudflare"`
	Records    []DNSRecord `json:"records"`
}

func (c *Client) ListDNSRecords(domain string) (*ListDNSRecordsResponse, error) {
	req, err := http.NewRequest(
		http.MethodGet,
		fmt.Sprintf("%s/dns/retrieve/%s", baseURL, domain),
		nil,
	)
	if err != nil {
		return nil, err
	}

	var result ListDNSRecordsResponse
	if err := c.doAuthenticatedRequest(req, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (r DNSRecord) DisplayType() string {
	switch r.Type {
	case "A":
		return "A record"
	case "AAAA":
		return "AAAA record"
	case "CNAME":
		return "CNAME record"
	case "MX":
		return "MX record"
	case "TXT":
		return "TXT record"
	case "HTTPS":
		return "HTTPS record"
	case "SVCB":
		return "SVCB record"
	case "SSHFP":
		return "SSHFP record"
	default:
		return r.Type + " record"
	}
}

func (r DNSRecord) Summary() string {
	switch r.Type {
	case "A", "AAAA", "CNAME", "TXT", "HTTPS", "SVCB", "SSHFP":
		return fmt.Sprintf("%s %s -> %s", r.DisplayType(), r.Name, r.Content)
	case "MX":
		if r.Prio != "" {
			return fmt.Sprintf("%s %s -> %s (prio %s)", r.DisplayType(), r.Name, r.Content, r.Prio)
		}
		return fmt.Sprintf("%s %s -> %s", r.DisplayType(), r.Name, r.Content)
	default:
		return fmt.Sprintf("%s %s -> %s", r.DisplayType(), r.Name, r.Content)
	}
}
