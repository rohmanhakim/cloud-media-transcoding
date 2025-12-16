package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type nonSeekableReader struct {
	r io.Reader
}

func (r nonSeekableReader) Read(p []byte) (n int, err error) {
	return r.r.Read(p)
}

func main() {
	ctx := context.Background()

	awsAccessKeyID := os.Getenv("RUSTFS_ACCESS_KEY")
	awsSecretAccessKey := os.Getenv("RUSTFS_SECRET_KEY")
	bucket := "uploads"
	key := "test1.mkv"
	transcodedBucket := "transcoded"
	transcodedKey := "test1-transcoded.mkv"

	fmt.Println("aws access key id: ", awsAccessKeyID)
	fmt.Println("aws secret access key: ", awsSecretAccessKey)

	client, err := InitClient(ctx, awsAccessKeyID, awsSecretAccessKey)
	if err != nil {
		log.Fatal(err)
	}

	inputFileReader, err := StreamDownload(ctx, client, bucket, key)
	if err != nil {
		log.Fatal(err)
	}
	defer inputFileReader.Close()

	err = Transcode(ctx, inputFileReader, client, transcodedBucket, transcodedKey)
	if err != nil {
		log.Fatal(err)
	}

}

func InitClient(ctx context.Context, awsAccessKeyID, awsSecretAccessKey string) (*s3.Client, error) {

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
		config.WithRequestChecksumCalculation(aws.RequestChecksumCalculationUnset),
		config.WithResponseChecksumValidation(aws.ResponseChecksumValidationUnset),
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
	return client, nil
}

func StreamDownload(ctx context.Context, client *s3.Client, bucket string, key string) (io.ReadCloser, error) {
	// ---------- STREAMING GET ----------
	getOut, err := client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		log.Fatal("GET failed:", err)
		return nil, err
	}
	return getOut.Body, nil
}

func StreamUpload(ctx context.Context, client *s3.Client, bucket string, key string, body io.Reader) error {
	fmt.Printf("uploads to bucket: %s with key %s", bucket, key)

	uploader := manager.NewUploader(client)

	_, err := uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Body:   nonSeekableReader{r: body},
	})
	if err != nil {
		fmt.Printf("PUT failed: %s", err)
		return err
	}

	fmt.Println("PUT OK")
	return nil
}

func Transcode(ctx context.Context, input io.Reader, client *s3.Client, bucket string, transcodedKey string) error {

	cctx, cancel := context.WithCancel(ctx)
	defer cancel()

	ffmpegCmd := exec.CommandContext(cctx, "ffmpeg", "-f", "matroska", "-i", "pipe:0", "-c", "copy", "-f", "matroska", "pipe:1")
	ffmpegCmd.Stderr = os.Stderr

	stdin, err := ffmpegCmd.StdinPipe()
	if err != nil {
		log.Fatal(err)
		return err
	}
	stdout, err := ffmpegCmd.StdoutPipe()
	if err != nil {
		log.Fatal(err)
		return err
	}

	if err := ffmpegCmd.Start(); err != nil {
		log.Fatal(err)
		return err
	}

	go func() {
		written, err := io.Copy(stdin, input)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("written in bytes: %d", written)
		stdin.Close()
	}()

	err = StreamUpload(ctx, client, bucket, transcodedKey, stdout)
	if err != nil {
		log.Fatal(err)
		return err
	}

	if err := ffmpegCmd.Wait(); err != nil {
		log.Fatal(err)
		return err
	}

	return nil
}
