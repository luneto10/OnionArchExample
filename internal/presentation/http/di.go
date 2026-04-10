package http

import "github.com/google/wire"

var HandlerSet = wire.NewSet(
	NewTaskHandler,
)
