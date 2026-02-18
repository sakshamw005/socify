package transport

import (
	"fmt"
	"net/http"
	"time"

	"github.com/sakshamw005/socify-forwarder/internal/logger"
)

type Client struct {
	baseURL string
	apiKey  string
	log     *logger.Logger
	client  *http.Client
}

func NewClient(url string, apiKey string, log *logger.Logger) *Client {
	return &Client{
		baseURL: url,
		apiKey:  apiKey,
		log:     log,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// Simple health ping (placeholder)
func (c *Client) Ping(agentID string) error {
	req, err := http.NewRequest("GET", c.baseURL+"/health", nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("X-Agent-ID", agentID)

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("server returned %d", resp.StatusCode)
	}

	c.log.Info("Ping successful to master")

	return nil
}
