//go:build live

package media

import (
	"context"
	"os"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Checks the real R2 credentials from .env: go test -tags live ./internal/media -run R2 -v
func TestR2Permissions(t *testing.T) {
	s, err := NewStorage(StorageConfig{
		Endpoint: os.Getenv("R2_ENDPOINT"), Bucket: os.Getenv("R2_BUCKET"),
		AccessKeyID: os.Getenv("R2_ACCESS_KEY_ID"), SecretAccessKey: os.Getenv("R2_SECRET_ACCESS_KEY"),
		PublicOrigin: os.Getenv("CDN_BASE_URL"),
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if out, err := s.Client.ListBuckets(ctx, &s3.ListBucketsInput{}); err != nil {
		t.Logf("list buckets: %v", err)
	} else {
		for _, b := range out.Buckets {
			t.Logf("bucket visible to this key: %s", aws.ToString(b.Name))
		}
	}
	if _, err := s.Client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: aws.String(s.Bucket), MaxKeys: aws.Int32(1)}); err != nil {
		t.Errorf("read %q: %v", s.Bucket, err)
	}
	key := "healthcheck/lumen-live-test.txt"
	if err := s.Put(ctx, key, []byte("ok"), "text/plain"); err != nil {
		t.Fatalf("write %q: %v", s.Bucket, err)
	}
	if _, err := s.Client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(s.Bucket), Key: aws.String(key)}); err != nil {
		t.Errorf("delete: %v", err)
	}
}
