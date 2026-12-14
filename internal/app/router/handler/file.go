package handler

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/iautre/gowk"
	"github.com/iautre/pixwharf/internal/app/service"
	"github.com/iautre/pixwharf/internal/pkg/constant"
	"github.com/iautre/pixwharf/internal/pkg/dto"
	"github.com/iautre/pixwharf/internal/pkg/model"
	"github.com/iautre/pixwharf/internal/store"
)

type FileRes struct {
	Key      string          `json:"key"`
	Url      string          `json:"url"`
	ThumbUrl string          `json:"thumbUrl,omitempty"`
	Name     string          `json:"name"`
	Size     int64           `json:"size"`
	Md5      string          `json:"md5"`
	Mime     string          `json:"mime,omitempty"`
	Width    int             `json:"width,omitempty"`
	Height   int             `json:"height,omitempty"`
	Created  string          `json:"created,omitempty"`
	Remark   string          `json:"remark,omitempty"`
	Tags     []string        `json:"tags"`
	Meta     *model.ExifMeta `json:"meta,omitempty"`
}

// FileListRes 分页列表响应
type FileListRes struct {
	List  []*FileRes `json:"list"`
	Total int64      `json:"total"`
}

// thumbWidth 只放行固定宽度，避免任意尺寸被拿去刷图片处理
func thumbWidth(v string) int {
	switch v {
	case "200":
		return 200
	case "400":
		return 400
	case "800":
		return 800
	default:
		return 0
	}
}

// buildFileUrl 构造文件访问 URL，域名取 SERVER_DOMAIN，未配置时回落 localhost
func buildFileUrl(key string) string {
	domain := strings.TrimRight(os.Getenv("SERVER_DOMAIN"), "/")
	if domain == "" {
		domain = "http://localhost:8080"
	}
	return fmt.Sprintf("%s/%s/1", domain, key)
}

type FileHandler struct{}

func NewFileHandler() *FileHandler {
	return &FileHandler{}
}

func (c *FileHandler) Redirect(ctx *gin.Context) {
	key := ctx.Param(constant.FILE_KEY)
	tp := ctx.MustGet(constant.IMAGE_PROCESS_TYPE).(string)
	var svc service.FileService
	// ?w=400 走对象存储的图片缩放，仅用于图库缩略图；不带 w 的外链仍是原图
	fileUrl, isImg, localFile, err := svc.GetRedirectUrl(ctx, key, tp, thumbWidth(ctx.Query("w")))
	if err != nil {
		if store.IsNotFound(err) {
			ctx.AbortWithStatus(http.StatusNotFound)
			return
		}
		ctx.AbortWithStatus(http.StatusBadRequest)
		return
	}
	if localFile {
		size, mime, body, err := svc.Get(ctx, key, tp)
		if err != nil {
			ctx.AbortWithStatus(http.StatusNotFound)
			return
		}
		defer body.Close()
		ctx.DataFromReader(http.StatusOK, size, mime, body, nil)
		return
	}
	if !isImg {
		ctx.Redirect(http.StatusFound, fileUrl)
		ctx.Abort()
		return
	}
	other := ctx.MustGet(constant.IMAGE_PROCESS_TYPE_OTHER)
	otherStr := ""
	if s, ok := other.(string); ok && s != "" {
		otherStr = fmt.Sprintf("%s%s", constant.IMAGE_PROCESS_TYPE_SEP, s)
	}
	// 老式 !参数要插在 query 之前，不能拼到已经带 ?x-oss-process= 的 URL 末尾
	location := fileUrl
	if otherStr != "" {
		if i := strings.IndexByte(location, '?'); i >= 0 {
			location = location[:i] + otherStr + location[i:]
		} else {
			location += otherStr
		}
	}
	ctx.Redirect(http.StatusFound, location)
	ctx.Abort()
}

func (c *FileHandler) Info(ctx *gin.Context) {
	key := ctx.Param(constant.FILE_KEY)
	var svc service.FileService
	file, err := svc.GetInfo(ctx, key)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, file)
}

func (c *FileHandler) GetSTS(ctx *gin.Context) {
	var svc service.FileService
	sts, err := svc.GetSTS(ctx)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, sts)
}

func (c *FileHandler) Save(ctx *gin.Context) {
	var params dto.SaveFileParams
	if err := ctx.ShouldBind(&params); err != nil {
		ctx.Error(err)
		return
	}
	var svc service.FileService
	file, err := svc.Save(ctx, &params)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, &FileRes{
		Url:  buildFileUrl(file.GetKey()),
		Name: file.Name,
		Size: file.Size,
		Key:  file.GetKey(),
		Md5:  file.Md5,
	})
}

// Create 统一处理文件创建：multipart 直接上传，JSON 登记已上传到对象存储的对象。
// 两种表示都是同一资源集合 POST /api/files，由 Content-Type 区分。
func (c *FileHandler) Create(ctx *gin.Context) {
	if strings.HasPrefix(strings.ToLower(ctx.ContentType()), "multipart/form-data") {
		c.Upload(ctx)
		return
	}
	c.Save(ctx)
}

func (c *FileHandler) Process(ctx *gin.Context) {
	var params dto.ProcessParams
	if err := ctx.ShouldBind(&params); err != nil {
		ctx.Error(err)
		return
	}
	var svc service.FileService
	if err := svc.Process(ctx, &params); err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, nil)
}

