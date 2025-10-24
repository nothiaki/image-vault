package main

import (
	"context"
	"log"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/nothiaki/image-vault/internal/infra"
)

func main() {
	ctx := context.Background()

	storage, err := infra.NewS3Storage(ctx)
	if err != nil {
		log.Fatalf("Error when create s3 client instance: %v", err)
	}

	_, err = storage.S3Client.CreateBucket(
		ctx,
		&s3.CreateBucketInput{
			Bucket: aws.String("images"),
		},
	)
	if err != nil {
		log.Fatalf("Error when create s3 bucket instance: %v", err)
	}

	http.HandleFunc("POST /upload", func(w http.ResponseWriter, r *http.Request) {
    file, _, err := r.FormFile("file")
    if err != nil {
      http.Error(w, "failed to get file from form: " + err.Error(), http.StatusBadRequest)
      return
    }
    defer file.Close()

		if err = storage.UploadFile(ctx, "images", "abc", file); err != nil {
      http.Error(w, "failed to upload file" + err.Error(), http.StatusBadRequest)
      return
		}
		// send email
	})

	// http.HandleFunc("/images", func(w http.ResponseWriter, r *http.Request) {
	// })

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Error when create erving http server: %v", err)
	}
}


