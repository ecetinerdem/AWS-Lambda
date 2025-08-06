package database

import (
	"fmt"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbattribute"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbiface"
	"github.com/goschool/aws_go/lambda/types"
)

const (
	TABLE_NAME = "userTable"
)

type DynamoDBClient struct {
	DatabaseStore dynamodbiface.DynamoDBAPI
}

func NewDynamoDB() DynamoDBClient {
	newSession := session.Must(session.NewSession())
	db := dynamodb.New(newSession)

	return DynamoDBClient{
		DatabaseStore: db,
	}
}

// just the function signature
// you will be changing and writing the content!
func (u *DynamoDBClient) DoesUserExist(username string) (bool, error) {
	result, err := u.DatabaseStore.GetItem(&dynamodb.GetItemInput{
		TableName: aws.String((TABLE_NAME)),
		Key: map[string]*dynamodb.AttributeValue{
			"username": {
				S: aws.String(username),
			},
		},
	})

	if err != nil {
		return true, err
	}

	if result.Item == nil {
		return false, nil
	}

	return true, nil
}

func (u *DynamoDBClient) InsertUser(user types.User) error {
	item := &dynamodb.PutItemInput{
		TableName: aws.String(TABLE_NAME),
		Item: map[string]*dynamodb.AttributeValue{
			"username": {
				S: aws.String(user.Username),
			},
			"password": {
				S: aws.String(user.PasswordHash),
			},
		},
	}

	_, err := u.DatabaseStore.PutItem(item)
	if err != nil {
		return err
	}

	return nil
}

func (u *DynamoDBClient) GetUser(username string) (types.User, error) {
	var user types.User

	result, err := u.DatabaseStore.GetItem(&dynamodb.GetItemInput{
		TableName: aws.String(TABLE_NAME),
		Key: map[string]*dynamodb.AttributeValue{
			"username": {
				S: aws.String(username),
			},
		},
	})

	if err != nil {
		return user, err
	}

	if result.Item == nil {
		return user, fmt.Errorf("user not found")
	}

	err = dynamodbattribute.UnmarshalMap(result.Item, &user)

	if err != nil {
		return user, err
	}

	return user, nil
}
