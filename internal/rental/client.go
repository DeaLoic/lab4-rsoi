package rental

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// Client fetches related entities through the gateway.
type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{baseURL: baseURL, http: &http.Client{}}
}

// Car returns car info or nil if the gateway answered 404.
func (c *Client) Car(ctx context.Context, carUID string) (*CarInfo, error) {
	var car CarInfo
	if err := c.getJSON(ctx, fmt.Sprintf("%s/api/v1/cars/%s", c.baseURL, carUID), &car); err != nil {
		return nil, err
	}
	return &car, nil
}

// Payment returns payment info or nil if the gateway answered 404.
func (c *Client) Payment(ctx context.Context, paymentUID string) (*PaymentInfo, error) {
	var p PaymentInfo
	if err := c.getJSON(ctx, fmt.Sprintf("%s/api/v1/payment/%s", c.baseURL, paymentUID), &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// Cancel cancels a payment through the gateway.
func (c *Client) Cancel(ctx context.Context, paymentUID string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete,
		fmt.Sprintf("%s/api/v1/payment/%s", c.baseURL, paymentUID), nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("gateway %s: status %d", c.baseURL, resp.StatusCode)
	}
	return nil
}

func (c *Client) getJSON(ctx context.Context, url string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("gateway %s: status %d", url, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(dst)
}
