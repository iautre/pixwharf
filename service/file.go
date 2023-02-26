package service

import (
	"context"
	"io"
	"mime/multipart"

	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/constant"
	"github.com/iautre/imgcloud/filesystem"
	"github.com/iautre/imgcloud/filesystem/driver"
	"github.com/iautre/imgcloud/model"
	"golang.org/x/exp/slog"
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
	fs := s.GetFileSystem(driver)
	mime := head.Header.Get("Content-Type")
	fileModel := model.NewFile(app.UserId, app.Id.Hex(), driver.Id.Hex(), driver.Dir, head.Filename, mime, head.Size, bizName, bizKey)
	// //hash
	// ha := sha256.New()
	// if _, err := io.Copy(ha, file); err != nil {
	// 	log.Error(ctx, err)
	// 	gowk.Panic(gowk.ERR, err.Error())
	// }
	// fileModel.Sha256 = hex.EncodeToString(ha.Sum(nil))
	// //复位指针
	// file.Seek(0, 0)
	if notUpload != "1" {
		data, err := head.Open()
		if err != nil {
			slog.ErrorCtx(ctx, err.Error(), err)
			gowk.Panic(gowk.ERR, err.Error())
		}
		err = fs.Put(ctx, fileModel, data)
		if err != nil {
			slog.ErrorCtx(ctx, err.Error(), err)
			gowk.Panic(gowk.ERR, err.Error())
		}
	}
	//入库
	err := fileModel.Add(ctx)
	if err != nil {
		slog.ErrorCtx(ctx, err.Error(), err)
		gowk.Panic(gowk.ERR, err.Error())
	}
	if notUpload != "1" {
		//裁剪图片
		for _, v := range constant.PROCESS_TYPE {
			_, err := s.Process(ctx, driver, fileModel, v)
			if err != nil {
				slog.ErrorCtx(ctx, err.Error(), err)
				gowk.Panic(gowk.ERR, err.Error())
			}
		}
	}
	return fileModel
}

// 删除
func (s *FileService) Delete(ctx context.Context, fileName string) {
	fileModel := &model.File{}
	err := fileModel.Delete(ctx, fileName)
	if err != nil {
		gowk.Panic(gowk.ERR, err.Error())
	}
}

// 获取
func (s *FileService) Get(ctx context.Context, key, tp string) (int64, string, io.ReadCloser) {
	fileModel := &model.File{}
	file, err := fileModel.GetByKey(ctx, key)
	if err != nil {
		slog.ErrorCtx(ctx, err.Error(), err)
		gowk.Panic(gowk.ERR_DBERR, err.Error())
	}
	driverModel := &model.Driver{}
	driver, err := driverModel.GetById(ctx, file.DriverId)
	if err != nil {
		slog.ErrorCtx(ctx, err.Error(), err)
		gowk.Panic(gowk.ERR_DBERR, err.Error())
	}
	fs := s.GetFileSystem(driver)
	process, err := s.Process(ctx, driver, file, tp)
	if err != nil {
		slog.ErrorCtx(ctx, err.Error(), err)
		gowk.Panic(gowk.ERR_DBERR, err.Error())
	}
	body, err := fs.Get(ctx, process.Path)
	if err != nil {
		slog.ErrorCtx(ctx, err.Error(), err)
		gowk.Panic(gowk.ERR_DBERR, err.Error())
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
		gowk.Panic(gowk.ERR_DBERR, err.Error())
	}
	return file
}

// 初始化文件系统
func (s *FileService) GetFileSystem(driver *model.Driver) driver.Handler {
	fs, err := filesystem.NewFileSystem(driver)
	if err != nil {
		gowk.Panic(gowk.ERR, err.Error())
	}
	return fs
}
