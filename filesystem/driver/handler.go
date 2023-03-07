package driver

import (
	"context"
	"io"

	"github.com/iautre/imgcloud/model"
)

// Handler 存储策略适配器
type Handler interface {
	// 上传文件, dst为文件存储路径，size 为文件大小。上下文关闭
	// 时，应取消上传并清理临时文件
	Put(ctx context.Context, path string, reader io.Reader) error

	// 删除一个或多个给定路径的文件，返回删除失败的文件路径列表及错误
	Delete(ctx context.Context, files []string) error

	// 获取文件内容
	Get(ctx context.Context, path string) (io.ReadCloser, error)

	//处理图片
	Process(ctx context.Context, style, source, target string) (*model.Process, error)

	//判断是否存在
	Exist(ctx context.Context, path string) (bool, error)
}
