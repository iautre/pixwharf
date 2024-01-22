package service

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/iautre/gowk/log"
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
	FileId      int64
	ProcessType string
	Reset       bool
}

func (s *syncProcess) run() {
	s.processData = make(chan *processData, 20)
	for {
		process := <-s.processData
		var processService ProcessService
		err := processService.Process(process.Ctx, process.FileId, process.ProcessType, process.Reset)
		if err != nil {
			log.Error(process.Ctx, err.Error(), err)
		}
	}
}
func (s *syncProcess) Add(ctx context.Context, fileId int64, processType string, reset bool) {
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
func (s *ProcessService) Process(ctx context.Context, fileId int64, processType string, reset bool) error {
	//判断
	fileRepository := repository.NewFileRepository()
	file, err := fileRepository.GetById(ctx, fileId)
	process, has := file.Process[processType]
	if has && !reset {
		return nil
	}
	if !has {
		target := strings.TrimSuffix(strings.TrimPrefix(file.Path, file.Dir), file.Ext)
		target = fmt.Sprintf("%s%s", target, ".webp")
		target = filepath.Join(file.Dir, processType, target)
		process = &model.Process{
			FileId: fileId,
			Path:   target,
			Mime:   constant.PROCESS_TYPE[processType],
			Status: constant.PROCESS_STATUS_START,
		}
	}
	if reset {
		process.Status = constant.PROCESS_STATUS_RESTART
	}
	fileRepository.Process(ctx, process)
	var fileService FileService
	//标记
	fs, driver := fileService.GetFileSystemById(ctx, file.DriverId)
	target := strings.TrimSuffix(strings.TrimPrefix(file.Path, file.Dir), file.Ext)
	target = fmt.Sprintf("%s%s", target, ".webp")
	target = filepath.Join(file.Dir, processType, target)
	processRes, err := fs.Process(ctx, driver.Style, file.Path, target)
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
