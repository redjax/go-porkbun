package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

const baseURL = "https://api.porkbun.com/api/json/v3"

type Client struct {
	apiKey     string
	apiSecret  string
	httpClient *http.Client
}

type IPResponse struct {
	Status string `json:"status"`
	YourIP string `json:"yourIp"`
}

type CheckDomainResponse struct {
	Status    string `json:"status"`
	Available bool   `json:"available"`
}

// Redacts sensitive strings when printing client config.
func (c *Client) String() string {
	return fmt.Sprintf(
		"Client{apiKey=%q, apiSecret=%q}",
		redact(c.apiKey),
		redact(c.apiSecret),
	)
}

// Replace sensitive text with symbols.
func redact(s string) string {
	if len(s) <= 8 {
		return "********"
	}

	return s[:4] + "..." + s[len(s)-4:]
}

func (c *Client) IP() (*IPResponse, error) {
	resp, err := c.httpClient.Get(baseURL + "/ip")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result IPResponse

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *Client) CheckDomain(domain string) (*CheckDomainResponse, error) {
	body := authRequest{
		APIKey:       c.apiKey,
		SecretAPIKey: c.apiSecret,
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf(
		"%s/domain/checkDomain/%s",
		baseURL,
		domain,
	)

	req, err := http.NewRequest(
		http.MethodPost,
		url,
		bytes.NewReader(jsonBody),
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	var result CheckDomainResponse

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

func New() (*Client, error) {
	apiKey := os.Getenv("PORKBUN_API_KEY")
	apiSecret := os.Getenv("PORKBUN_API_SECRET")

	if apiKey == "" {
		return nil, fmt.Errorf("PORKBUN_API_KEY is not set")
	}

	if apiSecret == "" {
		return nil, fmt.Errorf("PORKBUN_API_SECRET is not set")
	}

	return &Client{
		apiKey:    apiKey,
		apiSecret: apiSecret,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}, nil
}
