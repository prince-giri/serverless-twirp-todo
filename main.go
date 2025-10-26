package main

import (
	"log"
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"

	"github.com/prince-giri/serverless-twirp-todo/internal/service"
	todo "github.com/prince-giri/serverless-twirp-todo/proto_generated"
)

func runHTTP() {
	todoSvc := &service.TodoService{}
	twirpHandler := todo.NewTodoServiceServer(todoSvc, nil)

	addr := ":8080"
	log.Printf("Starting TodoService server on %s...", addr)
	if err := http.ListenAndServe(addr, twirpHandler); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func main() {
	// If running inside Lambda (AWS sets AWS_LAMBDA_FUNCTION_NAME), start Lambda handler.
	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != "" {
		todoSvc := &service.TodoService{}
		twirpHandler := todo.NewTodoServiceServer(todoSvc, nil)

		adapter := httpadapter.New(twirpHandler)
		lambda.Start(adapter.ProxyWithContext)
		return
	}

	// local http mode
	runHTTP()
}
