package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/model"
	"github.com/iautre/imgcloud/internal/pkg/repository"
)

// 异步处理单文件
func init() {
	go defaultSyncProcess.run()
}

var defaultSyncProcess syncProcess

type syncProcess struct {
	processData chan *processData
}
type processData struct {
	Ctx         context.Context
	FileId      uint64
	ProcessType string
	Reset       bool
}

func (s *syncProcess) run() {
	s.processData = make(chan *processData, 20)
	for {
		process := <-s.processData

		go func() {
			defer func() {
				if err := recover(); err != nil {
					slog.ErrorContext(process.Ctx, fmt.Sprintf("%v", err))
				}
			}()
			slog.InfoContext(process.Ctx, fmt.Sprintf("开始处理文件%d", process.FileId))
			var processService ProcessService
			err := processService.Process(process.Ctx, process.FileId, process.ProcessType, process.Reset)
			if err != nil {
				slog.ErrorContext(process.Ctx, err.Error())
			}
			slog.InfoContext(process.Ctx, fmt.Sprintf("结束处理文件%d", process.FileId))
		}()
	}
}
func (s *syncProcess) Add(ctx context.Context, fileId uint64, processType string, reset bool) {
	s.processData <- &processData{
		Ctx:         ctx,
		FileId:      fileId,
		ProcessType: processType,
		Reset:       reset,
	}
}

type ProcessService struct {
}

// 处理（裁剪）
func (s *ProcessService) Process(ctx context.Context, fileId uint64, processType string, reset bool) error {
	//判断
	fileRepository := repository.NewFileRepository()
	file, err := fileRepository.GetById(ctx, fileId)
	if err != nil {
		return err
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
	//标记
	fileRepository.Process(ctx, process)
	var fileService FileService
	fs, driver, err := fileService.GetFileSystemById(ctx, file.DriverId)
	if err != nil {
		return err
	}
	if has && reset && file.Path != process.Path {
		//删除旧文件
		err := fs.Delete(ctx, []string{process.Path})
		if err != nil {
			return err
		}
	}
	processRes, err := fs.Process(ctx, file.Path, process.Path, driver.Style)
	if err != nil {
		process.Size = 0
		process.Status = constant.PROCESS_STATUS_FAIL
		//更新文件信息
		fileRepository.Process(ctx, process)
		return err
	}
	process.Size = processRes.Size
	process.Status = constant.PROCESS_STATUS_OK
	//更新文件信息
	err = fileRepository.Process(ctx, process)
	if err != nil {
		return err
	}
	return nil
}
