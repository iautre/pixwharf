package service

import (
	"bufio"
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/url"
	"path"
	"strings"

	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/dto"
	"github.com/iautre/imgcloud/internal/pkg/filesystem"
	"github.com/iautre/imgcloud/internal/pkg/filesystem/driver"
	"github.com/iautre/imgcloud/internal/pkg/model"
	"github.com/iautre/imgcloud/internal/pkg/repository"
	_ "golang.org/x/image/bmp"
	"gorm.io/gorm"
)

type FileService struct {
	BizName string `param:"bizName"`
	BizKey  string `param:"bizKey"`
}

func (s *FileService) GetSTS(ctx context.Context) *dto.STS {
	driver := ctx.Value(constant.CONTEXT_DRIVER_KEY).(*model.Driver)
	fs := s.GetFileSystem(driver)
	sts, err := fs.GetSTS(ctx)
	if err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
	return &dto.STS{
		Provider:        driver.Provider,
		Dir:             *driver.AssumeRole.Dir,
		AccessKeyId:     sts.AccessKeyId,
		AccessKeySecret: sts.AccessKeySecret,
		StsToken:        sts.StsToken,
		Bucket:          driver.Bucket,
		Region:          driver.Region,
		Endpoint:        driver.Endpoint,
	}
}

// 通过第三方上传
func (s *FileService) Save(ctx context.Context, dto *dto.SaveFileParams) *model.File {
	app := ctx.Value(constant.CONTEXT_APP_KEY).(*model.App)
	driver := ctx.Value(constant.CONTEXT_DRIVER_KEY).(*model.Driver)
	fs := s.GetFileSystem(driver)
	fi := s.GetFileInfo(ctx, fs, dto.Path)
	repository := repository.NewFileRepository()
	//去重复，根据md5
	hasFile, err := repository.GetByKey(ctx, fi.Md5)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
	if err == nil {
		fs.Delete(ctx, []string{dto.Path})
		return hasFile
	}
	fileModel := model.NewFile(
		app.UserId,
		app.Id,
		driver.Id,
		path.Join(driver.Dir, app.Dir),
		dto.Name,
		fi.Md5,
		dto.Mime,
		fi.Size,
		dto.BizName,
		dto.BizKey)
	//移动文件
	if err := fs.Move(ctx, dto.Path, fileModel.Path); err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
	//入库
	if err := repository.Save(ctx, fileModel); err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
	//压缩处理
	s.ProcessByType(ctx, fileModel)
	return fileModel
}

// 处理图片
func (s *FileService) Process(ctx context.Context, dto *dto.ProcessParams) {
	repository := repository.NewFileRepository()
	var files []*model.File
	//查询需要处理的
	if dto.All {
		allFiles, err := repository.All(ctx)
		if err != nil {
			gowk.Panic(gowk.NewError(err.Error()), err)
		}
		files = allFiles
	} else if len(dto.Ids) > 0 {
		files = make([]*model.File, len(dto.Ids))
		for i, id := range dto.Ids {
			file, err := repository.GetById(ctx, id)
			if err != nil {
				gowk.Panic(gowk.NewError(err.Error()), err)
			}
			files[i] = file
		}
	} else if len(dto.Keys) > 0 {
		files = make([]*model.File, len(dto.Keys))
		for i, key := range dto.Keys {
			file, err := repository.GetByKey(ctx, key)
			if err != nil {
				gowk.Panic(gowk.NewError(err.Error()), err)
			}
			files[i] = file
		}
	}
	if len(files) > 0 {
		for _, file := range files {
			if strings.HasPrefix(file.Mime, "image/") {
				for tp := range constant.PROCESS_TYPE {
					if tp != constant.DEFAULT_IMAGE_PROCESS_TYPE {
						defaultSyncProcess.Add(ctx, file.Id, tp, true)
					}
				}
			}
		}
	}
}

// 获取文件信息
func (s *FileService) GetInfo(ctx context.Context, key string) *model.File {
	repository := repository.NewFileRepository()
	file, err := repository.GetByKey(ctx, key)
	if err != nil {
		gowk.Panic(gowk.ERR_DBERR, err)
	}
	return file
}

