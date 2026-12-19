package checko

import "net/http"

const BASEURL = "https://api.checko.ru/v2/"

type Client struct {
	token   string
	baseURL string
	client  *http.Client
}

func NewClient(token string, client *http.Client) *Client {
	if client == nil {
		client = &http.Client{}
	}
	return &Client{
		token:   token,
		baseURL: BASEURL,
		client:  client,
	}
}
