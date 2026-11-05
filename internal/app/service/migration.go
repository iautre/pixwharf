package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path"

	auth "github.com/iautre/auth/pkg/embed"
	"github.com/iautre/pixwharf/internal/pkg/constant"
	"github.com/iautre/pixwharf/internal/pkg/dto"
	"github.com/iautre/pixwharf/internal/pkg/filesystem"
	"github.com/iautre/pixwharf/internal/pkg/filesystem/driver"
	"github.com/iautre/pixwharf/internal/pkg/model"
	"github.com/iautre/pixwharf/internal/pkg/repository"
)

// MigrationService 在不同存储驱动之间迁移文件
type MigrationService struct{}

// Migrate 将 sourceDriverId 下所有未删除文件迁移到 targetDriverId
// 支持 OSS / COS / local 之间任意方向迁移
func (s *MigrationService) Migrate(ctx context.Context, params *dto.MigrateParams) (*dto.MigrationResult, error) {
	if params == nil {
		return nil, errors.New("缺少迁移参数")
	}
	if params.SourceDriverId == 0 || params.TargetDriverId == 0 {
		return nil, errors.New("源驱动和目标驱动均不能为空")
	}

	user := ctx.Value(auth.ContextUserKey).(*auth.User)
	driverRepo := repository.NewDriverRepository()
	source, err := driverRepo.GetById(ctx, params.SourceDriverId)
	if err != nil {
		return nil, fmt.Errorf("源驱动不存在: %w", err)
	}
	target, err := driverRepo.GetById(ctx, params.TargetDriverId)
	if err != nil {
		return nil, fmt.Errorf("目标驱动不存在: %w", err)
	}
	if source.UserId != uint64(user.Id) || target.UserId != uint64(user.Id) {
		return nil, errors.New("无权访问该驱动")
	}

	srcFS, err := filesystem.NewFileSystem(source)
	if err != nil {
		return nil, fmt.Errorf("初始化源存储失败: %w", err)
	}
	dstFS, err := filesystem.NewFileSystem(target)
	if err != nil {
		return nil, fmt.Errorf("初始化目标存储失败: %w", err)
	}

	fileRepo := repository.NewFileRepository()
	files, err := fileRepo.ListByDriverId(ctx, source.Id)
	if err != nil {
		return nil, err
	}

	appRepo := repository.NewAppRepository()
	appCache := make(map[uint64]*model.App)

	result := &dto.MigrationResult{Total: len(files)}
	for _, file := range files {
		app, ok := appCache[file.AppId]
		if !ok {
			app, err = appRepo.GetById(ctx, file.AppId)
			if err != nil {
				result.Failed++
				result.Failures = append(result.Failures, &dto.MigrationFailure{
					FileId: file.Id, Key: file.Key, Path: file.Path,
					Error: fmt.Sprintf("加载应用失败: %v", err),
				})
				continue
			}
			appCache[file.AppId] = app
		}

		newDir := buildStorageDir(target, app)
		newPath := buildFilePath(newDir, file)

		if source.Id == target.Id && newPath == file.Path {
			result.Skipped++
			continue
		}

		if err := s.copyObject(ctx, srcFS, dstFS, file.Path, newPath); err != nil {
			result.Failed++
			result.Failures = append(result.Failures, &dto.MigrationFailure{
				FileId: file.Id, Key: file.Key, Path: file.Path,
				Error: err.Error(),
			})
			continue
		}

		oldPath := file.Path
		oldDriverId := file.DriverId
		if err := fileRepo.DeleteProcesses(ctx, file.Id); err != nil {
			slog.WarnContext(ctx, "清理衍生记录失败", "fileId", file.Id, "err", err)
		}
		if err := fileRepo.UpdateStorage(ctx, file.Id, target.Id, newDir, newPath); err != nil {
			result.Failed++
			result.Failures = append(result.Failures, &dto.MigrationFailure{
				FileId: file.Id, Key: file.Key, Path: oldPath,
				Error: fmt.Sprintf("更新数据库失败: %v", err),
			})
			continue
		}

		if params.DeleteSource && oldDriverId == source.Id {
			s.deleteSource(ctx, srcFS, oldPath, file.Process)
		}

		file.DriverId = target.Id
		file.Dir = newDir
		file.Path = newPath
		file.Process = make(map[string]*model.Process)
		(&FileService{}).ProcessByType(ctx, file)

		result.Migrated++
	}

	return result, nil
}

// copyObject 从源存储读取并写入目标存储；若目标已存在视为已迁移
func (s *MigrationService) copyObject(ctx context.Context, src, dst driver.Handler, srcPath, dstPath string) error {
	exist, err := dst.Exist(ctx, dstPath)
	if err == nil && exist {
		return nil
	}
	body, err := src.Get(ctx, srcPath)
	if err != nil {
		return fmt.Errorf("读取源文件失败: %w", err)
	}
	defer body.Close()
	if err := dst.Put(ctx, dstPath, body); err != nil {
		return fmt.Errorf("写入目标存储失败: %w", err)
	}
	return nil
}

// deleteSource 删除源主对象及其衍生图（best-effort，不影响迁移结果）
func (s *MigrationService) deleteSource(ctx context.Context, src driver.Handler, srcPath string, processes map[string]*model.Process) {
	paths := []string{srcPath}
	for _, p := range processes {
		if p != nil && p.Path != "" {
			paths = append(paths, p.Path)
		}
	}
	if err := src.Delete(ctx, paths); err != nil {
		slog.WarnContext(ctx, "删除源对象失败", "path", srcPath, "err", err)
	}
}

// buildStorageDir 与 FileService.storageDir 保持一致，避免循环依赖单独抽出
func buildStorageDir(d *model.Driver, app *model.App) string {
	if d.Provider == constant.DRIVER_PROVIDER_LOCAL {
		return app.Dir
	}
	return path.Join(d.Dir, app.Dir)
}

// buildFilePath 根据文件创建时间和 MD5 重建目标路径，与 model.NewFile 一致
func buildFilePath(dir string, file *model.File) string {
	year := "0000"
	month := "01"
	if file.Created != nil {
		year = file.Created.Format("2006")
		month = file.Created.Format("01")
	}
	return path.Join(dir, year, month, fmt.Sprintf("%s%s", file.Md5, file.Ext))
}
