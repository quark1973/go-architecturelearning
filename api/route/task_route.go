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

func NewTaskRouter(app *bootstrap.Application, timeout time.Duration, group *gin.RouterGroup) {
	var tr domain.TaskRepository
	switch app.Env.DBType {
	case "mysql":
		tr = repository.NewGormTaskRepository(app.DB.(*gorm.DB))
	case "mongo", "mongodb":
		client := app.DB.(mongo.Client)
		db := client.Database(app.Env.DBName)
		tr = repository.NewTaskRepository(db, domain.CollectionTask)
	}
	tc := &controller.TaskController{
		TaskUsecase: usecase.NewTaskUsecase(tr, timeout),
	}
	group.GET("/task", tc.Fetch)
	group.POST("/task", tc.Create)
}
