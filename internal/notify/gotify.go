package notify

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
)

type Gotify struct {
	URL   string
	Token string

	client *http.Client
}

type gotifyMessage struct {
	Message  string `json:"message"`
	Title    string `json:"title,omitempty"`
	Priority int    `json:"priority,omitempty"`
}

func NewGotify() (*Gotify, error) {
	server := os.Getenv("GOTIFY_URL")
	token := os.Getenv("GOTIFY_TOKEN")

	if server == "" {
		return nil, fmt.Errorf("GOTIFY_URL is not set")
	}

	if token == "" {
		return nil, fmt.Errorf("GOTIFY_TOKEN is not set")
	}

	return &Gotify{
		URL:    strings.TrimRight(server, "/"),
		Token:  token,
		client: &http.Client{},
	}, nil
}

func (g *Gotify) Send(msg Message) error {
	endpoint := fmt.Sprintf(
		"%s/message?token=%s",
		g.URL,
		url.QueryEscape(g.Token),
	)

	body := gotifyMessage{
		Message:  msg.Message,
		Title:    msg.Title,
		Priority: msg.Priority,
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(
		http.MethodPost,
		endpoint,
		strings.NewReader(string(payload)),
	)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("gotify returned %s", resp.Status)
	}

	return nil
}
