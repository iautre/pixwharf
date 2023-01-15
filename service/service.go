package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"

	"github.com/iautre/gowk"
	"github.com/iautre/gowk/conf"
	"github.com/iautre/gowk/log"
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
	//裁剪图片
	err = fs.Process(ctx, fileModel.Path, "1")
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
	outside.FileKey = fileModel.Key
	outside.Add(ctx)
	return fileModel
}
func (s *Service) Delete(ctx context.Context, fileName string) {
	fileModel := model.File{
		Key: fileName,
	}
	err := fileModel.Delete(ctx)
	if err != nil {
		gowk.Panic(gowk.ERR, err.Error())
	}
}

func (s *Service) Get(ctx context.Context, key, tp string) (*model.File, io.ReadCloser) {
	fileModel := &model.File{}
	file, err := fileModel.GetByKey(ctx, key)
	if err != nil {
		gowk.Panic(gowk.ERR_DBERR, err.Error())
	}
	fs := s.GetFileSystem()
	path := file.Path
	if tp != "0" {
		path := fmt.Sprintf("%s/%s", tp, file.Path)
		isExist, err := fs.Exist(ctx, path)
		if err != nil {
			log.Error(ctx, err)
			gowk.Panic(gowk.ERR_DBERR, err.Error())
		}
		if !isExist {
			//裁剪图片
			err = fs.Process(ctx, file.Path, tp)
			if err != nil {
				log.Error(ctx, err)
				gowk.Panic(gowk.ERR, err.Error())
			}
		}
	}
	body, err := fs.Get(ctx, path)
	if err != nil {
		log.Error(ctx, err)
		gowk.Panic(gowk.ERR_DBERR, err.Error())
	}
	return file, body
}
func (s *Service) GetInfo(ctx context.Context, key string) *model.File {
	fileModel := &model.File{}
	file, err := fileModel.GetByKey(ctx, key)
	if err != nil {
		gowk.Panic(gowk.ERR_DBERR, err.Error())
	}
	return file
}
func (s *Service) GetFileSystem() driver.Handler {
	// dirver := &model.Driver{
	// 	Endpoint: conf.GetString("oss.endpoint"),
	// 	Bucket:   conf.GetString("oss.bucket"),
	// 	Key:      conf.GetString("oss.key"),
	// 	Secret:   conf.GetString("oss.secret"),
	// }
	dirver := &model.Driver{}
	err := conf.Section("oss").MapTo(dirver)
	if err != nil {
		gowk.Panic(gowk.ERR, err.Error())
	}
	fs, err := filesystem.NewFileSystem(dirver)
	if err != nil {
		gowk.Panic(gowk.ERR, err.Error())
	}
	return fs
}
