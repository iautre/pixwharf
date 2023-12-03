package service

import (
	"context"
	"fmt"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"path/filepath"
	"strings"
	"time"

	"github.com/iautre/gowk"
	"github.com/iautre/gowk/log"
	"github.com/iautre/imgcloud/internal/pkg/constant"
	"github.com/iautre/imgcloud/internal/pkg/dto"
	"github.com/iautre/imgcloud/internal/pkg/filesystem"
	"github.com/iautre/imgcloud/internal/pkg/filesystem/driver"
	"github.com/iautre/imgcloud/internal/pkg/model"
	_ "golang.org/x/image/bmp"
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

func (s *FileService) Save(ctx context.Context, dto *dto.SaveFileParams) *model.File {
	app := ctx.Value(constant.CONTEXT_APP_KEY).(*model.App)
	driver := ctx.Value(constant.CONTEXT_DRIVER_KEY).(*model.Driver)
	fileModel := model.NewFile(
		app.UserId,
		app.Id.Hex(),
		driver.Id.Hex(),
		filepath.Join(driver.Dir, app.Dir),
		dto.Name,
		dto.Size,
		dto.BizName,
		dto.BizKey)
	fs := s.GetFileSystem(driver)
	if err := fs.Move(ctx, dto.Path, fileModel.Path); err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}
	// info, err := fs.GetFileInfo(ctx, fileModel.Path)
	// if err != nil {
	// 	gowk.Panic(gowk.NewError(err.Error()), err)
	// }
	// fileModel.Size = info.Size
	//入库
	if err := fileModel.Add(ctx); err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
	}

	for _, tp := range constant.PROCESS_TYPE {
		if tp != constant.DEFAULT_IMAGE_PROCESS_TYPE {
			process, err := s.AddProcess(ctx, driver, fileModel, tp)
			if err != nil {
				gowk.Panic(gowk.NewError(err.Error()), err)
			}
			defaultSyncProcess.Add(ctx, driver, fileModel, process)
		}
	}
	return fileModel
}

func (s *FileService) AddProcess(ctx context.Context, driver *model.Driver, fileModel *model.File, tp string) (*model.Process, error) {
	if tp == constant.DEFAULT_IMAGE_PROCESS_TYPE {
		return &model.Process{
			Path: fileModel.Path,
			Size: fileModel.Size,
		}, nil
	}
	var process *model.Process
	if v, ok := fileModel.Process[tp]; ok {
		if v.Status != constant.PROCESS_STATUS_FAIL {
			return v, nil
		}
		process = v
		process.Size = 0
		process.Status = constant.PROCESS_STATUS_START
		err := fileModel.UpdateProcess(ctx, process)
		if err != nil {
			return nil, err
		}
	}
	target := strings.TrimSuffix(strings.TrimPrefix(fileModel.Path, fileModel.Dir), fileModel.Ext)
	target = fmt.Sprintf("%s%s", target, ".webp")
	target = filepath.Join(fileModel.Dir, tp, target)
	process = &model.Process{
		Path:   target,
		Style:  driver.Style,
		Name:   tp,
		Status: constant.PROCESS_STATUS_START,
	}
	err := fileModel.AddProcess(ctx, process)
	if err != nil {
		return nil, err
	}
	return process, nil
}

func (s *FileService) GetProcess(ctx context.Context, driver *model.Driver, fileModel *model.File, tp string) (*model.Process, error) {
	process, err := s.AddProcess(ctx, driver, fileModel, tp)
	if err != nil {
		return nil, err
	}
	if tp != constant.DEFAULT_IMAGE_PROCESS_TYPE {
		err = s.Process(ctx, driver, fileModel, process)
		if err != nil {
			return nil, err
		}
	}
	return process, nil
}

