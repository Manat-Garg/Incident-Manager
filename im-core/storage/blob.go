package storage

import (
	"context"
	"errors"
	"io"

	"gocloud.dev/blob"
)

var _ StorageProvider = (*BlobProvider)(nil)

type BlobProvider struct {
	bucket *blob.Bucket
}

func NewBlobProvider(bucket *blob.Bucket) *BlobProvider {
	return &BlobProvider{bucket: bucket}
}

func (p *BlobProvider) Upload(ctx context.Context, key string, reader io.Reader, contentType string) error {
	w, err := p.bucket.NewWriter(ctx, key, &blob.WriterOptions{
		ContentType: contentType,
	})
	if err != nil {
		return err
	}

	if _, err := io.Copy(w, reader); err != nil {
		_ = w.Close()
		return err
	}

	if err := w.Close(); err != nil {
		return err
	}

	return nil
}

func (p *BlobProvider) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	exists, err := p.bucket.Exists(ctx, key)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("object not found")
	}

	return p.bucket.NewReader(ctx, key, nil)
}

func (p *BlobProvider) Delete(ctx context.Context, key string) error {
	return p.bucket.Delete(ctx, key)
}

func (p *BlobProvider) Exists(ctx context.Context, key string) (bool, error) {
	return p.bucket.Exists(ctx, key)
}
