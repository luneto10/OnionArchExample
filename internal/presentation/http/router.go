package http

import (
	_ "OnionArch/docs"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type RouterDependencies struct {
	TaskHandler *TaskHandler
}

func NewRouter(deps RouterDependencies) *gin.Engine {
	r := gin.Default()
	r.Use(cors.Default())

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")
	{
		deps.TaskHandler.RegisterRoutes(v1)
	}

	return r
}
