package service

import (
	"bufio"
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"net/url"
	"path"
	"strings"

	"github.com/iautre/pixwharf/internal/pkg/constant"
	"github.com/iautre/pixwharf/internal/pkg/dto"
	"github.com/iautre/pixwharf/internal/pkg/filesystem"
	"github.com/iautre/pixwharf/internal/pkg/filesystem/driver"
	"github.com/iautre/pixwharf/internal/pkg/model"
	"github.com/iautre/pixwharf/internal/pkg/repository"
	_ "golang.org/x/image/bmp"
)

type FileService struct {
	BizName string `param:"bizName"`
	BizKey  string `param:"bizKey"`
}

func (s *FileService) GetSTS(ctx context.Context) (*dto.STS, error) {
	d := ctx.Value(constant.CONTEXT_DRIVER_KEY).(*model.Driver)
	fs, err := s.GetFileSystem(d)
	if err != nil {
		return nil, err
	}
	sts, err := fs.GetSTS(ctx)
	if err != nil {
		return nil, err
	}
	return &dto.STS{
		Provider:        d.Provider,
		Dir:             s.stsDir(d),
		AccessKeyId:     sts.AccessKeyId,
		AccessKeySecret: sts.AccessKeySecret,
		StsToken:        sts.StsToken,
		TmpSecretId:     sts.TmpSecretId,
		TmpSecretKey:    sts.TmpSecretKey,
		SessionToken:    sts.SessionToken,
		StartTime:       sts.StartTime,
		ExpiredTime:     sts.ExpiredTime,
		Bucket:          d.Bucket,
		Region:          d.Region,
		Endpoint:        d.Endpoint,
	}, nil
}

// Save 处理第三方（前端直传 OSS 后）回调保存文件
func (s *FileService) Save(ctx context.Context, params *dto.SaveFileParams) (*model.File, error) {
	app := ctx.Value(constant.CONTEXT_APP_KEY).(*model.App)
	d := ctx.Value(constant.CONTEXT_DRIVER_KEY).(*model.Driver)
	fs, err := s.GetFileSystem(d)
	if err != nil {
		return nil, err
	}
	fi, err := s.GetFileInfo(ctx, fs, params.Path)
	if err != nil {
		return nil, err
	}
	repo := repository.NewFileRepository()

	// 从 DTO 组装 EXIF meta（有任意字段则记录）
	var exifMeta *model.ExifMeta
	if params.Make != "" || params.Model != "" || params.FNumber != "" ||
		params.ExposureTime != "" || params.ISO != 0 || params.FocalLength != "" ||
		params.Latitude != 0 || params.Longitude != 0 || params.DateTaken != "" {
		exifMeta = &model.ExifMeta{
			Make:         params.Make,
			Model:        params.Model,
			LensModel:    params.LensModel,
			Software:     params.Software,
			FNumber:      params.FNumber,
			ExposureTime: params.ExposureTime,
			ISO:          params.ISO,
			FocalLength:  params.FocalLength,
			DateTaken:    params.DateTaken,
			Latitude:     params.Latitude,
			Longitude:    params.Longitude,
			Altitude:     params.Altitude,
			Width:        params.ImgWidth,
			Height:       params.ImgHeight,
		}
	}

	// 按 MD5 去重：若已存在且没有 meta，则补写 meta
	existing, err := repo.GetByKey(ctx, fi.Md5)
	if err == nil && existing != nil {
		fs.Delete(ctx, []string{params.Path})
		if existing.Meta == nil && exifMeta != nil {
			existing.Meta = exifMeta
			_ = repo.Save(ctx, existing)
		}
		return existing, nil
	}

	fileModel := model.NewFile(
		app.UserId, app.Id, d.Id,
		s.storageDir(d, app),
		params.Name, fi.Md5, params.Mime, fi.Size,
		params.BizName, params.BizKey)
	fileModel.Meta = exifMeta
	if err := fs.Move(ctx, params.Path, fileModel.Path); err != nil {
		return nil, err
	}
	if err := repo.Save(ctx, fileModel); err != nil {
		return nil, err
	}
	s.ProcessByType(ctx, fileModel)
	return fileModel, nil
}

// Process 批量触发图片压缩处理
func (s *FileService) Process(ctx context.Context, params *dto.ProcessParams) error {
	repo := repository.NewFileRepository()
	var files []*model.File
	if params.All {
		all, err := repo.All(ctx)
		if err != nil {
			return err
		}
		files = all
	} else if len(params.Ids) > 0 {
		for _, id := range params.Ids {
			f, err := repo.GetById(ctx, id)
			if err != nil {
				return err
			}
			files = append(files, f)
		}
	} else if len(params.Keys) > 0 {
		for _, key := range params.Keys {
			f, err := repo.GetByKey(ctx, key)
			if err != nil {
				return err
			}
			files = append(files, f)
		}
	}
	for _, file := range files {
		if strings.HasPrefix(file.Mime, "image/") {
			for tp := range constant.PROCESS_TYPE {
				if tp != constant.DEFAULT_IMAGE_PROCESS_TYPE {
					defaultSyncProcess.Add(ctx, file.Id, tp, true)
				}
			}
		}
	}
	return nil
}

