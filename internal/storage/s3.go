package storage

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"spider-go/internal/core"
)

// S3 — хранилище сырых HTML/JSON-снапшотов.
type S3 struct {
	client *s3.Client
	bucket string
}

// NewS3 создаёт клиент S3 (совместим с MinIO).
// endpoint — адрес (например, http://localhost:9000); пустой — AWS.
func NewS3(ctx context.Context, endpoint, bucket, region string) (*S3, error) {
	opts := []func(*config.LoadOptions) error{
		config.WithRegion(region),
	}
	if endpoint != "" {
		opts = append(opts,
			config.WithBaseEndpoint(endpoint),
			config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("minio", "minio", "")),
		)
	}
	cfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("storage: s3 config: %w", err)
	}
	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		if endpoint != "" {
			o.UsePathStyle = true
		}
	})
	return &S3{client: client, bucket: bucket}, nil
}

// PutSnapshot кладёт снапшот элемента.
// Ключ: snapshots/{source}/{yyyy}/{mm}/{dd}/{id}_{unix}.html
func (s *S3) PutSnapshot(ctx context.Context, item core.Item) error {
	key := snapshotKey(item)
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:   aws.String(s.bucket),
		Key:      aws.String(key),
		Body:     bytes.NewReader(item.Raw),
		ContentType: aws.String("text/html"),
	})
	if err != nil {
		return fmt.Errorf("storage: s3 put %s: %w", key, err)
	}
	return nil
}

// GetSnapshot читает снапшот по ключу.
func (s *S3) GetSnapshot(ctx context.Context, key string) ([]byte, error) {
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, fmt.Errorf("storage: s3 get %s: %w", key, err)
	}
	defer out.Body.Close()
	buf := new(bytes.Buffer)
	if _, err := buf.ReadFrom(out.Body); err != nil {
		return nil, fmt.Errorf("storage: s3 read %s: %w", key, err)
	}
	return buf.Bytes(), nil
}

// snapshotKey — ключ объекта для снапшота.
func snapshotKey(item core.Item) string {
	t := item.FetchedAt
	if t.IsZero() {
		t = time.Now().UTC()
	}
	yyyy := t.Format("2006")
	mm := t.Format("01")
	dd := t.Format("02")
	return "snapshots/" + item.Source + "/" + yyyy + "/" + mm + "/" + dd + "/" + fmt.Sprintf("%d", unixID(item.ID)) + ".html"
}

// unixID — числовой хеш id (для стабильного имени файла).
func unixID(id string) int64 {
	var h int64
	for i := 0; i < len(id); i++ {
		h = h*31 + int64(id[i])
	}
	if h < 0 {
		h = -h
	}
	return h
}
