package local

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/iautre/imgcloud/internal/pkg/model"
)

// Driver stores files on the local filesystem. Object paths are always
// relative to root, and are validated to prevent escaping the configured dir.
type Driver struct {
	root string
}

func NewDriver(m *model.Driver) (*Driver, error) {
	root := strings.TrimSpace(m.Dir)
	if root == "" {
		return nil, errors.New("本地存储目录不能为空")
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(absRoot, 0o755); err != nil {
		return nil, err
	}
	return &Driver{root: absRoot}, nil
}

func (d *Driver) Put(ctx context.Context, path string, file io.Reader) error {
	target, err := d.fullPath(path)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	out, err := os.Create(target)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, file)
	return err
}

func (d *Driver) Delete(ctx context.Context, files []string) error {
	for _, file := range files {
		if err := d.Move(ctx, file, filepath.Join("deleted", file)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

func (d *Driver) Process(ctx context.Context, source, target, style string) (*model.Process, error) {
	return nil, errors.New("本地存储不支持图片衍生处理")
}

func (d *Driver) Exist(ctx context.Context, path string) (bool, error) {
	target, err := d.fullPath(path)
	if err != nil {
		return false, err
	}
	_, err = os.Stat(target)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func (d *Driver) GetFileInfo(ctx context.Context, path string) (*model.FileInfo, error) {
	target, err := d.fullPath(path)
	if err != nil {
		return nil, err
	}
	stat, err := os.Stat(target)
	if err != nil {
		return nil, err
	}
	mimeType := mime.TypeByExtension(filepath.Ext(target))
	if mimeType == "" {
		mimeType = "application/octet-stream"
		f, err := os.Open(target)
		if err == nil {
			defer f.Close()
			buf := make([]byte, 512)
			n, _ := f.Read(buf)
			if n > 0 {
				mimeType = http.DetectContentType(buf[:n])
			}
		}
	}
	return &model.FileInfo{
		Size: stat.Size(),
		Mime: mimeType,
	}, nil
}

func (d *Driver) Move(ctx context.Context, source, target string) error {
	sourcePath, err := d.fullPath(source)
	if err != nil {
		return err
	}
	targetPath, err := d.fullPath(target)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return err
	}
	if err := os.Rename(sourcePath, targetPath); err == nil {
		return nil
	}
	in, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(targetPath)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Remove(sourcePath)
}

func (d *Driver) GetSTS(ctx context.Context) (*model.STS, error) {
	return &model.STS{}, nil
}

func (d *Driver) Get(ctx context.Context, path string) (io.ReadCloser, error) {
	target, err := d.fullPath(path)
	if err != nil {
		return nil, err
	}
	return os.Open(target)
}

func (d *Driver) fullPath(path string) (string, error) {
	clean := filepath.Clean(strings.TrimPrefix(path, "/"))
	if clean == "." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || clean == ".." || filepath.IsAbs(clean) {
		return "", errors.New("非法文件路径")
	}
	target := filepath.Join(d.root, clean)
	rel, err := filepath.Rel(d.root, target)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errors.New("非法文件路径")
	}
	return target, nil
}
