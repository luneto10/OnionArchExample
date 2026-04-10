package application

import "github.com/google/wire"

// ServiceSet bundles all services
var ServiceSet = wire.NewSet(
	NewTaskService,
)
