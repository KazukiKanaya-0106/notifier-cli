package teams

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/kanaya/notifyctl/internal/driver"
)

type teamsDriver struct {
	webhook string
	client  *http.Client
	color   string
}

func New(webhook string, client *http.Client) (driver.Driver, error) {
	if webhook == "" {
		return nil, fmt.Errorf("teams webhook empty")
	}
	return &teamsDriver{webhook: webhook, client: client}, nil
}

func (d *teamsDriver) Send(ctx context.Context, msg driver.Message) error {
	card := map[string]any{
		"@type":      "MessageCard",
		"@context":   "http://schema.org/extensions",
		"summary":    "event notification",
		"themeColor": d.color,
		"title":      msg.Title,
		"text":       msg.Text,
	}

	b, _ := json.Marshal(card)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, d.webhook, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp, err := d.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("teams http %d", resp.StatusCode)
	}
	return nil
}
