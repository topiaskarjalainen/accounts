package main

import (
	app "accounts/app"
	"accounts/models"
	"accounts/services"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func getAppDbConfig() *gorm.Config {
	return &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	}
}

func main() {
	db, err := gorm.Open(sqlite.Open("test.db"), getAppDbConfig())
	if err != nil {
		panic("failed to connect database")
	}
	// ctx := context.Background()
	models.Migrate(db)

	appCache := &services.AppCache{}
	appCache.Update(db)
	serv := services.Services{
		DB:    db,
		Cache: appCache,
	}
	a := app.NewApp(serv)
	a.Run()
}
