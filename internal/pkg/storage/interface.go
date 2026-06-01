package storage

import (
	"context"
	"io"
	"mime/multipart"
	"time"

	"github.com/guregu/null/v5"

	"github.com/Aincrads/go-project-template/internal/pkg/log"
)

type UploadInfo struct {
	Bucket     string
	Key        string
	Size       int64
	VersionID  string
	Expiration time.Time
}

type IStorage interface {
	DeleteObject(ctx context.Context, objectName string) error
	GetProviderName(ctx context.Context) string
	PutObjectToStorage(ctx context.Context, request PutObjectRequest) (string, error)
	GetObjectURL(ctx context.Context, path string) string
	GetObjectURLFromNullString(path null.String) null.String
	GetDirectoryList(ctx context.Context, prefix string) ([]string, error)
	UploadMultipartFileToStorage(
		ctx context.Context,
		path string,
		file *multipart.FileHeader,
		temporary ...bool,
	) (string, error)
	UploadBufferFileToStorage(
		ctx context.Context,
		path string,
		bufferFile []byte,
		temporary ...bool,
	) (string, error)
	MakeObjectPermanent(ctx context.Context, path string) (string, error)
	GetObject(ctx context.Context, path string) (io.Reader, error)
	ListObjects(ctx context.Context, prefix string) ([]string, error)
}

type PutObjectRequest struct {
	Path        string
	ContentType string
	BufferFile  []byte
	Temporary   bool
}

func FileToBuffer(
	ctx context.Context,
	file *multipart.FileHeader,
) ([]byte, error) {
	logger := log.WithContext(ctx)
	fReader, err := file.Open()
	if err != nil {
		logger.Error("failed open file: ", err.Error())
		return nil, err
	}

	defer fReader.Close()
	return io.ReadAll(fReader)
}
