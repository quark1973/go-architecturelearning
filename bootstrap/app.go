package bootstrap

import (
	"go-backend-clean-architecture/mongo"
	"log"

	"gorm.io/gorm"
)
type Application struct {
	Env   *Env
	// Mongo mongo.Client
	// MySQL   *gorm.DB
	DB	interface{}
}

func App() Application {
	app := &Application{}
	app.Env = NewEnv()

	switch app.Env.DBType {
	case "mysql":
		app.DB = NewMySQLDatabase(app.Env)
	case "mongo", "mongodb":
		app.DB = NewMongoDatabase(app.Env)
	default:
		log.Fatal("Unknown DB_TYPE:", app.Env.DBType)
	}

	return *app
}

func (app *Application) CloseDBConnection() {
	switch app.Env.DBType {
	case "mysql":
		CloseMysqlConnection(app.DB.(*gorm.DB))
	case "mongo", "mongodb":
		CloseMongoDBConnection(app.DB.(mongo.Client))
	}
}
