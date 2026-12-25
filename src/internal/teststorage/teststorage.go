// Package teststorage gives integration tests a bucket of their own.
package teststorage

import (
	"cmp"
	"context"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/config"
)

const bucket = "lasintetic-test"

// Config comes from S3_*, with the defaults of .env.example.
func Config() config.S3Config {
	return config.S3Config{
		Endpoint:  cmp.Or(os.Getenv("S3_ENDPOINT"), "http://localhost:8333"),
		Region:    cmp.Or(os.Getenv("S3_REGION"), "us-east-1"),
		Bucket:    bucket,
		AccessKey: cmp.Or(os.Getenv("S3_ACCESS_KEY"), "lasintetic"),
		SecretKey: cmp.Or(os.Getenv("S3_SECRET_KEY"), "lasintetic_dev"),
	}
}

// New empties the bucket and returns a function that lists its files.
func New(t *testing.T) func() []string {
	t.Helper()
	cfg := Config()
	endpoint, err := url.Parse(cfg.Endpoint)
	if err != nil {
		t.Fatal(err)
	}
	client, err := minio.New(endpoint.Host, &minio.Options{
		Creds:      credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure:     endpoint.Scheme == "https",
		Region:     cfg.Region,
		MaxRetries: 2,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	exists, err := client.BucketExists(ctx, bucket)
	if err == nil && !exists {
		err = client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{Region: cfg.Region})
	}
	if err != nil {
		t.Fatalf("%v\nStart it with `docker compose up -d --wait storage`.", err)
	}

	list := func() []string {
		t.Helper()
		names := []string{}
		for object := range client.ListObjects(context.Background(), bucket, minio.ListObjectsOptions{Recursive: true}) {
			if object.Err != nil {
				t.Fatal(object.Err)
			}
			names = append(names, object.Key)
		}
		return names
	}
	empty := func() {
		for _, name := range list() {
			if err := client.RemoveObject(context.Background(), bucket, name, minio.RemoveObjectOptions{}); err != nil {
				t.Error(err)
			}
		}
	}
	empty()
	t.Cleanup(empty)
	return list
}
