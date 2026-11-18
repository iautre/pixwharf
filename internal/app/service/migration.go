package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path"
	"sync"
	"time"

	"github.com/iautre/auth/pkg/authctx"
	"github.com/iautre/pixwharf/internal/pkg/constant"
	"github.com/iautre/pixwharf/internal/pkg/dto"
	"github.com/iautre/pixwharf/internal/pkg/filesystem"
	"github.com/iautre/pixwharf/internal/pkg/filesystem/driver"
	"github.com/iautre/pixwharf/internal/pkg/model"
	"github.com/iautre/pixwharf/internal/pkg/repository"
)

const (
	// 进度写库的节流：每处理多少个文件、或间隔多久写一次
	migrationProgressStep = 20
	migrationProgressGap  = 2 * time.Second
	// switch 模式抽样校验的对象数
	migrationSampleSize = 20
	// 失败明细最多保留条数，避免 jsonb 无限膨胀
	migrationMaxFailures = 200
	// 重建衍生图的并发数
	migrationProcessWorkers = 4
	// 重建衍生图时每隔多少个文件刷新一次提示
	migrationMessageStep = 50
)

// MigrationService 在存储驱动之间迁移文件。
//
// 迁移跑在后台协程里，HTTP 请求只负责建任务和返回任务 id；
// 一次迁移可能持续几分钟，同步跑在请求里会被网关/nginx 掐断。
type MigrationService struct{}

var (
	migrationMu      sync.Mutex
	migrationCancel  = make(map[uint64]context.CancelFunc)
	migrationRecover sync.Once
)

// Start 创建迁移任务并在后台执行，立即返回任务记录供前端轮询
func (s *MigrationService) Start(ctx context.Context, params *dto.MigrateParams) (*model.MigrationTask, error) {
	task, source, target, err := s.prepare(ctx, params)
	if err != nil {
		return nil, err
	}
	// 脱离请求生命周期，否则请求结束 ctx 取消会把任务带死
	go s.execute(task.Id, source, target, params)
	return task, nil
}

// Get 查任务详情（带归属校验）
func (s *MigrationService) Get(ctx context.Context, id uint64) (*model.MigrationTask, error) {
	uid, err := migrationUserId(ctx)
	if err != nil {
		return nil, err
	}
	task, err := repository.NewMigrationTaskRepository().GetById(ctx, id)
	if err != nil {
		return nil, err
	}
	if task.UserId != uid {
		return nil, errors.New("无权访问该任务")
	}
	return task, nil
}

// List 查当前用户的迁移记录，按时间倒序
func (s *MigrationService) List(ctx context.Context, limit int) ([]*model.MigrationTask, error) {
	uid, err := migrationUserId(ctx)
	if err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return repository.NewMigrationTaskRepository().ListByUserId(ctx, uid, limit)
}

// Cancel 取消进行中的任务；worker 会在下一个文件前退出并落 canceled
func (s *MigrationService) Cancel(ctx context.Context, id uint64) error {
	task, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if !task.IsRunning() {
		return errors.New("任务已结束，无需取消")
	}
	migrationMu.Lock()
	cancel, ok := migrationCancel[id]
	migrationMu.Unlock()
	if ok {
		cancel()
		return nil
	}
	// 内存里没有对应协程（进程重启前的残留），直接落终态
	return repository.NewMigrationTaskRepository().SetStatus(ctx, id, constant.MIGRATION_STATUS_CANCELED, "已取消")
}

