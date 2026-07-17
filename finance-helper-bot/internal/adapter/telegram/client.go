package telegram

import "net/http"

type Client struct {
	baseURL    string
	httpClient http.Client
}

func NewClient(baseURL, token string) *Client {
	return &Client{
		baseURL:    baseURL,
		httpClient: http.Client{},
	}
}

func (c *Client) SendMessage(chatID int64, text string) error {
	return nil
}
