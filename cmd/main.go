package main

import (
	"time"

	route "go-backend-clean-architecture/api/route"
	"go-backend-clean-architecture/bootstrap"
	_"go-backend-clean-architecture/mongo"
	"github.com/gin-gonic/gin"
	_"gorm.io/gorm"
)

func main() {

	app := bootstrap.App()

	env := app.Env
	
	defer app.CloseDBConnection()

	timeout := time.Duration(env.ContextTimeout) * time.Second

	gin := gin.Default()

	route.Setup(&app, timeout,  gin)

	gin.Run(env.ServerAddress)
}
