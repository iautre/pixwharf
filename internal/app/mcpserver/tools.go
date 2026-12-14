package mcpserver

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"strings"

	"github.com/iautre/auth/pkg/authctx"
	"github.com/iautre/pixwharf/internal/app/service"
	"github.com/iautre/pixwharf/internal/pkg/constant"
	"github.com/iautre/pixwharf/internal/pkg/dto"
	"github.com/iautre/pixwharf/internal/pkg/model"
	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

// jsonOut 是各 tool 的统一输出：把 service 返回值序列化成 JSON 放入 data。
type jsonOut struct {
	Data json.RawMessage `json:"data" jsonschema:"接口返回 JSON"`
}

func wrap(v any) (jsonOut, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return jsonOut{}, fmt.Errorf("序列化失败: %w", err)
	}
	return jsonOut{Data: b}, nil
}

// currentUserId 从 MCP 请求透传的 context 里取登录用户 ID。
func currentUserId(ctx context.Context) (uint64, error) {
	user, _ := ctx.Value(authctx.ContextUserKey).(*authctx.User)
	if user == nil || user.Id == 0 {
		return 0, fmt.Errorf("未获取到登录用户，请通过 Bearer token 访问 /mcp")
	}
	return uint64(user.Id), nil
}

// fileURL 构造站内文件外链，与 HTTP 的 buildFileUrl 口径一致。
func fileURL(key string) string {
	domain := strings.TrimRight(os.Getenv("SERVER_DOMAIN"), "/")
	if domain == "" {
		domain = "http://localhost:8080"
	}
	return fmt.Sprintf("%s/%s/1", domain, key)
}

func (s *Server) listApps(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, jsonOut, error) {
	var svc service.AppService
	res, err := svc.List(ctx)
	if err != nil {
		return nil, jsonOut{}, err
	}
	out, err := wrap(res)
	return nil, out, err
}

func (s *Server) listDrivers(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, jsonOut, error) {
	var svc service.DriverService
	res, err := svc.List(ctx)
	if err != nil {
		return nil, jsonOut{}, err
	}
	out, err := wrap(res)
	return nil, out, err
}

func (s *Server) listFiles(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, jsonOut, error) {
	var svc service.FileService
	res, err := svc.All(ctx)
	if err != nil {
		return nil, jsonOut{}, err
	}
	out, err := wrap(res)
	return nil, out, err
}

type fileInfoIn struct {
	Key string `json:"key" jsonschema:"文件 key"`
}

func (s *Server) fileInfo(ctx context.Context, _ *mcp.CallToolRequest, in fileInfoIn) (*mcp.CallToolResult, jsonOut, error) {
	if in.Key == "" {
		return nil, jsonOut{}, fmt.Errorf("缺少 key")
	}
	var svc service.FileService
	res, err := svc.GetInfo(ctx, in.Key)
	if err != nil {
		return nil, jsonOut{}, err
	}
	out, err := wrap(res)
	return nil, out, err
}

// ---- 文件查询：分页搜索与外链 ----

type searchFilesIn struct {
	Page int    `json:"page" jsonschema:"页码，从 1 开始"`
	Size int    `json:"size" jsonschema:"每页条数，最大 100"`
	Q    string `json:"q" jsonschema:"文件名模糊搜索"`
	Tag  string `json:"tag" jsonschema:"标签精确筛选"`
}

type fileListOut struct {
	Items []*model.File `json:"items"`
	Total int64         `json:"total"`
}

func (s *Server) searchFiles(ctx context.Context, _ *mcp.CallToolRequest, in searchFilesIn) (*mcp.CallToolResult, jsonOut, error) {
	var svc service.FileService
	files, total, err := svc.List(ctx, dto.FileListQuery{
		Page: in.Page, Size: in.Size, Q: in.Q, Tag: in.Tag,
	})
	if err != nil {
		return nil, jsonOut{}, err
	}
	out, err := wrap(fileListOut{Items: files, Total: total})
	return nil, out, err
}

type fileURLOut struct {
	Key      string `json:"key"`
	URL      string `json:"url"`
	ThumbURL string `json:"thumbUrl"`
}

func (s *Server) getFileURL(ctx context.Context, _ *mcp.CallToolRequest, in fileInfoIn) (*mcp.CallToolResult, jsonOut, error) {
	if in.Key == "" {
		return nil, jsonOut{}, fmt.Errorf("缺少 key")
	}
	var svc service.FileService
	if _, err := svc.GetInfo(ctx, in.Key); err != nil {
		return nil, jsonOut{}, err
	}
	url := fileURL(in.Key)
	out, err := wrap(fileURLOut{Key: in.Key, URL: url, ThumbURL: url + "?w=400"})
	return nil, out, err
}

