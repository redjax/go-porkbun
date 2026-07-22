package api

import (
	"net/http"
)

type Domain struct {
	Domain     string `json:"domain"`
	Status     string `json:"status"`
	TLD        string `json:"tld"`
	CreateDate string `json:"createDate"`
	ExpireDate string `json:"expireDate"`
	AutoRenew  int    `json:"autoRenew"`
	APIEnabled int    `json:"apiAccess"`
}

type ListDomainsResponse struct {
	Status  string   `json:"status"`
	Count   int      `json:"count"`
	Domains []Domain `json:"domains"`
}

func (c *Client) ListDomains() (*ListDomainsResponse, error) {
	req, err := http.NewRequest(
		http.MethodGet,
		baseURL+"/domain/listAll?start=0",
		nil,
	)
	if err != nil {
		return nil, err
	}

	var result ListDomainsResponse

	if err := c.doAuthenticatedRequest(req, &result); err != nil {
		return nil, err
	}

	return &result, nil
}
