package handlers

import (
	"github.com/Camuenga/golang-projects/go-serverless-yt/pkg/user"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go/service/dynamodb/dynamodbiface"
	"github.com/aws/aws-skd-go/aws"
	"net/http"
)

const (
	ErrorMethodNotAllowed = "method not allowed"
)

type ErrorBody struct {
	ErrorMsg *string `json:"error,omitempty"`
}

func GetUser(req *events.APIGatewayProxyRequest, tableName string, dynaClient dynamodbiface.DynamoDBAPI) (*events.APIGatewayProxyResponse, error){

	email := req.QueryStringParamters["email"]
	if len(email) > 0{
		result, err := user.FetchUser(email,tableName,dynaClient)
		if err != nil{
			return apiResponse(http.StatusBadRequest, 
					ErrorBody{aws.String(err.Error())},
			)
		}
		return apiResponse(http.StatusOk,result)
	}

	result, err := user.FetchUsers(tablename,dynaClient)
	if err != nil{
		return apiResponse(http.StatusBadRequest, 
			ErrorBody{aws.String(err.Error()),
		},)
	}

	return apiResponse(http.StatusOk,result)

}

func CreateUser(req *events.APIGatewayProxyRequest, tableName string, dynaClient dynamodbiface.DynamoDBAPI)(*events.APIGatewayProxyResponse,error) 
{

}

func UpdateUser(req *events.APIGatewayProxyRequest, tableName string, dynaClient dynamodbiface.DynamoDBAPI) (*events.APIGatewayProxyResponse,error) {

}

func DeleteUser(req *events.APIGatewayProxyRequest, tableName string, dynaClient dynamodbiface.DynamoDBAPI) (*events.APIGatewayProxyResponse,error) {

}

func UnhanledMethod() (*events.APIGatewayProxyResponse, error) {
	return apiResponse(http.StatusMethodNotAllowed, ErrorMethodNotAllowed)
}
