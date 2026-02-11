package nats

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"tallybird/internal/models"
)

type Client struct {
	nc      *nats.Conn
	timeout time.Duration
}

func NewClient(natsURL string) (*Client, error) {
	nc, err := nats.Connect(natsURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	return &Client{
		nc:      nc,
		timeout: 10 * time.Second,
	}, nil
}

func (c *Client) Close() {
	c.nc.Close()
}

func (c *Client) Add(req models.AddRequest) (*models.Tally, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	msg, err := c.nc.Request("tallybird.add", data, c.timeout)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	var result models.Tally
	if err := c.unmarshalResponse(msg.Data, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *Client) List(req models.ListRequest) ([]models.Tally, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	msg, err := c.nc.Request("tallybird.list", data, c.timeout)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	var result []models.Tally
	if err := c.unmarshalResponse(msg.Data, &result); err != nil {
		return nil, err
	}

	return result, nil
}

func (c *Client) Show(req models.ShowRequest) ([]models.Tally, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	msg, err := c.nc.Request("tallybird.show", data, c.timeout)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	var result []models.Tally
	if err := c.unmarshalResponse(msg.Data, &result); err != nil {
		return nil, err
	}

	return result, nil
}

func (c *Client) View(req models.ViewRequest) (*models.ViewResponse, error) {
	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	msg, err := c.nc.Request("tallybird.view", data, c.timeout)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	var result models.ViewResponse
	if err := c.unmarshalResponse(msg.Data, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (c *Client) unmarshalResponse(data []byte, v interface{}) error {
	var errorResp map[string]string
	if err := json.Unmarshal(data, &errorResp); err == nil {
		if errMsg, ok := errorResp["error"]; ok {
			return fmt.Errorf("server error: %s", errMsg)
		}
	}

	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return nil
}
