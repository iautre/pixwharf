package oss

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"strconv"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	sts "github.com/alibabacloud-go/sts-20150401/v2/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/iautre/pixwharf/internal/pkg/model"
)

// Driver 阿里云OSS策略适配器
type Driver struct {
	client *sts.Client
	bucket *oss.Bucket
	model  *model.Driver
}

func NewDriver(model *model.Driver) (*Driver, error) {
	client, err := oss.New(model.Endpoint, model.Key, model.Secret)
	if err != nil {
		return nil, err
	}
	// 填写存储空间名称，例如examplebucket。
	bucket, err := client.Bucket(model.Bucket)
	if err != nil {
		return nil, err
	}
	stsClient, err := sts.NewClient(&openapi.Config{
		// 必填，您的 AccessKey ID
		AccessKeyId: &model.Key,
		// 必填，您的 AccessKey Secret
		AccessKeySecret: &model.Secret,
		Endpoint:        &model.STSEndpoint,
	})
	if err != nil {
		return nil, err
	}
	return &Driver{
		client: stsClient,
		bucket: bucket,
		model:  model,
	}, nil
}

func (handler *Driver) Put(ctx context.Context, path string, file io.Reader) error {
	return handler.bucket.PutObject(path, file)
}

func (handler *Driver) Delete(ctx context.Context, files []string) error {
	for _, file := range files {
		err := handler.Move(ctx, file, filepath.Join("deleted", file))
		if err != nil {
			slog.ErrorContext(ctx, err.Error())
		}
	}
	return nil
}
func (handler *Driver) Exist(ctx context.Context, path string) (bool, error) {
	return handler.bucket.IsObjectExist(path)
}
func (handler *Driver) Process(ctx context.Context, source, target, style string) (*model.Process, error) {
	process := fmt.Sprintf("%s|sys/saveas,o_%v,b_%v", style, base64.URLEncoding.EncodeToString([]byte(target)), base64.URLEncoding.EncodeToString([]byte(handler.bucket.BucketName)))
	result, err := handler.bucket.ProcessObject(source, process)
	if err != nil {
		return nil, err
	}
	return &model.Process{
		Size: int64(result.FileSize),
		Path: target,
	}, nil
}

func (handler *Driver) GetSTS(ctx context.Context) (*model.STS, error) {
	runtime := &util.RuntimeOptions{}
	assumeRole := &sts.AssumeRoleRequest{
		DurationSeconds: handler.model.AssumeRole.DurationSeconds,
		// Policy:          handler.model.AssumeRole.Policy,
		RoleArn:         handler.model.AssumeRole.RoleArn,
		RoleSessionName: handler.model.AssumeRole.RoleSessionName,
		// ExternalId:      handler.model.AssumeRole.ExternalId,
	}
	result, err := handler.client.AssumeRoleWithOptions(assumeRole, runtime)
	if err != nil {
		return nil, err
	}
	return &model.STS{
		AccessKeyId:     *result.Body.Credentials.AccessKeyId,
		AccessKeySecret: *result.Body.Credentials.AccessKeySecret,
		StsToken:        *result.Body.Credentials.SecurityToken,
	}, nil
}
func (handler *Driver) GetFileInfo(ctx context.Context, path string) (*model.FileInfo, error) {
	meta, err := handler.bucket.GetObjectDetailedMeta(path)
	if err != nil {
		return nil, err
	}
	size, err := strconv.ParseInt(meta.Get("Content-Length"), 10, 64)
	if err != nil {
		return nil, err
	}
	// 直接从 OSS metadata 获取 Content-Type，避免重复下载文件
	mime := meta.Get("Content-Type")
	return &model.FileInfo{
		Size: size,
		Mime: mime,
	}, nil
}
func (handler *Driver) Move(ctx context.Context, source, target string) error {
	if _, err := handler.bucket.CopyObject(source, target); err != nil {
		return err
	}
	err := handler.bucket.DeleteObject(source)
	return err
}
func (handler *Driver) Get(ctx context.Context, path string) (io.ReadCloser, error) {
	return handler.bucket.GetObject(path)
}
