package infra

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/ses"
)

func NewSesClient(ctx context.Context) (*ses.Client, error) {
	sdkConfig, err := config.LoadDefaultConfig(
		ctx,
		config.WithRegion("us-east-1"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("test", "test", "")),
	)
	if err != nil {
		return nil, err
	}

	sesClient := ses.NewFromConfig(sdkConfig, func(o *ses.Options) {
		o.BaseEndpoint = aws.String("http://localhost:4566/")
	})

	return sesClient, nil
}

