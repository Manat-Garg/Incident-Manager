package workers

import "context"

type Worker interface {
	Name() string
	Start(ctx context.Context)
}