// prepare 校验参数、检查互斥、做 switch 模式的抽样预检，并落任务记录
func (s *MigrationService) prepare(ctx context.Context, params *dto.MigrateParams) (*model.MigrationTask, *model.Driver, *model.Driver, error) {
	if params == nil {
		return nil, nil, nil, errors.New("缺少迁移参数")
	}
	if params.SourceDriverId == 0 || params.TargetDriverId == 0 {
		return nil, nil, nil, errors.New("源驱动和目标驱动均不能为空")
	}
	mode := params.ModeOrDefault()

	uid, err := migrationUserId(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	// 进程重启后残留的 pending/running 任务先收尾，避免互斥判断被卡死
	migrationRecover.Do(func() {
		if err := repository.NewMigrationTaskRepository().MarkInterrupted(context.Background()); err != nil {
			slog.WarnContext(ctx, "标记中断任务失败", "err", err)
		}
	})

	driverRepo := repository.NewDriverRepository()
	source, err := driverRepo.GetById(ctx, params.SourceDriverId)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("源驱动不存在: %w", err)
	}
	target, err := driverRepo.GetById(ctx, params.TargetDriverId)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("目标驱动不存在: %w", err)
	}
	if source.UserId != uid || target.UserId != uid {
		return nil, nil, nil, errors.New("无权访问该驱动")
	}
	if source.Id == target.Id && mode == constant.MIGRATION_MODE_SWITCH {
		return nil, nil, nil, errors.New("只切换指向时目标驱动不能是源驱动本身")
	}

	taskRepo := repository.NewMigrationTaskRepository()
	active, err := taskRepo.CountActiveBySource(ctx, source.Id)
	if err != nil {
		return nil, nil, nil, err
	}
	if active > 0 {
		return nil, nil, nil, errors.New("该驱动已有迁移任务进行中，请等待完成或先取消")
	}

	fileRepo := repository.NewFileRepository()
	total, err := fileRepo.CountByDriverId(ctx, source.Id)
	if err != nil {
		return nil, nil, nil, err
	}
	if total == 0 {
		return nil, nil, nil, errors.New("源驱动下没有可迁移的文件")
	}

	message := ""
	if mode == constant.MIGRATION_MODE_SWITCH {
		message, err = s.preflightSwitch(ctx, source, target, params)
		if err != nil {
			return nil, nil, nil, err
		}
	}

	task := &model.MigrationTask{
		UserId:         uid,
		SourceDriverId: source.Id,
		TargetDriverId: target.Id,
		Mode:           mode,
		DeleteSource:   params.DeleteSource && mode == constant.MIGRATION_MODE_COPY,
		KeepPath:       params.KeepOriginPath(),
		Force:          params.Force,
		Status:         constant.MIGRATION_STATUS_PENDING,
		Total:          int(total),
		Message:        message,
		Created:        nowTime(),
		Updated:        nowTime(),
	}
	if err := taskRepo.Create(ctx, task); err != nil {
		return nil, nil, nil, err
	}
	return task, source, target, nil
}

// preflightSwitch 在切换指向之前，对目标存储做抽样存在性检查。
//
// 用户「自行迁移」最常见的失误是数据还没同步完就切了指向，切完全站挂图。
// 抽样全部缺失时直接阻断，除非显式勾选强制。
func (s *MigrationService) preflightSwitch(ctx context.Context, source, target *model.Driver, params *dto.MigrateParams) (string, error) {
	fileRepo := repository.NewFileRepository()
	files, err := fileRepo.ListForMigration(ctx, source.Id)
	if err != nil {
		return "", fmt.Errorf("读取文件列表失败: %w", err)
	}
	if len(files) == 0 {
		return "", nil
	}
	dst, err := filesystem.NewFileSystem(target)
	if err != nil {
		return "", fmt.Errorf("初始化目标存储失败: %w", err)
	}

	n := min(len(files), migrationSampleSize)
	appRepo := repository.NewAppRepository()
	appCache := make(map[uint64]*model.App)
	missing := 0
	for i := 0; i < n; i++ {
		// 均匀取样，避免只检查到开头一段
		f := files[i*len(files)/n]
		targetPath := f.Path
		if !params.KeepOriginPath() {
			app, ok := appCache[f.AppId]
			if !ok {
				if app, err = appRepo.GetById(ctx, f.AppId); err == nil {
					appCache[f.AppId] = app
				}
			}
			if app != nil {
				targetPath = buildFilePath(buildStorageDir(target, app), f)
			}
		}
		exist, err := dst.Exist(ctx, targetPath)
		if err != nil || !exist {
			missing++
		}
	}

	if missing == n && !params.Force {
		return "", fmt.Errorf("目标存储抽样 %d 个文件全部不存在，疑似数据尚未同步；若确认已自行迁移，请勾选「强制切换」", n)
	}
	return fmt.Sprintf("抽样校验 %d 个，缺失 %d 个", n, missing), nil
}

