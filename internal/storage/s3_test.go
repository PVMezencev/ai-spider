package storage

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	s3svc "github.com/aws/aws-sdk-go-v2/service/s3"
	tcminio "github.com/testcontainers/testcontainers-go/modules/minio"

	"spider-go/internal/core"
)

func withMinIO(t *testing.T, fn func(ctx context.Context, endpoint string)) {
	t.Parallel()
	ctx := context.Background()

	container, err := tcminio.Run(ctx, "minio/minio:latest")
	if err != nil {
		t.Skipf("testcontainers unavailable: %v", err)
	}
	t.Cleanup(func() { _ = container.Terminate(ctx) })

	host, _ := container.Host(ctx)
	port, _ := container.MappedPort(ctx, "9000")
	endpoint := "http://" + host + ":" + port.Port()

	// Создаём бакет через s3-клиент.
	s3, err := NewS3(ctx, endpoint, "spider", "us-east-1")
	if err != nil {
		t.Fatalf("NewS3: %v", err)
	}
	if _, err := s3.client.CreateBucket(ctx, &s3svc.CreateBucketInput{
		Bucket: aws.String("spider"),
	}); err != nil {
		t.Fatalf("CreateBucket: %v", err)
	}

	fn(ctx, endpoint)
}

func TestS3SnapshotRoundtrip(t *testing.T) {
	withMinIO(t, func(ctx context.Context, endpoint string) {
		s3, err := NewS3(ctx, endpoint, "spider", "us-east-1")
		if err != nil {
			t.Fatalf("NewS3: %v", err)
		}

		item := core.NewItem("ozon", "product", "123", "https://example.com/123", nil)
		item.Raw = []byte("<html><body>snapshot</body></html>")
		item.FetchedAt = time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)

		if err := s3.PutSnapshot(ctx, item); err != nil {
			t.Fatalf("PutSnapshot: %v", err)
		}

		key := snapshotKey(item)
		if !strings.HasPrefix(key, "snapshots/ozon/2026/11/18/") {
			t.Fatalf("bad key: %s", key)
		}
		data, err := s3.GetSnapshot(ctx, key)
		if err != nil {
			t.Fatalf("GetSnapshot: %v", err)
		}
		if string(data) != string(item.Raw) {
			t.Fatalf("roundtrip mismatch: %q", data)
		}
	})
}
