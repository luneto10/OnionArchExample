package database

import (
	"OnionArch/internal/infrastructure/database/csv"

	"github.com/google/wire"
)

// PersistenceSet bundles all repository creators
var PersistenceSet = wire.NewSet(
	csv.NewTaskRepository,
)
