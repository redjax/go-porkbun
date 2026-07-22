package api

import "fmt"

type ConnectivityResult struct {
	IPResponse          *IPResponse
	DomainCheckResponse *CheckDomainResponse
}

func (c *Client) TestConnectivity() (*ConnectivityResult, error) {
	ip, err := c.IP()
	if err != nil {
		return nil, fmt.Errorf("ip connectivity test failed: %w", err)
	}

	domainCheck, err := c.CheckDomain("example.com")
	if err != nil {
		return nil, fmt.Errorf("authentication test failed: %w", err)
	}

	return &ConnectivityResult{
		IPResponse:          ip,
		DomainCheckResponse: domainCheck,
	}, nil
}
