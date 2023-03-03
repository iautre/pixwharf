package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"mime/multipart"
	"sync"

	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/constant"
	"github.com/iautre/imgcloud/filesystem"
	"github.com/iautre/imgcloud/filesystem/driver"
	"github.com/iautre/imgcloud/model"
)

type FileService struct {
}

func NewService() *FileService {
	s := &FileService{}
	return s
}

// 上传附件
func (s *FileService) Upload(ctx context.Context, file multipart.File, head *multipart.FileHeader, bizName, bizKey string, notUpload string) *model.File {
	app := ctx.Value(constant.CONTEXT_APP_KEY).(*model.App)
	driver := ctx.Value(constant.CONTEXT_DRIVER_KEY).(*model.Driver)
	mime := head.Header.Get("Content-Type")
	fileModel := model.NewFile(app.UserId, app.Id.Hex(), driver.Id.Hex(), driver.Dir, head.Filename, mime, head.Size, bizName, bizKey)
	//hash
	copyBuf := make([]byte, 1024*1024)
	ha := sha256.New()
	if _, err := io.CopyBuffer(ha, file, copyBuf); err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
	fileModel.Sha256 = hex.EncodeToString(ha.Sum(nil))
	//复位指针
	file.Seek(0, 0)
	//上传图片
	wg := &sync.WaitGroup{}
	limiter := make(chan error, 1)
	wg.Add(1)
	go s.PutFile(ctx, fileModel, file, wg, limiter)
	// go s.PutFile(ctx, fileModel, file, wg, limiter)
	wg.Wait()
	if err := <-limiter; err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
	//入库
	if err := fileModel.Add(ctx); err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
	// //裁剪图片
	for _, v := range constant.PROCESS_TYPE {
		if _, err := s.Process(ctx, driver, fileModel, v); err != nil {
			gowk.Panic(gowk.NewError(err.Error()), err)
		}
	}
	return fileModel
}

func (s *FileService) PutFile(ctx context.Context, file *model.File, reader io.Reader, wg *sync.WaitGroup, limiter chan error) {
	defer wg.Done()
	driver := ctx.Value(constant.CONTEXT_DRIVER_KEY).(*model.Driver)
	fs := s.GetFileSystem(driver)
	limiter <- fs.Put(ctx, file, reader)
}

// 删除
func (s *FileService) Delete(ctx context.Context, fileName string) {
	fileModel := &model.File{}
	if err := fileModel.Delete(ctx, fileName); err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
}

// 获取
func (s *FileService) Get(ctx context.Context, key, tp string) (int64, string, io.ReadCloser) {
	fileModel := &model.File{}
	file, err := fileModel.GetByKey(ctx, key)
	if err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
	driverModel := &model.Driver{}
	driver, err := driverModel.GetById(ctx, file.DriverId)
	if err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
	fs := s.GetFileSystem(driver)
	process, err := s.Process(ctx, driver, file, tp)
	if err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
	body, err := fs.Get(ctx, process.Path)
	if err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
	return process.Size, file.Mime, body
}

// 处理（裁剪）
func (s *FileService) Process(ctx context.Context, driver *model.Driver, file *model.File, tp string) (*model.Process, error) {
	if tp == constant.DEFAULT_IMAGE_PROCESS_TYPE {
		return &model.Process{
			Path: file.Path,
			Size: file.Size,
		}, nil
	}
	if v, ok := file.Process[tp]; ok {
		return v, nil
	}
	fs := s.GetFileSystem(driver)
	rfile, err := fs.Process(ctx, file.Path, tp)
	if err != nil {
		return nil, err
	}
	//更新文件信息
	err = file.AddProcess(ctx, rfile)
	if err != nil {
		return nil, err
	}
	return rfile, nil

}

// 获取文件信息
func (s *FileService) GetInfo(ctx context.Context, key string) *model.File {
	fileModel := &model.File{}
	file, err := fileModel.GetByKey(ctx, key)
	if err != nil {
		gowk.Panic(gowk.ERR_DBERR, err)
	}
	return file
}

// 初始化文件系统
func (s *FileService) GetFileSystem(driver *model.Driver) driver.Handler {
	fs, err := filesystem.NewFileSystem(driver)
	if err != nil {
		gowk.Panic(gowk.ERR, err)
	}
	return fs
}
