package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"

	"github.com/chai2010/webp"
	"github.com/iautre/gowk"
	"github.com/iautre/gowk/log"
	"github.com/iautre/imgcloud/constant"
	"github.com/iautre/imgcloud/filesystem"
	"github.com/iautre/imgcloud/filesystem/driver"
	"github.com/iautre/imgcloud/model"
	_ "golang.org/x/image/bmp"
)

type FileService struct {
	BizName string `form:"bizName"`
	BizKey  string `form:"bizKey"`
}

// 上传附件
func (s *FileService) Upload(ctx context.Context, mf multipart.File, head *multipart.FileHeader) *model.File {
	app := ctx.Value(constant.CONTEXT_APP_KEY).(*model.App)
	driver := ctx.Value(constant.CONTEXT_DRIVER_KEY).(*model.Driver)
	fileModel := model.NewFile(app.UserId, app.Id.Hex(), driver.Id.Hex(), driver.Dir, head.Filename, head.Header.Get("Content-Type"), head.Size, s.BizName, s.BizKey)

	s.setImageInfo(ctx, fileModel, mf)
	// //hash
	// s.setHash(ctx, fileModel, mf)
	//上传图片
	if err := s.PutFile(ctx, fileModel.Path, mf); err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
	// mf.Seek(0, 0)
	// r, err := s.toWebp(ctx, fileModel, mf)
	// if err != nil {
	// 	gowk.Panic(gowk.NewError(err.Error()), err)
	// }
	// if err := s.PutFile(ctx, fileModel.Webp, r); err != nil {
	// 	gowk.Panic(gowk.NewError(err.Error()), err)
	// }
	//入库
	if err := fileModel.Add(ctx); err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
	//裁剪图片

	for _, v := range constant.PROCESS_TYPE {
		if _, err := s.Process(ctx, driver, fileModel, v); err != nil {
			gowk.Panic(gowk.NewError(err.Error()), err)
		}
	}

	return fileModel
}

func (s *FileService) PutFile(ctx context.Context, path string, file io.Reader) error {
	driver := ctx.Value(constant.CONTEXT_DRIVER_KEY).(*model.Driver)
	fs := s.GetFileSystem(driver)
	return fs.Put(ctx, path, file)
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

func (s *FileService) setImageInfo(ctx context.Context, file *model.File, mf io.Reader) {
	imgConf, _, err := image.DecodeConfig(mf)
	if err == nil {
		file.Width = imgConf.Width
		file.Height = imgConf.Height
	}
	// mf.Seek(0, 0)
}
func (s *FileService) toWebp(ctx context.Context, file *model.File, mf multipart.File) (io.Reader, error) {
	r, w := io.Pipe()
	go func() {
		defer w.Close()
		img, _, err := image.Decode(mf)
		if err != nil {
			log.Error(ctx, err.Error(), err)
		}
		if err = webp.Encode(w, img, &webp.Options{
			Quality: 80,
		}); err != nil {
			log.Error(ctx, err.Error(), err)
		}
	}()
	return r, nil
}

func (s *FileService) setHash(ctx context.Context, file *model.File, mf multipart.File) error {
	ha := sha256.New()
	for {
		buf := make([]byte, 1024*1024)
		bytesRead, err := mf.Read(buf)
		if err != nil {
			if err != io.EOF {
				return err
			}
			break
		}
		if bytesRead == 0 {
			break
		}
		ha.Write(buf)
	}
	//复位指针
	mf.Seek(0, 0)
	file.Sha256 = hex.EncodeToString(ha.Sum(nil))
	return nil
}
