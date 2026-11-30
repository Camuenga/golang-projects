// main.go project main.go
package main

import (
	"github.com/Camuenga/golang-projects/go-serverless-yt/pkg/handlers"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/dynamodb"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbiface"
	"os"
)

const (
	tableName = "LambdaInGoUser"
)

var (
	dynaClient dynamodbiface.DynamoDBAPI
)

func main() {

	region := os.Getenv("AWS_REGION")
	awsSession, err := session.NewSession(&aws.Config{
		Region: aws.String(region),
	})

	if err != nil {
		return
	}

	dynaClient = dynamodb.New(awsSession)
	lambda.Start(handler)

}

func handler(req events.APIGatewayProxyRequest) (*events.APIGatewayProxyResponse, error) {
	switch req.HTTPMethod {
	case "GET":
		return handlres.GetUser(req, tableName, dynaClient)
	case "POST":
		return handlres.CreateUser(req, tableName, dynaClient)
	case "PUT":
		return handlres.UpdateUser(req, tableName, dynaClient)
	case "DELETE":
		return handlres.DeleteUser(req, tableName, dynaClient)
	default:
		return handlres.UnhandledMethod()
	}
}
