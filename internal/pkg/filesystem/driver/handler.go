package driver

import (
	"context"
	"io"

	"github.com/iautre/imgagent/internal/pkg/model"
)

// Handler 存储策略适配器
type Handler interface {
	Put(ctx context.Context, path string, file io.Reader) error
	// 删除一个或多个给定路径的文件，返回删除失败的文件路径列表及错误
	Delete(ctx context.Context, files []string) error
	//处理图片
	Process(ctx context.Context, source, target, style string) (*model.Process, error)
	//判断是否存在
	Exist(ctx context.Context, path string) (bool, error)
	//获取文件信息
	GetFileInfo(ctx context.Context, path string) (*model.FileInfo, error)
	//移动图片
	Move(ctx context.Context, source, target string) error
	//获取临时授权
	GetSTS(ctx context.Context) (*model.STS, error)
	//获取临时授权
	Get(ctx context.Context, path string) (io.ReadCloser, error)
}
