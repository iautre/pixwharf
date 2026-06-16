package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/iautre/imgagent/internal/pkg/constant"
	"github.com/iautre/imgagent/internal/pkg/model"
	"github.com/iautre/imgagent/internal/pkg/repository"
)

// channel 在结构体初始化时创建，避免 nil channel 竞态问题
var defaultSyncProcess = newSyncProcess()

func newSyncProcess() *syncProcess {
	s := &syncProcess{
		processData: make(chan *processData, 100),
	}
	go s.run()
	return s
}

type syncProcess struct {
	processData chan *processData
}

type processData struct {
	// 使用独立 context，不持有 gin.Context，避免请求结束后 context 被回收
	ctx         context.Context
	fileId      uint64
	processType string
	reset       bool
}

func (s *syncProcess) run() {
	for process := range s.processData {
		process := process
		go func() {
			defer func() {
				if err := recover(); err != nil {
					slog.ErrorContext(process.ctx, fmt.Sprintf("文件处理 panic: %v", err))
				}
			}()
			slog.InfoContext(process.ctx, fmt.Sprintf("开始处理文件 %d", process.fileId))
			var processService ProcessService
			if err := processService.Process(process.ctx, process.fileId, process.processType, process.reset); err != nil {
				slog.ErrorContext(process.ctx, "文件处理失败", "err", err)
			}
			slog.InfoContext(process.ctx, fmt.Sprintf("结束处理文件 %d", process.fileId))
		}()
	}
}

func (s *syncProcess) Add(ctx context.Context, fileId uint64, processType string, reset bool) {
	// 使用 context.WithoutCancel（如果可用）或 context.Background() 保证异步任务不受请求生命周期影响
	asyncCtx := context.Background()
	select {
	case s.processData <- &processData{ctx: asyncCtx, fileId: fileId, processType: processType, reset: reset}:
	default:
		slog.WarnContext(ctx, "文件处理队列已满，跳过", "fileId", fileId)
	}
}

type ProcessService struct{}

// Process 处理（压缩）指定文件
func (s *ProcessService) Process(ctx context.Context, fileId uint64, processType string, reset bool) error {
	fileRepository := repository.NewFileRepository()
	file, err := fileRepository.GetById(ctx, fileId)
	if err != nil {
		return err
	}
	var fileService FileService
	fs, driver, err := fileService.GetFileSystemById(ctx, file.DriverId)
	if err != nil {
		return err
	}
	if driver.Provider == constant.DRIVER_PROVIDER_LOCAL {
		return nil
	}
	process, has := file.Process[processType]
	if has && !reset {
		return nil
	}
	if !has {
		process = model.NewProcess(processType, file, nil)
	}
	if reset {
		process = model.NewProcess(processType, file, process)
		process.Status = constant.PROCESS_STATUS_RESTART
	}
	// 标记处理中
	fileRepository.Process(ctx, process)

	if has && reset && file.Path != process.Path {
		if err := fs.Delete(ctx, []string{process.Path}); err != nil {
			return err
		}
	}
	processRes, err := fs.Process(ctx, file.Path, process.Path, driver.Style)
	if err != nil {
		process.Size = 0
		process.Status = constant.PROCESS_STATUS_FAIL
		fileRepository.Process(ctx, process)
		return err
	}
	process.Size = processRes.Size
	process.Status = constant.PROCESS_STATUS_OK
	return fileRepository.Process(ctx, process)
}
