package route

import (
	"time"

	"go-backend-clean-architecture/api/middleware"
	"go-backend-clean-architecture/bootstrap"
	_"go-backend-clean-architecture/mongo"
	"github.com/gin-gonic/gin"
	_"gorm.io/gorm"
)

func Setup(app *bootstrap.Application, timeout time.Duration, gin *gin.Engine) {
	publicRouter := gin.Group("")
	// All Public APIs
	NewSignupRouter(app, timeout, publicRouter)
	NewLoginRouter(app, timeout, publicRouter)
	NewRefreshTokenRouter(app, timeout, publicRouter)

	protectedRouter := gin.Group("")
	// Middleware to verify AccessToken
	protectedRouter.Use(middleware.JwtAuthMiddleware(app.Env.AccessTokenSecret))
	// All Private APIs
	NewProfileRouter(app, timeout, protectedRouter)
	NewTaskRouter(app, timeout, protectedRouter)
}