package route

import (
	"time"

	"go-backend-clean-architecture/api/controller"
	"go-backend-clean-architecture/bootstrap"
	"go-backend-clean-architecture/domain"
	"go-backend-clean-architecture/mongo"
	"go-backend-clean-architecture/repository"
	"go-backend-clean-architecture/usecase"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func NewSignupRouter(app *bootstrap.Application, timeout time.Duration, group *gin.RouterGroup) {
	var ur domain.UserRepository
	switch app.Env.DBType {
	case "mysql":
		ur = repository.NewGormUserRepository(app.DB.(*gorm.DB))
	case "mongo", "mongodb":
		client := app.DB.(mongo.Client)
		db := client.Database(app.Env.DBName)
		ur = repository.NewUserRepository(db, domain.CollectionUser)
	}
	sc := &controller.SignupController{
		SignupUsecase: usecase.NewSignupUsecase(ur, timeout),
		Env:           app.Env,
	}
	group.POST("/signup", sc.Signup)
}
