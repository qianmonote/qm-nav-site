package lambda

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
)

var client *lambda.Client

func init() {
	region := os.Getenv("AWS_REGION")
	if region == "" {
		region = "us-east-1"
	}
	cfg, err := config.LoadDefaultConfig(context.Background(), config.WithRegion(region))
	if err != nil {
		return
	}
	client = lambda.NewFromConfig(cfg)
}

// Invoke calls the Lambda function at arn and unmarshals the response payload into dst.
func Invoke(ctx context.Context, arn string, payload any, dst any) error {
	if client == nil {
		return fmt.Errorf("lambda client not initialized")
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	out, err := client.Invoke(ctx, &lambda.InvokeInput{
		FunctionName: aws.String(arn),
		Payload:      body,
	})
	if err != nil {
		return fmt.Errorf("invoke lambda: %w", err)
	}
	if out.FunctionError != nil {
		return fmt.Errorf("lambda function error: %s", *out.FunctionError)
	}
	return json.Unmarshal(out.Payload, dst)
}
