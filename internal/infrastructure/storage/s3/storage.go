package s3storage

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"strings"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Config struct {
	Bucket       string
	Region       string
	Endpoint     string
	AccessKey    string
	SecretKey    string
	BaseURL      string
	UsePathStyle bool
}

type Storage struct {
	client       *s3.Client
	bucket       string
	baseURL      string
	usePathStyle bool
}

func New(cfg Config) (*Storage, error) {
	if cfg.Bucket == "" {
		return nil, fmt.Errorf("s3 bucket is required")
	}

	loadOptions := []func(*awsconfig.LoadOptions) error{
		awsconfig.WithRegion(cfg.Region),
	}
	if cfg.AccessKey != "" && cfg.SecretKey != "" {
		loadOptions = append(loadOptions, awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		))
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(), loadOptions...)
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(options *s3.Options) {
		if cfg.Endpoint != "" {
			options.BaseEndpoint = &cfg.Endpoint
		}
		options.UsePathStyle = cfg.UsePathStyle
	})

	return &Storage{
		client:       client,
		bucket:       cfg.Bucket,
		baseURL:      strings.TrimRight(cfg.BaseURL, "/"),
		usePathStyle: cfg.UsePathStyle,
	}, nil
}

func (s *Storage) Save(ctx context.Context, key string, data []byte, contentType string) (string, error) {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      &s.bucket,
		Key:         &key,
		Body:        bytes.NewReader(data),
		ContentType: &contentType,
	})
	if err != nil {
		return "", fmt.Errorf("put s3 object: %w", err)
	}

	if s.baseURL != "" {
		return s.baseURL + "/" + key, nil
	}

	return "s3://" + s.bucket + "/" + key, nil
}

func (s *Storage) Delete(ctx context.Context, location string) error {
	if location == "" {
		return nil
	}

	key := s.keyFromLocation(location)
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: &s.bucket,
		Key:    &key,
	})
	if err != nil {
		return fmt.Errorf("delete s3 object: %w", err)
	}

	return nil
}

func (s *Storage) keyFromLocation(location string) string {
	if s.baseURL != "" && strings.HasPrefix(location, s.baseURL+"/") {
		return strings.TrimPrefix(location, s.baseURL+"/")
	}

	if strings.HasPrefix(location, "s3://") {
		parsed, err := url.Parse(location)
		if err == nil {
			return strings.TrimPrefix(parsed.Path, "/")
		}
	}

	return location
}