// GetRedirectUrl 重定向 retrun url 是否图片 err
func (s *FileService) GetRedirectUrl(ctx context.Context, key string, tp string) (string, bool, error) {
	fileRepository := repository.NewFileRepository()
	file, err := fileRepository.GetByKey(ctx, key)
	if err != nil {
		return "", false, err
	}
	driverRepository := repository.NewDriverRepository()
	driver, err := driverRepository.GetById(ctx, file.DriverId)
	if err != nil {
		return "", false, err
	}
	fileUrl, _ := url.JoinPath(driver.Cdn, file.Path)
	if strings.ToLower(file.Ext) == ".mp4" {
		return fileUrl, false, nil
	}
	if tp == constant.DEFAULT_IMAGE_PROCESS_TYPE {
		return fileUrl, true, nil
	}
	//如果没有压缩，直接返回原图片路径
	if len(file.Process) == 0 {
		//压缩处理
		s.ProcessByType(ctx, file)
		return fileUrl, true, nil
	}
	//有匹配的图片，压缩图片
	if process, ok := file.Process[tp]; ok {
		processUrl, _ := url.JoinPath(driver.Cdn, process.Path)
		return processUrl, true, nil
	}
	//返回原图
	return fileUrl, true, nil
}

func (s *FileService) ProcessByType(ctx context.Context, file *model.File) {
	for tp := range constant.PROCESS_TYPE {
		if tp != constant.DEFAULT_IMAGE_PROCESS_TYPE {
			defaultSyncProcess.Add(ctx, file.Id, tp, false)
		}
	}
}

// 初始化文件系统
func (s *FileService) GetFileSystem(driver *model.Driver) driver.Handler {
	fs, err := filesystem.NewFileSystem(driver)
	if err != nil {
		gowk.Panic(gowk.ERR, err)
	}
	return fs
}
func (s *FileService) GetFileSystemById(ctx context.Context, driverId int64) (driver.Handler, *model.Driver) {
	driverRepository := repository.NewDriverRepository()
	driver, _ := driverRepository.GetById(context.TODO(), driverId)
	return s.GetFileSystem(driver), driver
}

// return md5, mime
func (s *FileService) GetFileInfo(ctx context.Context, fs driver.Handler, path string) *model.FileInfo {
	fi, err := fs.GetFileInfo(ctx, path)
	if err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
	fileBody, err := fs.Get(ctx, path)
	if err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
	defer fileBody.Close()
	r := bufio.NewReader(fileBody)
	h := md5.New()
	io.Copy(h, r)
	return &model.FileInfo{
		Mime: fi.Mime,
		Md5:  hex.EncodeToString(h.Sum(nil)),
		Size: fi.Size,
	}
}

// // // 上传附件
// func (s *FileService) Upload(ctx context.Context, mf multipart.File, head *multipart.FileHeader) *model.File {
// 	app := ctx.Value(constant.CONTEXT_APP_KEY).(*model.App)
// 	driver := ctx.Value(constant.CONTEXT_DRIVER_KEY).(*model.Driver)
// 	fileMime := head.Header.Get("Content-Type")
// 	fileModel := model.NewFile(app.UserId, app.Id, driver.Id, driver.Dir, head.Filename, "md5", fileMime, head.Size, s.BizName, s.BizKey)
// 	//上传图片
// 	if err := s.PutFile(ctx, fileModel.Path, mf); err != nil {
// 		gowk.Panic(gowk.NewError(err.Error()), err)
// 	}
// 	//入库
// 	repository := repository.NewFileRepository()
// 	if err := repository.Save(ctx, fileModel); err != nil {
// 		gowk.Panic(gowk.NewError(err.Error()), err)
// 	}
// 	//压缩处理
// 	for tp := range constant.PROCESS_TYPE {
// 		if tp != constant.DEFAULT_IMAGE_PROCESS_TYPE {
// 			defaultSyncProcess.Add(ctx, fileModel.Id, tp, false)
// 		}
// 	}
// 	return fileModel
// }

