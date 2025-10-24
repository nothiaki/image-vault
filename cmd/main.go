package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/ses"
  sesTypes "github.com/aws/aws-sdk-go-v2/service/ses/types"
	"github.com/nothiaki/image-vault/internal/infra"

)

func main() {
	ctx := context.Background()

	storage, err := infra.NewS3Storage(ctx)
	if err != nil {
		log.Fatalf("Error when create s3 client instance: %v", err)
	}

	email, err := infra.NewSesClient(ctx)
	if err != nil {
		log.Fatalf("Error when create ses client instance: %v", err)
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

	mux := http.NewServeMux()

	mux.HandleFunc("POST /upload", func(w http.ResponseWriter, r *http.Request) {
    file, header, err := r.FormFile("file")
    if err != nil {
      http.Error(w, "failed to get file from form: " + err.Error(), http.StatusBadRequest)
      return
    }
    defer file.Close()

		key := GenKey()

		if err = storage.UploadFile(ctx, "images", key, file, header.Header.Get("Content-Type")); err != nil {
      http.Error(w, "failed to upload file" + err.Error(), http.StatusBadRequest)
      return
		}

		url := fmt.Sprintf("http://localhost:4566/images/%s", key)

		input := &ses.SendEmailInput{
				Destination: &sesTypes.Destination{
						ToAddresses: []string{"to@example.com"},
				},
				Message: &sesTypes.Message{
						Body: &sesTypes.Body{
								Text: &sesTypes.Content{
										Data: aws.String(url),
								},
						},
						Subject: &sesTypes.Content{
								Data: aws.String("NO-REPLY"),
						},
				},
				Source: aws.String("ses@example.com"),
		}
		_, err = email.SendEmail(ctx, input)
		if err != nil {
     	http.Error(w, "failed to send email" + err.Error(), http.StatusBadRequest)
      return
		}

		w.WriteHeader(http.StatusCreated)

		if err := json.NewEncoder(w).Encode(url); err != nil {
      http.Error(w, "failed to send response" + err.Error(), http.StatusBadRequest)
      return
		}
	})

	mux.HandleFunc("GET /images", func(w http.ResponseWriter, r *http.Request) {
		objs, err := storage.S3Client.ListObjectsV2(
			ctx,
			&s3.ListObjectsV2Input{
				Bucket: aws.String("images"),
			},
		)
		if err != nil {
      http.Error(w, "failed to get images" + err.Error(), http.StatusBadRequest)
      return
		}

		urls := []string{}

		for _, e := range objs.Contents {
			url := fmt.Sprintf("http://localhost:4566/images/%s", *e.Key)
			urls = append(urls, url)
		}

		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(urls); err != nil {
      http.Error(w, "failed to send response" + err.Error(), http.StatusBadRequest)
      return
		}
	})

	if err := http.ListenAndServe(":8080", enableCORS(mux)); err != nil {
		log.Fatalf("Error when create erving http server: %v", err)
	}
}

func GenKey() string {
	n := 9
	b := make([]byte, n)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)[:n]
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
