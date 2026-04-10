//go:build wireinject
// +build wireinject

package di

import (
	"OnionArch/internal/application"
	"OnionArch/internal/infrastructure/config"
	"OnionArch/internal/infrastructure/database"
	"OnionArch/internal/presentation/http"

	"github.com/gin-gonic/gin"
	"github.com/google/wire"
)

func InitializeTaskApi(cfg *config.AppConfig) (*gin.Engine, error) {
	wire.Build(
		//If we need the db, we can use only this
		//wire.FieldsOf(new(*config.AppConfig), "Database"),
		wire.FieldsOf(new(*config.AppConfig), "CsvPath"),
		database.PersistenceSet,
		application.ServiceSet,
		http.HandlerSet,
		wire.Struct(new(http.RouterDependencies), "*"),
		http.NewRouter,
	)
	return &gin.Engine{}, nil
}