// GetInfo 获取文件详情
func (s *FileService) GetInfo(ctx context.Context, key string) (*model.File, error) {
	return repository.NewFileRepository().GetByKey(ctx, key)
}

// Delete 删除文件（软删除）
func (s *FileService) Delete(ctx context.Context, key string) error {
	return repository.NewFileRepository().Delete(ctx, key)
}

// UpdateMeta 更新文件的备注和标签
func (s *FileService) UpdateMeta(ctx context.Context, key string, remark string, tags []string) error {
	return repository.NewFileRepository().UpdateMeta(ctx, key, remark, tags)
}

// GetRedirectUrl 获取文件访问 URL，支持图片处理类型。
// width > 0 时给外链附加对象存储的图片缩放参数（图库缩略图用），不改变 /{key}/{tp} 本身的语义。
func (s *FileService) GetRedirectUrl(ctx context.Context, key string, tp string, width int) (string, bool, bool, error) {
	fileRepo := repository.NewFileRepository()
	file, err := fileRepo.GetByKey(ctx, key)
	if err != nil {
		return "", false, false, err
	}
	d, err := repository.NewDriverRepository().GetById(ctx, file.DriverId)
	if err != nil {
		return "", false, false, err
	}
	if d.Provider == constant.DRIVER_PROVIDER_LOCAL {
		return "", strings.HasPrefix(file.Mime, "image/"), true, nil
	}
	withWidth := func(u string) string { return withImageWidth(u, d.Provider, width) }
	baseURL := d.Cdn
	if baseURL == "" {
		baseURL = d.Domain
	}
	fileUrl, _ := url.JoinPath(baseURL, file.Path)
	if strings.ToLower(file.Ext) == ".mp4" {
		return fileUrl, false, false, nil
	}
	if tp == constant.DEFAULT_IMAGE_PROCESS_TYPE {
		return withWidth(fileUrl), true, false, nil
	}
	if len(file.Process) == 0 {
		s.ProcessByType(ctx, file)
		return withWidth(fileUrl), true, false, nil
	}
	if process, ok := file.Process[tp]; ok {
		processUrl, _ := url.JoinPath(baseURL, process.Path)
		return withWidth(processUrl), true, false, nil
	}
	return withWidth(fileUrl), true, false, nil
}

// withImageWidth 给对象存储外链附加缩放参数。CDN 会透传这些参数，线上实测 OSS 有效。
// 只拼固定参数，不用 url.Values.Encode（会把 / 编码成 %2F，OSS 不认）。
func withImageWidth(rawURL, provider string, width int) string {
	if width <= 0 {
		return rawURL
	}
	var param string
	switch provider {
	case constant.DRIVER_PROVIDER_OSS:
		param = fmt.Sprintf("x-oss-process=image/resize,w_%d/quality,q_85", width)
	case constant.DRIVER_PROVIDER_COS:
		param = fmt.Sprintf("imageMogr2/thumbnail/%dx", width)
	default:
		return rawURL
	}
	sep := "?"
	if strings.Contains(rawURL, "?") {
		sep = "&"
	}
	return rawURL + sep + param
}

// ProcessByType 异步触发文件压缩处理
func (s *FileService) ProcessByType(ctx context.Context, file *model.File) {
	d, err := repository.NewDriverRepository().GetById(ctx, file.DriverId)
	if err == nil && d.Provider == constant.DRIVER_PROVIDER_LOCAL {
		return
	}
	for tp := range constant.PROCESS_TYPE {
		if tp != constant.DEFAULT_IMAGE_PROCESS_TYPE {
			defaultSyncProcess.Add(ctx, file.Id, tp, false)
		}
	}
}

// GetFileSystem 根据驱动配置获取文件系统实例
func (s *FileService) GetFileSystem(d *model.Driver) (driver.Handler, error) {
	return filesystem.NewFileSystem(d)
}

func (s *FileService) GetFileSystemById(ctx context.Context, driverId uint64) (driver.Handler, *model.Driver, error) {
	d, err := repository.NewDriverRepository().GetById(ctx, driverId)
	if err != nil {
		return nil, nil, err
	}
	h, err := s.GetFileSystem(d)
	return h, d, err
}

// GetFileInfo 从 OSS 获取文件元数据并计算 MD5
func (s *FileService) GetFileInfo(ctx context.Context, fs driver.Handler, filePath string) (*model.FileInfo, error) {
	fi, err := fs.GetFileInfo(ctx, filePath)
	if err != nil {
		return nil, err
	}
	body, err := fs.Get(ctx, filePath)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	h := md5.New()
	if _, err := io.Copy(h, bufio.NewReader(body)); err != nil {
		return nil, err
	}
	return &model.FileInfo{
		Mime: fi.Mime,
		Md5:  hex.EncodeToString(h.Sum(nil)),
		Size: fi.Size,
	}, nil
}

