package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"mime/multipart"

	"github.com/iautre/gowk"
	"github.com/iautre/gowk/log"
	"github.com/iautre/imgcloud/constant"
	"github.com/iautre/imgcloud/filesystem"
	"github.com/iautre/imgcloud/filesystem/driver"
	"github.com/iautre/imgcloud/model"
)

type Service struct {
}

func NewService() *Service {
	s := &Service{}
	return s
}

// 上传附件
func (s *Service) Upload(ctx context.Context, file multipart.File, head *multipart.FileHeader, outside *model.Outside) *model.File {
	fs := s.GetFileSystem()
	mime := head.Header.Get("Content-Type")
	fileModel := model.NewFile(mime, head.Filename, head.Size, gowk.Now(), outside.App.Name)
	//hash
	ha := sha256.New()
	if _, err := io.Copy(ha, file); err != nil {
		log.Error(ctx, err)
		gowk.Panic(gowk.ERR, err.Error())
	}
	fileModel.Sha256 = hex.EncodeToString(ha.Sum(nil))
	//复位指针
	file.Seek(0, 0)
	err := fs.Put(ctx, fileModel, file)
	if err != nil {
		log.Error(ctx, err)
		gowk.Panic(gowk.ERR, err.Error())
	}
	//入库
	err = fileModel.Add(ctx)
	if err != nil {
		log.Error(ctx, err)
		gowk.Panic(gowk.ERR, err.Error())
	}
	//裁剪图片
	for _, v := range constant.PROCESS_TYPE {
		_, err := s.Process(ctx, fileModel, v)
		if err != nil {
			log.Error(ctx, err)
			gowk.Panic(gowk.ERR, err.Error())
		}
	}
	outside.FileKey = fileModel.Key
	outside.Add(ctx)
	return fileModel
}

// 删除
func (s *Service) Delete(ctx context.Context, fileName string) {
	fileModel := model.File{
		Key: fileName,
	}
	err := fileModel.Delete(ctx)
	if err != nil {
		gowk.Panic(gowk.ERR, err.Error())
	}
}

// 获取
func (s *Service) Get(ctx context.Context, key, tp string) (int64, string, io.ReadCloser) {
	fileModel := &model.File{}
	file, err := fileModel.GetByKey(ctx, key)
	if err != nil {
		gowk.Panic(gowk.ERR_DBERR, err.Error())
	}
	fs := s.GetFileSystem()
	process, err := s.Process(ctx, file, tp)
	if err != nil {
		log.Error(ctx, err)
		gowk.Panic(gowk.ERR_DBERR, err.Error())
	}
	body, err := fs.Get(ctx, process.Path)
	if err != nil {
		log.Error(ctx, err)
		gowk.Panic(gowk.ERR_DBERR, err.Error())
	}
	return process.Size, file.Mime, body
}

// 处理（裁剪）
func (s *Service) Process(ctx context.Context, file *model.File, tp string) (*model.Process, error) {
	if tp == constant.DEFAULT_IMAGE_PROCESS_TYPE {
		return &model.Process{
			Path: file.Path,
			Size: file.Size,
		}, nil
	}
	if v, ok := file.Process[tp]; ok {
		return v, nil
	}
	fs := s.GetFileSystem()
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
func (s *Service) GetInfo(ctx context.Context, key string) *model.File {
	fileModel := &model.File{}
	file, err := fileModel.GetByKey(ctx, key)
	if err != nil {
		gowk.Panic(gowk.ERR_DBERR, err.Error())
	}
	return file
}

// 初始化文件系统
func (s *Service) GetFileSystem() driver.Handler {
	fs, err := filesystem.NewFileSystem("oss")
	if err != nil {
		gowk.Panic(gowk.ERR, err.Error())
	}
	return fs
}
