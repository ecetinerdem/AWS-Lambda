package main

import (
	"fmt"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/goschool/aws_go/lambda/app"
	"github.com/goschool/aws_go/lambda/middleware"
)

type Event struct {
	Username string
}

const invalidRequest = "invalid request"

func EventHandler(event Event) (string, error) {
	if event.Username == "" {
		return invalidRequest, fmt.Errorf("username cannot be empty")
	}
	return fmt.Sprintf("Hello %s", event.Username), nil
}

func ProtectedHandler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return events.APIGatewayProxyResponse{
		Body:       "This is a protected route",
		StatusCode: http.StatusOK,
	}, nil
}

func main() {
	lambdaApp := app.NewApp()
	lambda.Start(func(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
		switch request.Path {
		case "/register":
			return lambdaApp.Handler.RegisterUser(request)
		case "/login":
			return lambdaApp.Handler.LoginUser(request)
		case "/protected":
			return middleware.ValidateJWTMiddleware(ProtectedHandler)(request)
		default:
			return events.APIGatewayProxyResponse{
				Body:       "Not Found",
				StatusCode: http.StatusNotFound,
			}, nil
		}
	})

}
