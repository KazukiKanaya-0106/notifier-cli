package notifier

type SendTarget string

const (
	TargetSlack SendTarget = "slack"
	TargetTeams SendTarget = "teams"
	TargetLine  SendTarget = "line"
)

type Payload struct {
	JobID     string
	ExitCode  int
	Host      string
	Note      string
	AtRFC3339 string
}