// ---- 读取文件内容 ----

const maxReadBytes = 8 << 20 // 单次读取上限 8MB，避免把大文件塞进模型上下文

type readFileIn struct {
	Key      string `json:"key" jsonschema:"文件 key"`
	MaxBytes int    `json:"maxBytes" jsonschema:"最多读取字节数，默认 8MB，上限 8MB"`
}

type fileContentOut struct {
	Key      string `json:"key"`
	Mime     string `json:"mime"`
	Size     int64  `json:"size"`
	Bytes    int    `json:"bytes"`
	Text     string `json:"text,omitempty"`
	Base64   string `json:"base64,omitempty"`
	Oversize bool   `json:"oversize,omitempty"`
}

func (s *Server) readFile(ctx context.Context, _ *mcp.CallToolRequest, in readFileIn) (*mcp.CallToolResult, jsonOut, error) {
	if in.Key == "" {
		return nil, jsonOut{}, fmt.Errorf("缺少 key")
	}
	limit := in.MaxBytes
	if limit <= 0 || limit > maxReadBytes {
		limit = maxReadBytes
	}
	var svc service.FileService
	size, mimeType, body, err := svc.Get(ctx, in.Key, constant.DEFAULT_IMAGE_PROCESS_TYPE)
	if err != nil {
		return nil, jsonOut{}, err
	}
	defer body.Close()

	data, err := io.ReadAll(io.LimitReader(body, int64(limit)+1))
	if err != nil {
		return nil, jsonOut{}, err
	}
	oversize := len(data) > limit
	if oversize {
		data = data[:limit]
	}

	outData := fileContentOut{Key: in.Key, Mime: mimeType, Size: size, Bytes: len(data), Oversize: oversize}

	// 图片直接作为 image content 返回，客户端能直接看到；其余按需返回文本或 base64。
	if strings.HasPrefix(mimeType, "image/") && !oversize {
		out, err := wrap(outData)
		if err != nil {
			return nil, jsonOut{}, err
		}
		return &mcp.CallToolResult{Content: []mcp.Content{
			&mcp.ImageContent{Data: data, MIMEType: mimeType},
		}}, out, nil
	}
	if isTextMime(mimeType) && !oversize {
		outData.Text = string(data)
		out, err := wrap(outData)
		if err != nil {
			return nil, jsonOut{}, err
		}
		return &mcp.CallToolResult{Content: []mcp.Content{
			&mcp.TextContent{Text: outData.Text},
		}}, out, nil
	}
	if !oversize {
		outData.Base64 = base64.StdEncoding.EncodeToString(data)
	}
	out, err := wrap(outData)
	return nil, out, err
}

func isTextMime(m string) bool {
	m = strings.ToLower(strings.TrimSpace(strings.Split(m, ";")[0]))
	return strings.HasPrefix(m, "text/") ||
		m == "application/json" || m == "application/xml" ||
		m == "application/javascript" || m == "application/x-yaml"
}

// ---- 上传文件 ----

const maxUploadBytes = 8 << 20 // MCP 走 JSON/base64，比 HTTP 的 50MB 收紧，避免单个请求过大

type uploadFileIn struct {
	Name    string `json:"name" jsonschema:"文件名"`
	Content string `json:"content" jsonschema:"文件内容，base64 编码"`
	Mime    string `json:"mime" jsonschema:"MIME 类型，可选，默认按文件头探测"`
}

// readerFile 给 bytes.Reader 补上 multipart.File 需要的 Close。
type readerFile struct{ *bytes.Reader }

func (readerFile) Close() error { return nil }

type fileResOut struct {
	Key  string `json:"key"`
	URL  string `json:"url"`
	Name string `json:"name"`
	Size int64  `json:"size"`
	Md5  string `json:"md5"`
}

