package driver

import "context"

type Message struct {
	Title string
	Text  string
}

type Driver interface {
	Send(ctx context.Context, msg Message) error
}
