package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"

	"github.com/kanaya/notifyctl/internal/httpx"
	"github.com/kanaya/notifyctl/internal/notifier"
	"github.com/kanaya/notifyctl/internal/util"
)

func main() {
	_ = godotenv.Overload(".env")

	var (
		dest         = flag.String("dest", "slack", "destination: slack|teams")
		job          = flag.String("job", "", "job ID (required)")
		code         = flag.Int("code", 0, "exit code")
		note         = flag.String("note", "", "optional note")
		host         = flag.String("host", "", "override hostname (optional)")
		timeout      = flag.Duration("timeout", 5*time.Second, "timeout per request")
		retries      = flag.Int("retries", 3, "number of retries on failure")
		backoff      = flag.Duration("backoff", time.Second, "initial backoff")
		slackWebhook = flag.String("slack-webhook", "", "slack webhook (fallback: $SLACK_WEBHOOK)")
		teamsWebhook = flag.String("teams-webhook", "", "teams webhook (fallback: $TEAMS_WEBHOOK)")
	)
	flag.Parse()

	if *job == "" {
		die("--job is required")
	}
	if *host == "" {
		if h, err := os.Hostname(); err == nil {
			*host = h
		}
	}

	sw := *slackWebhook
	tw := *teamsWebhook
	if sw == "" {
		sw = util.GetEnvOr("WEBHOOK_SLACK", "")
	}
	if tw == "" {
		tw = util.GetEnvOr("WEBHOOK_TEAMS", "")
	}

	cfg := notifier.Config{
		Target:       notifier.SendTarget(*dest),
		SlackWebhook: sw,
		TeamsWebhook: tw,
		Timeout:      *timeout,
		Retries:      *retries,
		Backoff:      *backoff,
		HTTPClient:   httpx.New(*timeout),
	}
	n, err := notifier.New(cfg)
	if err != nil {
		die(err.Error())
	}

	now := time.Now().Format(time.RFC3339)
	payload := notifier.Payload{
		JobID:     *job,
		ExitCode:  *code,
		Host:      *host,
		Note:      *note,
		AtRFC3339: now,
	}

	if err := n.Send(context.Background(), payload); err != nil {
		die(err.Error())
	}

}

func die(msg string) {
	fmt.Fprintln(os.Stderr, "notifyctl:", msg)
	os.Exit(1)
}