// 处理（裁剪）
func (s *FileService) Process(ctx context.Context, driver *model.Driver, fileModel *model.File, process *model.Process) error {
	fs := s.GetFileSystem(driver)
	processRes, err := fs.Process(ctx, driver.Style, fileModel.Path, process.Path)
	if err != nil {
		process.Size = 0
		process.Status = constant.PROCESS_STATUS_FAIL
		//更新文件信息
		fileModel.UpdateProcess(ctx, process)
		return err
	}
	process.Size = processRes.Size
	process.Status = constant.PROCESS_STATUS_OK
	//更新文件信息
	err = fileModel.UpdateProcess(ctx, process)
	if err != nil {
		return err
	}
	return nil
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

// 获取文件信息
func (s *FileService) GetRedirectUrl(ctx context.Context, key string, tp string) (string, bool) {
	var fileModel model.File
	file, err := fileModel.GetByKey(ctx, key)
	if err != nil {
		gowk.Panic(gowk.ERR_DBERR, err)
	}
	if strings.ToLower(file.Ext) == ".mp4" {
		return file.Path, false
	}
	var driverModel model.Driver
	driver, err := driverModel.GetById(ctx, file.DriverId)
	if err != nil {
		gowk.Panic(gowk.ERR_DBERR, err)
	}
	if file.Process == nil {
		process, err := s.GetProcess(ctx, driver, file, tp)
		if err != nil {
			gowk.Panic(constant.ERR_FILE_PROCESS, err)
		}
		return process.Path, true
	}
	if _, ok := file.Process[tp]; !ok {
		process, err := s.GetProcess(ctx, driver, file, tp)
		if err != nil {
			gowk.Panic(constant.ERR_FILE_PROCESS, err)
		}
		return process.Path, true
	}
	n := 0
	for {
		n = n + 1
		if n == 10 {
			gowk.Panic(constant.ERR_FILE_PROCESS)
		}
		if file.Process[tp].Status == constant.PROCESS_STATUS_FAIL {
			process, err := s.GetProcess(ctx, driver, file, tp)
			if err != nil {
				gowk.Panic(constant.ERR_FILE_PROCESS, err)
			}
			return process.Path, true
		}
		if file.Process[tp].Status != constant.PROCESS_STATUS_START {
			return file.Process[tp].Path, true
		}
		time.Sleep(1e9)
		file, err = fileModel.GetByKey(ctx, key)
		if err != nil {
			gowk.Panic(gowk.ERR_DBERR, err)
		}
	}
	// return file.Process[tp].Path
}

// 删除
func (s *FileService) Delete(ctx context.Context, fileName string) {
	fileModel := &model.File{}
	if err := fileModel.Delete(ctx, fileName); err != nil {
		gowk.Panic(gowk.NewError(err.Error()), err)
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

// // 上传附件
// func (s *FileService) Upload(ctx context.Context, mf multipart.File, head *multipart.FileHeader) *model.File {
// 	app := ctx.Value(constant.CONTEXT_APP_KEY).(*model.App)
// 	driver := ctx.Value(constant.CONTEXT_DRIVER_KEY).(*model.Driver)
// 	fileMime := head.Header.Get("Content-Type")
// 	fileModel := model.NewFile(app.UserId, app.Id.Hex(), driver.Id.Hex(), driver.Dir, head.Filename, fileMime, head.Size, s.BizName, s.BizKey)
// 	//上传图片
// 	if err := s.PutFile(ctx, fileModel.Path, mf); err != nil {
// 		gowk.Panic(gowk.NewError(err.Error()), err)
// 	}
// 	//入库
// 	if err := fileModel.Add(ctx); err != nil {
// 		gowk.Panic(gowk.NewError(err.Error()), err)
// 	}

// 	mf.Seek(0, 0)
// 	s.setImageInfo(ctx, fileModel, mf)
// 	// //hash
// 	// s.setHash(ctx, fileModel, mf)
// 	//处理图片

// 	for _, v := range constant.PROCESS_TYPE {
// 		if _, err := s.Process(ctx, driver, fileModel, v); err != nil {
// 			gowk.Panic(gowk.NewError(err.Error()), err)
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
// func (s *FileService) Get(ctx context.Context, key, tp string) (int64, string, io.ReadCloser) {
// 	fileModel := &model.File{}
// 	file, err := fileModel.GetByKey(ctx, key)
// 	if err != nil {
// 		gowk.Panic(gowk.NewError(err.Error()), err)
// 	}
// 	driverModel := &model.Driver{}
// 	driver, err := driverModel.GetById(ctx, file.DriverId)
// 	if err != nil {
// 		gowk.Panic(gowk.NewError(err.Error()), err)
// 	}
// 	fs := s.GetFileSystem(driver)
// 	process, err := s.Process(ctx, driver, file, tp)
// 	if err != nil {
// 		gowk.Panic(gowk.NewError(err.Error()), err)
// 	}
// 	body, err := fs.Get(ctx, process.Path)
// 	if err != nil {
// 		gowk.Panic(gowk.NewError(err.Error()), err)
// 	}
// 	return process.Size, file.Mime, body
// }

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

func init() {
	go defaultSyncProcess.run()
}

var defaultSyncProcess syncProcess

type syncProcess struct {
	Process chan *processData
}
type processData struct {
	Ctx     context.Context
	File    *model.File
	Driver  *model.Driver
	Process *model.Process
}

func (s *syncProcess) run() {
	s.Process = make(chan *processData, 20)
	for {
		process := <-s.Process
		var fileService FileService
		err := fileService.Process(process.Ctx, process.Driver, process.File, process.Process)
		if err != nil {
			log.Error(process.Ctx, err.Error(), err)
		}
	}
}
func (s *syncProcess) Add(ctx context.Context, driver *model.Driver, fileModel *model.File, process *model.Process) {
	s.Process <- &processData{
		Ctx:     ctx,
		Driver:  driver,
		File:    fileModel,
		Process: process,
	}
}