// func (s *FileService) PutFile(ctx context.Context, path string, file io.Reader) error {
// 	driver := ctx.Value(constant.CONTEXT_DRIVER_KEY).(*model.Driver)
// 	fs := s.GetFileSystem(driver)
// 	return fs.Put(ctx, path, file)
// }

// 获取
func (s *FileService) Get(ctx context.Context, key, tp string) (int64, string, io.ReadCloser) {
	fileRepository := repository.NewFileRepository()
	file, err := fileRepository.GetByKey(ctx, key)
	if err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
	driverRepository := repository.NewDriverRepository()
	driver, err := driverRepository.GetById(ctx, file.DriverId)
	if err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
	fs := s.GetFileSystem(driver)
	if tp == constant.DEFAULT_IMAGE_PROCESS_TYPE {
		body, err := fs.Get(ctx, file.Path)
		if err != nil {
			gowk.Panic(gowk.NewError(err.Error()), err)
		}
		return file.Size, file.Mime, body
	}
	if process, ok := file.Process[tp]; ok {
		body, err := fs.Get(ctx, process.Path)
		if err != nil {
			gowk.Panic(gowk.NewError(err.Error()), err)
		}
		return process.Size, process.Mime, body
	}
	gowk.Panic(gowk.NewError(err.Error()), err)
	return 0, "", nil
}

// func (s *FileService) setImageInfo(ctx context.Context, file *model.File, mf io.Reader) {
// 	imgConf, _, err := image.DecodeConfig(mf)
// 	if err == nil {
// 		file.Width = imgConf.Width
// 		file.Height = imgConf.Height
// 	}
// 	// mf.Seek(0, 0)
// }

// func (s *FileService) toWebp(ctx context.Context, fileModel *model.File, mf multipart.File) {
// 	// img, _, err := image.Decode(mf)
// 	// if err != nil {
// 	// 	log.Error(ctx, err.Error(), err)
// 	// }
// 	// r, w := io.Pipe()
// 	// defer r.Close()
// 	// go func() {
// 	// 	defer w.Close()
// 	// 	if err = webp.Encode(w, img, &webp.Options{
// 	// 		Quality: 80,
// 	// 	}); err != nil {
// 	// 		log.Error(ctx, err.Error(), err)
// 	// 	}
// 	// }()
// 	// if err := s.PutFile(ctx, fileModel.Webp, r); err != nil {
// 	// 	gowk.Panic(gowk.NewError(err.Error()), err)
// 	// }
// }

// func (s *FileService) toWebpWithTemp(ctx context.Context, fileModel *model.File, mf multipart.File) {
// 	// img, _, err := image.Decode(mf)
// 	// if err != nil {
// 	// 	log.Error(ctx, err.Error(), err)
// 	// }
// 	// file, err := os.CreateTemp("", "multipart-to-webp-")
// 	// if err != nil {
// 	// 	gowk.Panic(gowk.NewError(err.Error()), err)
// 	// }
// 	// defer file.Close()
// 	// if err = webp.Encode(file, img, &webp.Options{
// 	// 	Quality: 80,
// 	// }); err != nil {
// 	// 	gowk.Panic(gowk.NewError(err.Error()), err)
// 	// }
// 	// file.Seek(0, 0)
// 	// if err := s.PutFile(ctx, fileModel.Webp, file); err != nil {
// 	// 	gowk.Panic(gowk.NewError(err.Error()), err)
// 	// }
// }

// func (s *FileService) setHash(ctx context.Context, file *model.File, mf multipart.File) error {
// 	ha := sha256.New()
// 	for {
// 		buf := make([]byte, 1024*1024)
// 		bytesRead, err := mf.Read(buf)
// 		if err != nil {
// 			if err != io.EOF {
// 				return err
// 			}
// 			break
// 		}
// 		if bytesRead == 0 {
// 			break
// 		}
// 		ha.Write(buf)
// 	}
// 	//复位指针
// 	mf.Seek(0, 0)
// 	file.Sha256 = hex.EncodeToString(ha.Sum(nil))
// 	return nil
// }