func (s *Server) uploadFile(ctx context.Context, _ *mcp.CallToolRequest, in uploadFileIn) (*mcp.CallToolResult, jsonOut, error) {
	if in.Name == "" {
		return nil, jsonOut{}, fmt.Errorf("缺少文件名 name")
	}
	if in.Content == "" {
		return nil, jsonOut{}, fmt.Errorf("缺少文件内容 content（base64）")
	}
	data, err := base64.StdEncoding.DecodeString(in.Content)
	if err != nil {
		return nil, jsonOut{}, fmt.Errorf("content 不是合法的 base64: %w", err)
	}
	if len(data) == 0 {
		return nil, jsonOut{}, fmt.Errorf("文件内容为空")
	}
	if len(data) > maxUploadBytes {
		return nil, jsonOut{}, fmt.Errorf("文件超过 %d 字节上限，请改用控制台或外部系统接口上传", maxUploadBytes)
	}

	userId, err := currentUserId(ctx)
	if err != nil {
		return nil, jsonOut{}, err
	}

	// service.Upload 依赖 app/driver 上下文（HTTP 由 middleware 注入），这里按当前用户补齐。
	var appSvc service.AppService
	app, err := appSvc.EnsureDefaultApp(ctx, userId)
	if err != nil {
		return nil, jsonOut{}, fmt.Errorf("获取默认应用失败: %w", err)
	}
	if app.DriverId == 0 {
		return nil, jsonOut{}, fmt.Errorf("默认应用尚未绑定存储驱动，请先在控制台配置")
	}
	var driverSvc service.DriverService
	driver, err := driverSvc.GetById(ctx, app.DriverId)
	if err != nil {
		return nil, jsonOut{}, fmt.Errorf("获取存储驱动失败: %w", err)
	}
	fileCtx := context.WithValue(ctx, constant.CONTEXT_APP_KEY, app)
	fileCtx = context.WithValue(fileCtx, constant.CONTEXT_DRIVER_KEY, driver)

	mimeType := in.Mime
	if mimeType == "" {
		mimeType = http.DetectContentType(data)
	}
	header := make(textproto.MIMEHeader)
	header.Set("Content-Type", mimeType)
	fh := &multipart.FileHeader{Filename: in.Name, Size: int64(len(data)), Header: header}
	params := &dto.SaveFileParams{Name: in.Name, Size: int64(len(data)), Mime: mimeType}

	var fileSvc service.FileService
	file, err := fileSvc.Upload(fileCtx, readerFile{bytes.NewReader(data)}, fh, params)
	if err != nil {
		return nil, jsonOut{}, err
	}
	out, err := wrap(fileResOut{
		Key: file.GetKey(), URL: fileURL(file.GetKey()),
		Name: file.Name, Size: file.Size, Md5: file.Md5,
	})
	return nil, out, err
}

// ---- 更新与删除 ----

type updateFileIn struct {
	Key    string   `json:"key" jsonschema:"文件 key"`
	Remark string   `json:"remark" jsonschema:"备注"`
	Tags   []string `json:"tags" jsonschema:"标签列表"`
}

func (s *Server) updateFile(ctx context.Context, _ *mcp.CallToolRequest, in updateFileIn) (*mcp.CallToolResult, jsonOut, error) {
	if in.Key == "" {
		return nil, jsonOut{}, fmt.Errorf("缺少 key")
	}
	var svc service.FileService
	if err := svc.UpdateMeta(ctx, in.Key, in.Remark, in.Tags); err != nil {
		return nil, jsonOut{}, err
	}
	out, err := wrap(map[string]any{"key": in.Key, "remark": in.Remark, "tags": in.Tags})
	return nil, out, err
}

func (s *Server) deleteFile(ctx context.Context, _ *mcp.CallToolRequest, in fileInfoIn) (*mcp.CallToolResult, jsonOut, error) {
	if in.Key == "" {
		return nil, jsonOut{}, fmt.Errorf("缺少 key")
	}
	var svc service.FileService
	if err := svc.Delete(ctx, in.Key); err != nil {
		return nil, jsonOut{}, err
	}
	out, err := wrap(map[string]any{"key": in.Key, "deleted": true})
	return nil, out, err
}

type recognizeOut struct {
	Tags   []string `json:"tags"`
	Remark string   `json:"remark"`
}

func (s *Server) recognizeFile(ctx context.Context, _ *mcp.CallToolRequest, in fileInfoIn) (*mcp.CallToolResult, jsonOut, error) {
	if in.Key == "" {
		return nil, jsonOut{}, fmt.Errorf("缺少 key")
	}
	var svc service.AIService
	result, err := svc.Recognize(ctx, fileURL(in.Key))
	if err != nil {
		return nil, jsonOut{}, err
	}
	out, err := wrap(recognizeOut{Tags: result.Tags, Remark: result.Remark})
	return nil, out, err
}
