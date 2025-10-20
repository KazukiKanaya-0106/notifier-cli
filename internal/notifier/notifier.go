package notifier

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/kanaya/notifyctl/internal/driver"
	"github.com/kanaya/notifyctl/internal/driver/slack"
	"github.com/kanaya/notifyctl/internal/driver/teams"
)

type Config struct {
	Target       SendTarget
	SlackWebhook string
	TeamsWebhook string
	Timeout      time.Duration
	Retries      int
	Backoff      time.Duration
	HTTPClient   *http.Client
}

type Notifier struct {
	cfg    Config
	create func() (driver.Driver, error)
}

func New(cfg Config) (*Notifier, error) {
	n := &Notifier{cfg: cfg}
	n.create = func() (driver.Driver, error) {
		switch cfg.Target {
		case TargetSlack:
			return slack.New(cfg.SlackWebhook, cfg.HTTPClient)
		case TargetTeams:
			return teams.New(cfg.TeamsWebhook, cfg.HTTPClient)
		default:
			return nil, fmt.Errorf("unsupported target: %s", cfg.Target)
		}
	}
	_, err := n.create()
	return n, err
}

func (n *Notifier) Send(ctx context.Context, p Payload) error {
	mark := "✅"
	status := "Success"
	if p.ExitCode != 0 {
		mark = "❌"
		status = "Failed"
	}
	title := fmt.Sprintf("*%s Job %s — %s*", mark, p.JobID, status)
	text := fmt.Sprintf("Exit Code: %d\nHost: %s\nTime: %s", p.ExitCode, p.Host, p.AtRFC3339)
	if p.Note != "" {
		text += fmt.Sprintf("\nNote: %s", p.Note)
	}

	drv, err := n.create()
	if err != nil {
		return err
	}

	msg := driver.Message{
		Title: title,
		Text:  text,
	}

	bo := n.cfg.Backoff
	if bo <= 0 {
		bo = time.Second
	}

	retries := n.cfg.Retries
	for attempt := 0; attempt <= retries; attempt++ {
		cctx, cancel := context.WithTimeout(ctx, n.cfg.Timeout)
		err = drv.Send(cctx, msg)
		cancel()
		if err == nil {
			return nil
		}
		if attempt < retries {
			time.Sleep(bo)
			bo *= 2
		}
	}
	return fmt.Errorf("send failed after %d retries: %w", retries, err)
}
