package api

import (
	"fmt"
	"net/http"
)

type Transfer struct {
	Domain            string `json:"domain"`
	Status            string `json:"status"`
	StatusDescription string `json:"statusDescription"`
	TransferDate      string `json:"transferDate"`
	OrderID           string `json:"orderId"`
}

type GetTransferResponse struct {
	Status   string   `json:"status"`
	Transfer Transfer `json:"transfer"`
}

type ListTransfersResponse struct {
	Status    string     `json:"status"`
	Transfers []Transfer `json:"transfers"`
}

func (c *Client) GetTransfer(domain string) (*GetTransferResponse, error) {
	url := fmt.Sprintf(
		"%s/domain/getTransfer/%s",
		baseURL,
		domain,
	)

	req, err := http.NewRequest(
		http.MethodGet,
		url,
		nil,
	)
	if err != nil {
		return nil, err
	}

	var result GetTransferResponse

	if err := c.doAuthenticatedRequest(req, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *Client) ListTransfers() (*ListTransfersResponse, error) {
	req, err := http.NewRequest(
		http.MethodGet,
		baseURL+"/domain/listTransfers",
		nil,
	)
	if err != nil {
		return nil, err
	}

	var result ListTransfersResponse

	if err := c.doAuthenticatedRequest(req, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (t Transfer) DisplayStatus() string {
	switch t.Status {
	case "NEW":
		return "New transfer"

	case "PROCTRANSFER":
		return "Pending transfer from losing registrar"

	case "COMPLETED":
		return "Transfer completed"

	case "CANCELLED":
		return "Transfer cancelled"

	case "PENDINGDONENOTICE":
		return "Waiting for transfer completion notice"

	case "REMOVED":
		return "Transfer removed from active transfers"

	default:
		return t.StatusDescription
	}
}