// Upload 服务端直接上传文件，计算真实 MD5 后去重
func (s *FileService) Upload(ctx context.Context, mf multipart.File, head *multipart.FileHeader, params *dto.SaveFileParams) (*model.File, error) {
	app := ctx.Value(constant.CONTEXT_APP_KEY).(*model.App)
	d := ctx.Value(constant.CONTEXT_DRIVER_KEY).(*model.Driver)

	// 计算 MD5（先读文件内容）
	h := md5.New()
	if _, err := io.Copy(h, mf); err != nil {
		return nil, err
	}
	fileMd5 := hex.EncodeToString(h.Sum(nil))
	// 复位 reader 以便后续上传
	if seeker, ok := mf.(io.Seeker); ok {
		if _, err := seeker.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}
	}

	// 按 MD5 去重
	repo := repository.NewFileRepository()
	existing, err := repo.GetByKey(ctx, fileMd5)
	if err == nil && existing != nil {
		return existing, nil
	}

	fileMime := head.Header.Get("Content-Type")
	if params != nil && params.Mime != "" {
		fileMime = params.Mime
	}
	fileModel := model.NewFile(app.UserId, app.Id, d.Id, s.storageDir(d, app),
		head.Filename, fileMd5, fileMime, head.Size, s.BizName, s.BizKey)
	if params != nil {
		fileModel.Meta = exifMetaFromParams(params)
	}

	if err := s.PutFile(ctx, fileModel.Path, mf); err != nil {
		return nil, err
	}
	if err := repo.Save(ctx, fileModel); err != nil {
		return nil, err
	}
	s.ProcessByType(ctx, fileModel)
	return fileModel, nil
}

func (s *FileService) storageDir(d *model.Driver, app *model.App) string {
	if d.Provider == constant.DRIVER_PROVIDER_LOCAL {
		return app.Dir
	}
	return path.Join(d.Dir, app.Dir)
}

func (s *FileService) stsDir(d *model.Driver) string {
	if d.AssumeRole != nil && d.AssumeRole.Dir != nil && *d.AssumeRole.Dir != "" {
		return *d.AssumeRole.Dir
	}
	return d.Dir
}

func exifMetaFromParams(params *dto.SaveFileParams) *model.ExifMeta {
	if params == nil {
		return nil
	}
	if params.Make == "" && params.Model == "" && params.FNumber == "" &&
		params.ExposureTime == "" && params.ISO == 0 && params.FocalLength == "" &&
		params.Latitude == 0 && params.Longitude == 0 && params.DateTaken == "" {
		return nil
	}
	return &model.ExifMeta{
		Make:         params.Make,
		Model:        params.Model,
		LensModel:    params.LensModel,
		Software:     params.Software,
		FNumber:      params.FNumber,
		ExposureTime: params.ExposureTime,
		ISO:          params.ISO,
		FocalLength:  params.FocalLength,
		DateTaken:    params.DateTaken,
		Latitude:     params.Latitude,
		Longitude:    params.Longitude,
		Altitude:     params.Altitude,
		Width:        params.ImgWidth,
		Height:       params.ImgHeight,
	}
}

func (s *FileService) PutFile(ctx context.Context, filePath string, file io.Reader) error {
	d := ctx.Value(constant.CONTEXT_DRIVER_KEY).(*model.Driver)
	fs, err := s.GetFileSystem(d)
	if err != nil {
		return err
	}
	return fs.Put(ctx, filePath, file)
}

func (s *FileService) Get(ctx context.Context, key, tp string) (int64, string, io.ReadCloser, error) {
	file, err := repository.NewFileRepository().GetByKey(ctx, key)
	if err != nil {
		return 0, "", nil, err
	}
	d, err := repository.NewDriverRepository().GetById(ctx, file.DriverId)
	if err != nil {
		return 0, "", nil, err
	}
	fs, err := s.GetFileSystem(d)
	if err != nil {
		return 0, "", nil, err
	}
	if tp == constant.DEFAULT_IMAGE_PROCESS_TYPE {
		body, err := fs.Get(ctx, file.Path)
		if err != nil {
			return 0, "", nil, err
		}
		return file.Size, file.Mime, body, nil
	}
	if process, ok := file.Process[tp]; ok {
		body, err := fs.Get(ctx, process.Path)
		if err != nil {
			return 0, "", nil, err
		}
		return process.Size, process.Mime, body, nil
	}
	body, err := fs.Get(ctx, file.Path)
	if err != nil {
		return 0, "", nil, err
	}
	return file.Size, file.Mime, body, nil
}

// All 全量列表，仅给 MCP / 批处理使用；HTTP 列表走 List（分页）
func (s *FileService) All(ctx context.Context) ([]*model.File, error) {
	return repository.NewFileRepository().All(ctx)
}

// List 分页获取文件列表
func (s *FileService) List(ctx context.Context, params dto.FileListQuery) ([]*model.File, int64, error) {
	page := params.Page
	if page < 1 {
		page = 1
	}
	size := params.Size
	if size < 1 {
		size = 40
	}
	if size > 100 {
		size = 100
	}
	return repository.NewFileRepository().Page(ctx, params.Q, params.Tag, size, (page-1)*size)
}
