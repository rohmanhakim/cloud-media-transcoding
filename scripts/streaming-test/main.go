package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func main() {
	ctx := context.Background()

	awsAccessKeyID := os.Getenv("RUSTFS_ACCESS_KEY")
	awsSecretAccessKey := os.Getenv("RUSTFS_SECRET_KEY")
	fmt.Println("aws access key id: ", awsAccessKeyID)
	fmt.Println("aws secret access key: ", awsSecretAccessKey)

	cfg, err := config.LoadDefaultConfig(
		ctx,
		config.WithRegion(os.Getenv("AWS_DEFAULT_REGION")),
		config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(
				awsAccessKeyID,
				awsSecretAccessKey,
				"",
			),
		),
	)
	if err != nil {
		log.Fatal(err)
	}
	objectStorageEndpoint := os.Getenv("RUSTFS_ENDPOINT")
	fmt.Println("object storage endpoint: ", objectStorageEndpoint)
	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(objectStorageEndpoint)
		o.UsePathStyle = true // REQUIRED for RustFS
	})

	// ---------- STREAMING PUT ----------
	putBody := strings.NewReader("hello streaming object storage\n")
	uploadsBucket := os.Getenv("MEDIA_UPLOADS_BUCKET")
	fmt.Println("uploads bucket: ", uploadsBucket)
	_, err = client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(uploadsBucket),
		Key:    aws.String("streaming-test.txt"),
		Body:   putBody, // io.Reader — streaming
	})
	if err != nil {
		log.Fatal("PUT failed:", err)
	}

	fmt.Println("PUT OK")

	// ---------- STREAMING GET ----------
	getOut, err := client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(os.Getenv("MEDIA_UPLOADS_BUCKET")),
		Key:    aws.String("streaming-test.txt"),
	})
	if err != nil {
		log.Fatal("GET failed:", err)
	}
	defer getOut.Body.Close()

	_, err = io.Copy(os.Stdout, getOut.Body) // streaming read
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nGET OK")
}
