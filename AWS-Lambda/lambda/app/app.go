package app

import (
	"github.com/goschool/aws_go/lambda/api"
	"github.com/goschool/aws_go/lambda/database"
)

type App struct {
	Handler api.ApiHandler
}

// placeholder
// you will be changing this!
func NewApp() App {

	dbClient := database.NewDynamoDB()
	apiHandler := api.NewApiHandler(dbClient)
	return App{
		Handler: apiHandler,
	}
}
