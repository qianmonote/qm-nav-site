package cloudmap

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/servicediscovery"
)

var client *servicediscovery.Client

func init() {
	region := os.Getenv("AWS_REGION")
	if region == "" {
		region = "us-east-1"
	}
	cfg, err := config.LoadDefaultConfig(context.Background(), config.WithRegion(region))
	if err != nil {
		return
	}
	client = servicediscovery.NewFromConfig(cfg)
}

// DiscoverLambdaARN finds the LAMBDA_ARN attribute for the named service in the given namespace.
func DiscoverLambdaARN(ctx context.Context, namespaceName, serviceName string) (string, error) {
	if client == nil {
		return "", fmt.Errorf("cloudmap client not initialized")
	}
	out, err := client.DiscoverInstances(ctx, &servicediscovery.DiscoverInstancesInput{
		NamespaceName: aws.String(namespaceName),
		ServiceName:   aws.String(serviceName),
		MaxResults:    aws.Int32(1),
		HealthStatus:  "HEALTHY",
	})
	if err != nil {
		return "", fmt.Errorf("discover instances: %w", err)
	}
	if len(out.Instances) == 0 {
		return "", fmt.Errorf("no instances found for %s/%s", namespaceName, serviceName)
	}
	arn, ok := out.Instances[0].Attributes["LAMBDA_ARN"]
	if !ok {
		return "", fmt.Errorf("LAMBDA_ARN attribute missing on instance")
	}
	return arn, nil
}
