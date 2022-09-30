package oss

import (
	"context"
	"io"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/iautre/imgcloud/model"
)

// Driver 阿里云OSS策略适配器
type Driver struct {
	client *oss.Client
	bucket *oss.Bucket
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
	driver := &Driver{
		client: client,
		bucket: bucket,
	}
	return driver, nil
}

// Get 获取文件
func (handler *Driver) Get(ctx context.Context, path string) (io.ReadCloser, error) {
	body, err := handler.bucket.GetObject(path)
	if err != nil {
		return nil, err
	}
	//defer body.Close()
	return body, nil
}

// Put 将文件流保存到指定目录
func (handler *Driver) Put(ctx context.Context, file *model.File, reader io.Reader) error {
	return handler.bucket.PutObject(file.Path, reader)
}

// Delete 删除一个或多个文件，
// 返回未删除的文件
func (handler *Driver) Delete(ctx context.Context, files []string) error {

	return nil
}