// execute 后台执行迁移并落终态
func (s *MigrationService) execute(taskId uint64, source, target *model.Driver, params *dto.MigrateParams) {
	ctx, cancel := context.WithCancel(context.Background())
	migrationMu.Lock()
	migrationCancel[taskId] = cancel
	migrationMu.Unlock()
	defer func() {
		cancel()
		migrationMu.Lock()
		delete(migrationCancel, taskId)
		migrationMu.Unlock()
		if r := recover(); r != nil {
			slog.ErrorContext(ctx, "迁移协程 panic", "taskId", taskId, "err", r)
			_ = repository.NewMigrationTaskRepository().SetStatus(ctx, taskId, constant.MIGRATION_STATUS_FAILED,
				fmt.Sprintf("迁移异常中断: %v", r))
		}
	}()

	repo := repository.NewMigrationTaskRepository()
	if err := repo.SetStatus(ctx, taskId, constant.MIGRATION_STATUS_RUNNING, "开始迁移"); err != nil {
		slog.ErrorContext(ctx, "更新任务状态失败", "taskId", taskId, "err", err)
	}

	out := &migrationOutcome{}
	task, err := repo.GetById(ctx, taskId)
	if err != nil {
		slog.ErrorContext(ctx, "读取任务失败", "taskId", taskId, "err", err)
		return
	}
	out.Total = task.Total

	moveErr := s.move(ctx, taskId, source, target, params, out)

	task.Done, task.Skipped, task.Failed = out.Done, out.Skipped, out.Failed
	task.Failures = out.Failures
	task.Status = constant.MIGRATION_STATUS_SUCCESS
	task.Message = fmt.Sprintf("迁移完成：成功 %d，跳过 %d，失败 %d", out.Done, out.Skipped, out.Failed)
	switch {
	case ctx.Err() != nil:
		task.Status = constant.MIGRATION_STATUS_CANCELED
		task.Message = fmt.Sprintf("已取消：成功 %d，跳过 %d，失败 %d", out.Done, out.Skipped, out.Failed)
	case moveErr != nil:
		task.Status = constant.MIGRATION_STATUS_FAILED
		task.Message = moveErr.Error()
	}
	if out.Note != "" {
		task.Message += "；" + out.Note
	}
	if err := repo.Finish(ctx, task); err != nil {
		slog.ErrorContext(ctx, "写入迁移结果失败", "taskId", taskId, "err", err)
	}
}

type migrationOutcome struct {
	Total    int
	Done     int
	Skipped  int
	Failed   int
	Note     string
	Failures []*model.MigrationFailure
}

func (o *migrationOutcome) fail(file *model.File, err error) {
	o.Failed++
	if len(o.Failures) >= migrationMaxFailures {
		return
	}
	o.Failures = append(o.Failures, &model.MigrationFailure{
		FileId: file.Id,
		Key:    file.Key,
		Path:   file.Path,
		Error:  err.Error(),
	})
}

// move 按模式执行主体逻辑：copy 先搬对象再改指向，switch 只改指向
func (s *MigrationService) move(ctx context.Context, taskId uint64, source, target *model.Driver, params *dto.MigrateParams, out *migrationOutcome) error {
	mode := params.ModeOrDefault()
	fileRepo := repository.NewFileRepository()
	taskRepo := repository.NewMigrationTaskRepository()

	files, err := fileRepo.ListForMigration(ctx, source.Id)
	if err != nil {
		return fmt.Errorf("读取文件列表失败: %w", err)
	}
	out.Total = len(files)

	var srcFS, dstFS driver.Handler
	if mode == constant.MIGRATION_MODE_COPY {
		if srcFS, err = filesystem.NewFileSystem(source); err != nil {
			return fmt.Errorf("初始化源存储失败: %w", err)
		}
		if dstFS, err = filesystem.NewFileSystem(target); err != nil {
			return fmt.Errorf("初始化目标存储失败: %w", err)
		}
	}

	appRepo := repository.NewAppRepository()
	appCache := make(map[uint64]*model.App)
	moved := make([]*model.File, 0, len(files))
	lastFlush := time.Now()
	sinceFlush := 0

	flush := func(force bool) {
		if !force && sinceFlush < migrationProgressStep && time.Since(lastFlush) < migrationProgressGap {
			return
		}
		if err := taskRepo.UpdateProgress(ctx, taskId, out.Done, out.Skipped, out.Failed, out.Total); err != nil {
			slog.WarnContext(ctx, "刷新迁移进度失败", "taskId", taskId, "err", err)
		}
		lastFlush = time.Now()
		sinceFlush = 0
	}

	for _, f := range files {
		if ctx.Err() != nil {
			flush(true)
			return nil
		}

		newDir, newPath := f.Dir, f.Path
		if mode == constant.MIGRATION_MODE_COPY || !params.KeepOriginPath() {
			app, err := migrationApp(ctx, appRepo, appCache, f.AppId)
			if err != nil {
				out.fail(f, fmt.Errorf("加载应用失败: %w", err))
				sinceFlush++
				flush(false)
				continue
			}
			newDir = buildStorageDir(target, app)
			newPath = buildFilePath(newDir, f)
		}

		if source.Id == target.Id && newPath == f.Path {
			out.Skipped++
			sinceFlush++
			flush(false)
			continue
		}

		// 删源需要衍生图路径，必须在写库前取出来（写库后会清掉 process 记录）
		var oldProcess map[string]*model.Process
		if mode == constant.MIGRATION_MODE_COPY && params.DeleteSource {
			if full, e := fileRepo.GetById(ctx, f.Id); e == nil {
				oldProcess = full.Process
			}
		}

		if mode == constant.MIGRATION_MODE_COPY {
			if err := s.copyObject(ctx, srcFS, dstFS, f.Path, newPath); err != nil {
				out.fail(f, err)
				sinceFlush++
				flush(false)
				continue
			}
		}

		if err := fileRepo.UpdateStorage(ctx, f.Id, target.Id, newDir, newPath); err != nil {
			out.fail(f, fmt.Errorf("更新数据库失败: %w", err))
			sinceFlush++
			flush(false)
			continue
		}

		if mode == constant.MIGRATION_MODE_COPY {
			if params.DeleteSource {
				s.deleteSource(ctx, srcFS, f.Path, oldProcess)
			}
			if err := fileRepo.DeleteProcesses(ctx, f.Id); err != nil {
				slog.WarnContext(ctx, "清理衍生记录失败", "fileId", f.Id, "err", err)
			}
		}

		f.DriverId = target.Id
		f.Dir = newDir
		f.Path = newPath
		moved = append(moved, f)
		out.Done++
		sinceFlush++
		flush(false)
	}
	flush(true)

	// 换存储后原有的 webp 衍生对象不在目标存储里，需要重建
	if mode == constant.MIGRATION_MODE_COPY && len(moved) > 0 && target.Provider != constant.DRIVER_PROVIDER_LOCAL {
		rebuilt, err := s.rebuildProcess(ctx, taskId, moved, taskRepo)
		if err != nil {
			return err
		}
		if rebuilt < len(moved) {
			out.Note = fmt.Sprintf("衍生图重建 %d/%d", rebuilt, len(moved))
		}
	}
	return nil
}

