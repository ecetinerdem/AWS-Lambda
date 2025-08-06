package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/goschool/aws_go/lambda/database"
	"github.com/goschool/aws_go/lambda/types"
)

type ApiHandler struct {
	DbStore database.DynamoDBClient
}

func NewApiHandler(db database.DynamoDBClient) ApiHandler {
	return ApiHandler{
		DbStore: db,
	}
}

// placeholder
// you will be writing and modifying the code!
func (api *ApiHandler) RegisterUser(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	var registerUser types.RegisterUser

	err := json.Unmarshal([]byte(request.Body), &registerUser)

	if err != nil {
		return events.APIGatewayProxyResponse{
			Body:       "Invalid request",
			StatusCode: http.StatusBadRequest,
		}, err
	}

	if registerUser.Username == "" || registerUser.Password == "" {
		return events.APIGatewayProxyResponse{
			Body:       "Invalid request",
			StatusCode: http.StatusBadRequest,
		}, fmt.Errorf("register user fields cannot be empty")
	}

	userExist, err := api.DbStore.DoesUserExist(registerUser.Username)
	if err != nil {
		return events.APIGatewayProxyResponse{
			Body:       "Internal server error",
			StatusCode: http.StatusInternalServerError,
		}, err
	}

	if userExist {
		return events.APIGatewayProxyResponse{
			Body:       "User already exist",
			StatusCode: http.StatusConflict,
		}, fmt.Errorf("user already exist")
	}

	newUser, err := types.NewUser(registerUser)

	if err != nil {
		return events.APIGatewayProxyResponse{
			Body:       "Internal server error",
			StatusCode: http.StatusInternalServerError,
		}, fmt.Errorf("bcrypt generatepassword error: %w", err)
	}

	err = api.DbStore.InsertUser(newUser)
	if err != nil {
		return events.APIGatewayProxyResponse{
			Body:       "Invalid server error",
			StatusCode: http.StatusInternalServerError,
		}, fmt.Errorf("error inserting user %w", err)
	}

	return events.APIGatewayProxyResponse{
		Body:       "Success",
		StatusCode: http.StatusOK,
	}, nil
}

func (api *ApiHandler) LoginUser(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	type LoginParams struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	var loginRequest LoginParams

	err := json.Unmarshal([]byte(request.Body), &loginRequest)

	if err != nil {
		return events.APIGatewayProxyResponse{
			Body:       "Invalid request",
			StatusCode: http.StatusBadRequest,
		}, err
	}

	user, err := api.DbStore.GetUser(loginRequest.Username)

	if err != nil {
		return events.APIGatewayProxyResponse{
			Body:       "Internal server error",
			StatusCode: http.StatusInternalServerError,
		}, fmt.Errorf("GetUser error %w", err)
	}

	if !types.ValidatePassword(user.PasswordHash, loginRequest.Password) {
		return events.APIGatewayProxyResponse{
			Body:       "Internal login credentials",
			StatusCode: http.StatusUnauthorized,
		}, nil
	}
	accessToken := types.CreateToken(user)

	successMsg := fmt.Sprintf(`{"access_token" : %s}`, accessToken)

	return events.APIGatewayProxyResponse{
		Body:       successMsg,
		StatusCode: http.StatusOK,
	}, nil
}
