package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/kanaya/notifyctl/internal/driver"
)

type slackDriver struct {
	webhook string
	client  *http.Client
}

func New(webhook string, client *http.Client) (driver.Driver, error) {
	if webhook == "" {
		return nil, fmt.Errorf("webhook URL cannot be empty")
	}
	return &slackDriver{
		webhook: webhook,
		client:  client,
	}, nil
}

func (d *slackDriver) Send(ctx context.Context, msg driver.Message) error {
	body := map[string]string{
		"text": msg.Title + "\n" + msg.Text,
	}
	b, _ := json.Marshal(body)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, d.webhook, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp, err := d.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("slack http %d", resp.StatusCode)
	}
	return nil
}
