package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/guregu/null/v5"

	"github.com/Aincrads/go-project-template/internal/constant"
	"github.com/Aincrads/go-project-template/internal/pkg/config"
	"github.com/Aincrads/go-project-template/internal/pkg/log"
)

type MinioS3Client struct {
	Provider string
	config   config.StorageConfig
	client   *s3.Client
}

func (c *MinioS3Client) GetProviderName(ctx context.Context) string {
	return c.Provider
}

func (c *MinioS3Client) GetObjectURL(ctx context.Context, path string) string {
	if path == "" {
		return ""
	}
	u, err := url.Parse(path)
	if err == nil && u.Scheme != "" && u.Host != "" {
		return path
	}

	return fmt.Sprintf(
		"%s/%s/%s",
		c.config.Endpoint,
		c.config.Bucket,
		path,
	)
}

func (c *MinioS3Client) GetObjectURLFromNullString(
	path null.String,
) null.String {
	if !path.Valid {
		return null.String{}
	}

	u, err := url.Parse(path.String)
	if err == nil && u.Scheme != "" && u.Host != "" {
		return path
	}

	return null.StringFrom(fmt.Sprintf(
		"%s/%s/%s",
		c.config.Endpoint,
		c.config.Bucket,
		path.String,
	))
}

func (c *MinioS3Client) GetDirectoryList(ctx context.Context, prefix string) ([]string, error) {
	var result []string
	objectPaths, err := c.client.ListObjects(ctx, &s3.ListObjectsInput{
		Bucket: aws.String(c.config.Bucket),
		Prefix: aws.String(prefix),
	})
	if err != nil {
		return nil, err
	}

	for _, object := range objectPaths.Contents {
		result = append(result, *object.Key)
	}

	return result, nil
}

func (c *MinioS3Client) PutObjectToStorage(
	ctx context.Context,
	request PutObjectRequest,
) (string, error) {
	logger := log.WithContext(ctx)

	contentType := request.ContentType
	if contentType == "" {
		contentType = http.DetectContentType(request.BufferFile)
	}

	if request.Temporary {
		request.Path = constant.StorageTemporaryPrefix + request.Path
	}

	_, err := c.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(c.config.Bucket),
		Key:         aws.String(request.Path),
		Body:        bytes.NewReader(request.BufferFile),
		ContentType: aws.String(contentType),
	})

	if err != nil {
		logger.Error("failed to upload to s3: ", err.Error())
		return "", err
	}

	return request.Path, nil
}

func (c *MinioS3Client) DeleteObject(ctx context.Context, objectName string) error {
	_, err := c.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(c.config.Bucket),
		Key:    aws.String(objectName),
	})

	return err
}

func (c *MinioS3Client) UploadMultipartFileToStorage(
	ctx context.Context,
	path string,
	file *multipart.FileHeader,
	temporary ...bool,
) (string, error) {
	bufferFile, err := FileToBuffer(ctx, file)
	if err != nil {
		return "", err
	}

	var isTemporary bool

	if len(temporary) > 0 && temporary[0] {
		isTemporary = true
	}

	uploadedPath, err := c.PutObjectToStorage(ctx, PutObjectRequest{
		Path:        path,
		ContentType: file.Header.Get("Content-Type"),
		BufferFile:  bufferFile,
		Temporary:   isTemporary,
	})
	if err != nil {
		return "", err
	}

	return uploadedPath, nil
}

func (c *MinioS3Client) UploadBufferFileToStorage(
	ctx context.Context,
	path string,
	bufferFile []byte,
	temporary ...bool,
) (string, error) {
	contentType := http.DetectContentType(bufferFile)

	var isTemporary bool

	if len(temporary) > 0 && temporary[0] {
		isTemporary = true
	}

	uploadedPath, err := c.PutObjectToStorage(ctx, PutObjectRequest{
		Path:        path,
		ContentType: contentType,
		BufferFile:  bufferFile,
		Temporary:   isTemporary,
	})
	if err != nil {
		return "", err
	}

	return uploadedPath, nil
}

func (c *MinioS3Client) MakeObjectPermanent(ctx context.Context, path string) (string, error) {
	logger := log.WithContext(ctx)
	newPath := strings.ReplaceAll(path, constant.StorageTemporaryPrefix, "")
	_, err := c.client.CopyObject(ctx, &s3.CopyObjectInput{
		Bucket: aws.String(c.config.Bucket),
		CopySource: aws.String(
			fmt.Sprintf("%s/%s", c.config.Bucket, constant.StorageTemporaryPrefix+path),
		),
		Key: aws.String(newPath),
	})

	if err != nil {
		logger.Errorf("failed to make object permanent: %s", err.Error())
		return "", err
	}

	_, err = c.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(c.config.Bucket),
		Key:    aws.String(constant.StorageTemporaryPrefix + path),
	})

	if err != nil {
		logger.Errorf("failed to delete temporary object: %s", err.Error())
		return "", err
	}

	return newPath, nil
}

func (c *MinioS3Client) GetObject(ctx context.Context, path string) (io.Reader, error) {
	logger := log.WithContext(ctx)

	obj, err := c.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(c.config.Bucket),
		Key:    aws.String(path),
	})
	if err != nil {
		logger.Errorf("failed to get object from s3: %s", err.Error())
		return nil, err
	}

	return obj.Body, nil
}

func (c *MinioS3Client) ListObjects(ctx context.Context, prefix string) ([]string, error) {
	logger := log.WithContext(ctx)

	listObjectOutput, err := c.client.ListObjects(ctx, &s3.ListObjectsInput{
		Bucket: aws.String(c.config.Bucket),
		Prefix: aws.String(prefix),
	})
	if err != nil {
		logger.Errorf("failed to list objects from s3: %s", err.Error())
		return nil, err
	}

	var result []string

	for _, object := range listObjectOutput.Contents {
		result = append(result, *object.Key)
	}

	return result, nil
}

func NewMinioS3Client(config config.StorageConfig) IStorage {
	awsCredentials := credentials.NewStaticCredentialsProvider(
		config.AccessKey,
		config.SecretAccessKey,
		"",
	)
	client := s3.New(s3.Options{
		Credentials:  awsCredentials,
		Region:       config.Region,
		BaseEndpoint: aws.String(config.Endpoint),
		UsePathStyle: true,
	})

	return &MinioS3Client{
		Provider: constant.StorageProviderMinio,
		config:   config,
		client:   client,
	}
}
