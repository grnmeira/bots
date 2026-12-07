// Copyright Istio Authors
// SPDX-License-Identifier: Apache-2.0

package s3

import (
	"context"
	"errors"
	"io"
	"io/fs"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"google.golang.org/api/iterator"

	"istio.io/bots/policybot/pkg/blobstorage"
	"istio.io/bots/policybot/pkg/pipeline"
)

type store struct{ client *s3.Client }

func NewStore(ctx context.Context) (blobstorage.Store, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}
	return &store{s3.NewFromConfig(cfg)}, nil
}

func (s *store) Close() error { return nil }
func (s *store) Bucket(name string) blobstorage.Bucket {
	return &bucket{s.client, name}
}

type bucket struct {
	client *s3.Client
	name   string
}

func (b *bucket) Reader(ctx context.Context, path string) (io.ReadCloser, error) {
	res, err := b.client.GetObject(ctx, &s3.GetObjectInput{Bucket: &b.name, Key: &path})
	if err != nil {
		var missing *types.NoSuchKey
		if errors.As(err, &missing) {
			return nil, fs.ErrNotExist
		}
		return nil, err
	}
	return res.Body, nil
}

func (b *bucket) entries(ctx context.Context, prefix string, directories bool) pipeline.IterProducer {
	input := &s3.ListObjectsV2Input{Bucket: &b.name, Prefix: &prefix}
	if directories {
		input.Delimiter = aws.String("/")
	}
	pages := s3.NewListObjectsV2Paginator(b.client, input)
	var keys []string
	return pipeline.IterProducer{Iterator: func() (interface{}, error) {
		for len(keys) == 0 {
			if pages == nil || !pages.HasMorePages() {
				return nil, iterator.Done
			}
			page, err := pages.NextPage(ctx)
			if err != nil {
				pages = nil
				return nil, err
			}
			if directories {
				for _, p := range page.CommonPrefixes {
					keys = append(keys, aws.ToString(p.Prefix))
				}
			} else {
				for _, obj := range page.Contents {
					keys = append(keys, aws.ToString(obj.Key))
				}
			}
		}
		next := keys[0]
		keys = keys[1:]
		return next, nil
	}}
}

func (b *bucket) ListItemsProducer(ctx context.Context, prefix string) chan pipeline.OutResult {
	it := b.entries(ctx, prefix, false)
	return it.Start(ctx, 1)
}

func (b *bucket) ListPrefixesProducer(ctx context.Context, prefix string) pipeline.Pipeline {
	return pipeline.FromIter(b.entries(ctx, prefix, true)).WithContext(ctx)
}

func (b *bucket) ListPrefixes(ctx context.Context, prefix string) ([]string, error) {
	return collect(b.entries(ctx, prefix, true))
}

func (b *bucket) ListItems(ctx context.Context, prefix string) ([]string, error) {
	return collect(b.entries(ctx, prefix, false))
}

func collect(it pipeline.IterProducer) ([]string, error) {
	var keys []string
	for {
		key, err := it.Iterator()
		if err == iterator.Done {
			return keys, nil
		}
		if err != nil {
			return nil, err
		}
		keys = append(keys, key.(string))
	}
}
