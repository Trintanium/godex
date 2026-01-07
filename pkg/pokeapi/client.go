package pokeapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type Client struct{
	baseURL string
}

func NewClient() *Client {
	return &Client{baseURL: "https://pokeapi.co/api/v2"}
}

func (c *Client) fetch(ctx context.Context, url string, v any) error {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return fmt.Errorf("status %d", res.StatusCode)
	}

	return json.NewDecoder(res.Body).Decode(v)
}