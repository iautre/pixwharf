package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/iautre/pixwharf/internal/pkg/dto"
	"github.com/iautre/pixwharf/internal/pkg/model"
)

// importMaxBytes 与 HTTP 上传的 50MB 上限保持一致。
const importMaxBytes int64 = 50 << 20

// urlFile 给 bytes.Reader 补上 multipart.File 需要的 Close。
type urlFile struct{ *bytes.Reader }

func (urlFile) Close() error { return nil }

var importHTTPClient = &http.Client{
	Timeout: 30 * time.Second,
}

// ImportFromURL 从远程 http(s) URL 下载文件并走与上传完全相同的 FileService.Upload 链路。
// 调用方需保证 context 已注入 app 与 driver（由 CheckUserApp/CheckDriver 中间件完成）。
func (s *FileService) ImportFromURL(ctx context.Context, params *dto.ImportURLParams) (*model.File, error) {
	if params == nil || strings.TrimSpace(params.URL) == "" {
		return nil, fmt.Errorf("缺少 url")
	}

	u, err := url.Parse(strings.TrimSpace(params.URL))
	if err != nil {
		return nil, fmt.Errorf("url 解析失败: %w", err)
	}
	// 只放行 http/https，避免 file:// / gopher:// 等被用于读服务端资源。
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("仅支持 http/https 地址")
	}
	if u.Host == "" {
		return nil, fmt.Errorf("url 缺少主机")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	// 部分站点会拒绝无 UA 的请求，伪装成普通浏览器。
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; pixwharf/1.0; +https://github.com/iautre/pixwharf)")

	resp, err := importHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("下载失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("下载失败: HTTP %d", resp.StatusCode)
	}

	// 多读 1 字节用于判断是否超限，避免把超大对象整个读进内存。
	data, err := io.ReadAll(io.LimitReader(resp.Body, importMaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("读取远程文件失败: %w", err)
	}
	if int64(len(data)) > importMaxBytes {
		return nil, fmt.Errorf("远程文件超过 %d MB 上限", importMaxBytes>>20)
	}

	mimeType := strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0])
	if mimeType == "" || mimeType == "application/octet-stream" {
		mimeType = http.DetectContentType(data)
	}

	name := importFileName(params.Name, resp.Header.Get("Content-Disposition"), u.Path, mimeType)

	header := make(textproto.MIMEHeader)
	header.Set("Content-Type", mimeType)
	fh := &multipart.FileHeader{
		Filename: name,
		Size:     int64(len(data)),
		Header:   header,
	}
	uploadParams := &dto.SaveFileParams{Name: name, Size: fh.Size, Mime: mimeType}
	return s.Upload(ctx, urlFile{bytes.NewReader(data)}, fh, uploadParams)
}

// importFileName 依次尝试：调用方指定名、Content-Disposition、URL 路径，最后按 MIME 兜底。
func importFileName(prefer, disposition, urlPath, mimeType string) string {
	if prefer = strings.TrimSpace(prefer); prefer != "" {
		return path.Base(prefer)
	}
	if disposition != "" {
		if _, p, err := mime.ParseMediaType(disposition); err == nil {
			if fn := strings.TrimSpace(p["filename"]); fn != "" {
				return path.Base(fn)
			}
		}
	}
	if base := path.Base(urlPath); base != "." && base != "/" && base != "" {
		if decoded, err := url.PathUnescape(base); err == nil {
			return decoded
		}
		return base
	}
	exts, _ := mime.ExtensionsByType(mimeType)
	ext := ".jpg"
	if len(exts) > 0 {
		ext = exts[0]
	}
	return "url-" + time.Now().Format("20060102-150405") + ext
}
