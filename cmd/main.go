package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
)

func main() {
	ctx := context.Background()

	sdkConfig, err := config.LoadDefaultConfig(
		ctx,
		config.WithRegion("us-east-1"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("test", "test", "")),
	)
	if err != nil {
		fmt.Println("Couldn't load default configuration. Have you set up your AWS account?")
		fmt.Println(err)
		return
	}

	s3Client := s3.NewFromConfig(sdkConfig, func(o *s3.Options) {
		o.BaseEndpoint = aws.String("http://localhost:4566/")
	})

	count := 10
	fmt.Printf("Let's list up to %v buckets for your account.\n", count)

	result, err := s3Client.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		var ae smithy.APIError
		if errors.As(err, &ae) && ae.ErrorCode() == "AccessDenied" {
			fmt.Println("You don't have permission to list buckets for this account.")
		} else {
			fmt.Printf("Couldn't list buckets for your account. Here's why: %v\n", err)
		}
		return
	}
	if len(result.Buckets) == 0 {
		fmt.Println("You don't have any buckets!")
	} else {
		if count > len(result.Buckets) {
			count = len(result.Buckets)
		}
		for _, bucket := range result.Buckets[:count] {
			fmt.Printf("\t%v\n", *bucket.Name)
		}
	}
}




//
// import (
// 	"bytes"
// 	"context"
// 	"errors"
// 	"fmt"
// 	"io"
// 	"log"
// 	"os"
// 	"time"
//
// 	"github.com/aws/aws-sdk-go-v2/aws"
// 	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
// 	"github.com/aws/aws-sdk-go-v2/service/s3"
// 	"github.com/aws/aws-sdk-go-v2/service/s3/types"
// 	"github.com/aws/smithy-go"
// )
//
// // BucketBasics encapsulates the Amazon Simple Storage Service (Amazon S3) actions
// // used in the examples.
// // It contains S3Client, an Amazon S3 service client that is used to perform bucket
// // and object actions.
// type BucketBasics struct {
// 	S3Client *s3.Client
// }
//
//
//
// // CreateBucket creates a bucket with the specified name in the specified Region.
// func (basics BucketBasics) CreateBucket(ctx context.Context, name string, region string) error {
// 	_, err := basics.S3Client.CreateBucket(ctx, &s3.CreateBucketInput{
// 		Bucket: aws.String(name),
// 		CreateBucketConfiguration: &types.CreateBucketConfiguration{
// 			LocationConstraint: types.BucketLocationConstraint(region),
// 		},
// 	})
// 	if err != nil {
// 		var owned *types.BucketAlreadyOwnedByYou
// 		var exists *types.BucketAlreadyExists
// 		if errors.As(err, &owned) {
// 			log.Printf("You already own bucket %s.\n", name)
// 			err = owned
// 		} else if errors.As(err, &exists) {
// 			log.Printf("Bucket %s already exists.\n", name)
// 			err = exists
// 		}
// 	} else {
// 		err = s3.NewBucketExistsWaiter(basics.S3Client).Wait(
// 			ctx, &s3.HeadBucketInput{Bucket: aws.String(name)}, time.Minute)
// 		if err != nil {
// 			log.Printf("Failed attempt to wait for bucket %s to exist.\n", name)
// 		}
// 	}
// 	return err
// }