func (c *FileHandler) List(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.Query("page"))
	size, _ := strconv.Atoi(ctx.Query("size"))
	var svc service.FileService
	files, total, err := svc.List(ctx, dto.FileListQuery{
		Page: page,
		Size: size,
		Q:    strings.TrimSpace(ctx.Query("q")),
		Tag:  strings.TrimSpace(ctx.Query("tag")),
	})
	if err != nil {
		ctx.Error(err)
		return
	}
	res := make([]*FileRes, 0, len(files))
	for _, f := range files {
		url := buildFileUrl(f.GetKey())
		r := &FileRes{
			Key:      f.GetKey(),
			Url:      url,
			ThumbUrl: url + "?w=400",
			Name:     f.Name,
			Size:     f.Size,
			Md5:      f.Md5,
			Mime:     f.Mime,
			Width:    f.Width,
			Height:   f.Height,
			Remark:   f.Remark,
			Tags:     f.Tags,
			Meta:     f.Meta,
		}
		if f.Created != nil {
			r.Created = f.Created.Format("2006-01-02 15:04:05")
		}
		res = append(res, r)
	}
	gowk.Success(ctx, &FileListRes{List: res, Total: total})
}

func (c *FileHandler) Delete(ctx *gin.Context) {
	key := ctx.Param(constant.FILE_KEY)
	var svc service.FileService
	if err := svc.Delete(ctx, key); err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, nil)
}

func (c *FileHandler) Upload(ctx *gin.Context) {
	var svc service.FileService
	// 绑定 BizName/BizKey 参数到 FileService
	_ = ctx.ShouldBind(&svc)
	file, fh, err := ctx.Request.FormFile("file")
	if err != nil {
		ctx.Error(err)
		return
	}
	defer file.Close()
	params := bindUploadParams(ctx, fh)
	svc.BizName = params.BizName
	svc.BizKey = params.BizKey
	res, err := svc.Upload(ctx, file, fh, params)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, &FileRes{
		Url:  buildFileUrl(res.GetKey()),
		Name: res.Name,
		Size: res.Size,
		Key:  res.GetKey(),
		Md5:  res.Md5,
	})
}

// ImportURL 从远程 URL 导入文件（粘贴 URL / 网页复制图片）。
// 走与上传相同的 app/driver 上下文与 Upload 链路，因此去重、EXIF、衍生图处理一致。
func (c *FileHandler) ImportURL(ctx *gin.Context) {
	var params dto.ImportURLParams
	if err := ctx.ShouldBind(&params); err != nil {
		ctx.Error(err)
		return
	}
	var svc service.FileService
	file, err := svc.ImportFromURL(ctx, &params)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, &FileRes{
		Url:  buildFileUrl(file.GetKey()),
		Name: file.Name,
		Size: file.Size,
		Key:  file.GetKey(),
		Md5:  file.Md5,
		Mime: file.Mime,
	})
}

func bindUploadParams(ctx *gin.Context, fh *multipart.FileHeader) *dto.SaveFileParams {
	params := &dto.SaveFileParams{
		Name:    formValue(ctx, "name", fh.Filename),
		Size:    fh.Size,
		Mime:    formValue(ctx, "mime", fh.Header.Get("Content-Type")),
		BizName: formValue(ctx, "bizName", ""),
		BizKey:  formValue(ctx, "bizKey", ""),
	}
	params.Make = formValue(ctx, "make", "")
	params.Model = formValue(ctx, "model", "")
	params.LensModel = formValue(ctx, "lensModel", "")
	params.Software = formValue(ctx, "software", "")
	params.FNumber = formValue(ctx, "fNumber", "")
	params.ExposureTime = formValue(ctx, "exposureTime", "")
	params.ISO = formInt(ctx, "iso")
	params.FocalLength = formValue(ctx, "focalLength", "")
	params.DateTaken = formValue(ctx, "dateTaken", "")
	params.Latitude = formFloat(ctx, "latitude")
	params.Longitude = formFloat(ctx, "longitude")
	params.Altitude = formFloat(ctx, "altitude")
	params.ImgWidth = formInt(ctx, "imgWidth")
	params.ImgHeight = formInt(ctx, "imgHeight")
	return params
}

func formValue(ctx *gin.Context, key, fallback string) string {
	if v := ctx.PostForm(key); v != "" {
		return v
	}
	return fallback
}

func formInt(ctx *gin.Context, key string) int {
	v, _ := strconv.Atoi(ctx.PostForm(key))
	return v
}

func formFloat(ctx *gin.Context, key string) float64 {
	v, _ := strconv.ParseFloat(ctx.PostForm(key), 64)
	return v
}

func (c *FileHandler) Update(ctx *gin.Context) {
	key := ctx.Param(constant.FILE_KEY)
	var body struct {
		Remark string   `json:"remark"`
		Tags   []string `json:"tags"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		ctx.Error(err)
		return
	}
	if body.Tags == nil {
		body.Tags = []string{}
	}
	var svc service.FileService
	if err := svc.UpdateMeta(ctx, key, body.Remark, body.Tags); err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, nil)
}

func (c *FileHandler) AIRecognize(ctx *gin.Context) {
	key := ctx.Param(constant.FILE_KEY)
	fileUrl := buildFileUrl(key)
	var svc service.AIService
	result, err := svc.Recognize(ctx, fileUrl)
	if err != nil {
		ctx.Error(err)
		return
	}
	gowk.Success(ctx, gin.H{
		"tags":   result.Tags,
		"remark": result.Remark,
	})
}

func (c *FileHandler) Preview(ctx *gin.Context) {
	key := ctx.Param(constant.FILE_KEY)
	tp := ctx.GetString(constant.IMAGE_PROCESS_TYPE)
	var svc service.FileService
	size, mime, body, err := svc.Get(ctx, key, tp)
	if err != nil {
		ctx.Error(err)
		return
	}
	defer body.Close()
	ctx.DataFromReader(200, size, mime, body, nil)
}
