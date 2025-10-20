APP=notifyctl

.PHONY: build
build:
	go build -ldflags "-s -w" -o bin/$(APP) ./cmd/notifyctl

.PHONY: run-slack
run-slack:
	SLACK_WEBHOOK=$$SLACK_WEBHOOK ./bin/$(APP) --dest slack --job exp-42 --code 0

.PHONY: run-teams
run-teams:
	TEAMS_WEBHOOK=$$TEAMS_WEBHOOK ./bin/$(APP) --dest teams --job exp-42 --code 0