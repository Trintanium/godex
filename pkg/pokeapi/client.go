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
func (c *Client) FetchPokemon(ctx context.Context, id int, v any) error {
	return c.fetch(ctx, fmt.Sprintf("%s/pokemon/%d", c.baseURL,id), v)
}

func (c *Client) FetchSpecies(ctx context.Context, id int, v any) error {
	return c.fetch(ctx, fmt.Sprintf("%s/pokemon-species/%d", c.baseURL, id), v)
}

func (c *Client) FetchEvolution(ctx context.Context, url string, v any) error {
	return c.fetch(ctx, url, v)
}