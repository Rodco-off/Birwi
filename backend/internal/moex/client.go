package moex

import (
	"net/http"
	"time"
)

type Client struct {
	Client  *http.Client
	BaseURL string
}

func NewClient(client *http.Client) *Client {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	return &Client{
		Client:  client,
		BaseURL: BASEURL,
	}
}