// rebuildProcess 在目标存储重新生成衍生图（webp）。
//
// 不走 FileService.ProcessByType 的队列：那个队列容量 100，满了直接丢弃，
// 大批量迁移会静默丢图。这里用固定并发直接同步处理，进度可数。
func (s *MigrationService) rebuildProcess(ctx context.Context, taskId uint64, files []*model.File, taskRepo repository.MigrationTaskRepository) (int, error) {
	var (
		wg      sync.WaitGroup
		svc     ProcessService
		sem     = make(chan struct{}, migrationProcessWorkers)
		done    = make(chan struct{})
		mu      sync.Mutex
		success int
		count   int
	)

	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				mu.Lock()
				c, t := count, len(files)
				mu.Unlock()
				_ = taskRepo.UpdateMessage(ctx, taskId, fmt.Sprintf("已改写指向，正在重建衍生图 %d/%d", c, t))
			}
		}
	}()

	for _, f := range files {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(f *model.File) {
			defer wg.Done()
			defer func() { <-sem }()
			okAll := true
			for tp := range constant.PROCESS_TYPE {
				if tp == constant.DEFAULT_IMAGE_PROCESS_TYPE {
					continue
				}
				if err := svc.Process(ctx, f.Id, tp, true); err != nil {
					okAll = false
					slog.WarnContext(ctx, "重建衍生图失败", "fileId", f.Id, "type", tp, "err", err)
				}
			}
			mu.Lock()
			count++
			if okAll {
				success++
			}
			mu.Unlock()
		}(f)
	}
	wg.Wait()
	close(done)
	return success, nil
}

// copyObject 从源存储读取并写入目标存储；目标已存在视为已完成（支持重跑续传）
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

// deleteSource 删除源主对象及其衍生图（best-effort，失败只记日志）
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

// migrationApp 带缓存地取应用配置，避免每个文件都查库
func migrationApp(ctx context.Context, repo repository.AppRepository, cache map[uint64]*model.App, appId uint64) (*model.App, error) {
	if app, ok := cache[appId]; ok {
		return app, nil
	}
	app, err := repo.GetById(ctx, appId)
	if err != nil {
		return nil, err
	}
	cache[appId] = app
	return app, nil
}

// migrationUserId 取当前登录用户 id
func migrationUserId(ctx context.Context) (uint64, error) {
	user, ok := ctx.Value(authctx.ContextUserKey).(*authctx.User)
	if !ok || user == nil {
		return 0, errors.New("未登录")
	}
	return uint64(user.Id), nil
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
