// Package store 是 pixwharf 唯一的数据访问入口。
//
// pixwharf 同时支持 PostgreSQL 与 SQLite：gowk 按 DATABASE_DRIVER / DATABASE_DSN 选定驱动，
// 这里按驱动把 internal/db（sqlc + pgx 生成）或 internal/dbsqlite（sqlc + database/sql 生成）
// 包成同一套方法。两套生成代码的字段类型被 sqlc overrides 对齐到 pgtype，所以业务层
// 看到的仍然是 db.File / db.InsertFileParams 这些原有类型，不需要感知后端。
package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/iautre/gowk"
	"github.com/iautre/pixwharf/internal/db"
	"github.com/iautre/pixwharf/internal/dbsqlite"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Queries 是两种后端共用的查询入口，同一时刻只有一个字段非空。
type Queries struct {
	pg   *db.Queries
	lite *dbsqlite.Queries
	pgTx pgx.Tx
}

// From 按当前驱动返回查询入口；数据库不可用时返回 nil。
func From(ctx context.Context) *Queries {
	if pool := gowk.DB(ctx); pool != nil {
		return &Queries{pg: db.New(pool)}
	}
	write, read := gowk.SQLite(ctx), gowk.SQLiteRead(ctx)
	if write == nil || read == nil {
		return nil
	}
	return &Queries{lite: dbsqlite.New(sqliteRouter{write: write, read: read})}
}

// sqliteRouter 把 sqlc 生成的 database/sql 调用分发到 gowk 的读写分离句柄：
// 只读语句走读池（WAL 下并发），其余走单连接写句柄（天然串行）。
type sqliteRouter struct {
	write *sql.DB
	read  *sql.DB
}

func (r sqliteRouter) pick(query string) *sql.DB {
	if isReadOnly(query) {
		return r.read
	}
	return r.write
}

func (r sqliteRouter) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	return r.pick(query).ExecContext(ctx, query, args...)
}

func (r sqliteRouter) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	return r.pick(query).PrepareContext(ctx, query)
}

func (r sqliteRouter) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	return r.pick(query).QueryContext(ctx, query, args...)
}

func (r sqliteRouter) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	return r.pick(query).QueryRowContext(ctx, query, args...)
}

var readOnlyPrefixes = []string{"select", "explain", "values"}

var writeKeywords = []string{
	"insert", "update", "delete", "replace", "upsert", "create", "drop",
	"alter", "truncate", "attach", "detach", "pragma", "vacuum", "reindex",
}

// isReadOnly 判断语句是否可以放到读池。判断不准时一律当作写，保持正确性优先。
func isReadOnly(query string) bool {
	trimmed := strings.TrimSpace(strings.ToLower(query))
	// sqlc 生成的常量以 "-- name: ..." 注释开头，先跳过注释行。
	for strings.HasPrefix(trimmed, "--") {
		if i := strings.IndexByte(trimmed, '\n'); i >= 0 {
			trimmed = strings.TrimSpace(trimmed[i+1:])
		} else {
			return false
		}
	}
	for _, p := range readOnlyPrefixes {
		if strings.HasPrefix(trimmed, p) {
			return true
		}
	}
	if strings.HasPrefix(trimmed, "with") {
		return !hasWriteKeyword(trimmed)
	}
	return false
}

func hasWriteKeyword(query string) bool {
	for _, kw := range writeKeywords {
		if containsWord(query, kw) {
			return true
		}
	}
	return false
}

func containsWord(s, word string) bool {
	for i := 0; ; {
		idx := strings.Index(s[i:], word)
		if idx < 0 {
			return false
		}
		start := i + idx
		end := start + len(word)
		if (start == 0 || !isIdentChar(s[start-1])) && (end == len(s) || !isIdentChar(s[end])) {
			return true
		}
		i = end
	}
}

func isIdentChar(b byte) bool {
	return b == '_' || (b >= '0' && b <= '9') || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// ---------- 模型转换 ----------
//
// 两套生成的模型字段类型差异只有：
//   - INTEGER 主键在 SQLite 生成 int64，PostgreSQL 生成 int32
//   - JSONB 列在 SQLite 生成 pgtype.Text（TEXT），PostgreSQL 生成 []byte
//   - 可空 BOOLEAN 在 SQLite 生成 sql.NullBool，PostgreSQL 生成 pgtype.Bool

func convApp(v dbsqlite.App) db.App {
	return db.App{
		ID:          int32(v.ID),
		UserID:      v.UserID,
		DriverID:    v.DriverID,
		Name:        v.Name,
		Dir:         v.Dir,
		Key:         v.Key,
		Secret:      v.Secret,
		Description: v.Description,
		Status:      v.Status,
		Created:     v.Created,
		Updated:     v.Updated,
	}
}

func convApps(vs []dbsqlite.App) []db.App {
	out := make([]db.App, len(vs))
	for i, v := range vs {
		out[i] = convApp(v)
	}
	return out
}

func convDriver(v dbsqlite.Driver) db.Driver {
	return db.Driver{
		ID:           int32(v.ID),
		UserID:       v.UserID,
		Provider:     v.Provider,
		Bucket:       v.Bucket,
		Region:       v.Region,
		Endpoint:     v.Endpoint,
		StsEndpoint:  v.StsEndpoint,
		Key:          v.Key,
		Secret:       v.Secret,
		Dir:          v.Dir,
		Style:        v.Style,
		AssumeRoleID: v.AssumeRoleID,
		Status:       v.Status,
		Created:      v.Created,
		Updated:      v.Updated,
		Cdn:          v.Cdn,
		Domain:       v.Domain,
	}
}

func convDrivers(vs []dbsqlite.Driver) []db.Driver {
	out := make([]db.Driver, len(vs))
	for i, v := range vs {
		out[i] = convDriver(v)
	}
	return out
}

func convDriverAssumeRole(v dbsqlite.DriverAssumeRole) db.DriverAssumeRole {
	return db.DriverAssumeRole{
		ID:              int32(v.ID),
		DurationSeconds: v.DurationSeconds,
		RoleArn:         v.RoleArn,
		RoleSessionName: v.RoleSessionName,
		Dir:             v.Dir,
	}
}

func textToBytes(v pgtype.Text) []byte {
	if !v.Valid {
		return nil
	}
	return []byte(v.String)
}

func bytesToText(v []byte) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: string(v), Valid: true}
}

func nullBool(v sql.NullBool) pgtype.Bool {
	return pgtype.Bool{Bool: v.Bool, Valid: v.Valid}
}

func pgBool(v pgtype.Bool) sql.NullBool {
	return sql.NullBool{Bool: v.Bool, Valid: v.Valid}
}

func convFile(v dbsqlite.File) db.File {
	return db.File{
		ID:       int32(v.ID),
		Key:      v.Key,
		Mime:     v.Mime,
		Name:     v.Name,
		Ext:      v.Ext,
		Path:     v.Path,
		Dir:      v.Dir,
		Width:    v.Width,
		Height:   v.Height,
		Md5:      v.Md5,
		Sha256:   v.Sha256,
		Size:     v.Size,
		UserID:   v.UserID,
		AppID:    v.AppID,
		DriverID: v.DriverID,
		Created:  v.Created,
		Deleted:  v.Deleted,
		Remark:   v.Remark,
		OldKey:   v.OldKey,
		Meta:     textToBytes(v.Meta),
		Tags:     textToBytes(v.Tags),
	}
}

func convFiles(vs []dbsqlite.File) []db.File {
	out := make([]db.File, len(vs))
	for i, v := range vs {
		out[i] = convFile(v)
	}
	return out
}

func convFileBiz(v dbsqlite.FileBiz) db.FileBiz {
	return db.FileBiz{
		ID:     int32(v.ID),
		FileID: v.FileID,
		Name:   v.Name,
		Key:    v.Key,
	}
}

func convFileProcess(v dbsqlite.FileProcess) db.FileProcess {
	return db.FileProcess{
		ID:      int32(v.ID),
		FileID:  v.FileID,
		Size:    v.Size,
		Path:    v.Path,
		Style:   v.Style,
		Name:    v.Name,
		Status:  v.Status,
		Type:    v.Type,
		Mime:    v.Mime,
		Created: v.Created,
		Updated: v.Updated,
		Dir:     v.Dir,
	}
}

func convFileProcesses(vs []dbsqlite.FileProcess) []db.FileProcess {
	out := make([]db.FileProcess, len(vs))
	for i, v := range vs {
		out[i] = convFileProcess(v)
	}
	return out
}

func convMigrationTask(v dbsqlite.MigrationTask) db.MigrationTask {
	return db.MigrationTask{
		ID:             int32(v.ID),
		UserID:         v.UserID,
		SourceDriverID: v.SourceDriverID,
		TargetDriverID: v.TargetDriverID,
		Mode:           v.Mode,
		DeleteSource:   nullBool(v.DeleteSource),
		KeepPath:       nullBool(v.KeepPath),
		Force:          nullBool(v.Force),
		Status:         v.Status,
		Total:          v.Total,
		Done:           v.Done,
		Skipped:        v.Skipped,
		Failed:         v.Failed,
		Message:        v.Message,
		Failures:       textToBytes(v.Failures),
		Created:        v.Created,
		Updated:        v.Updated,
		Finished:       v.Finished,
	}
}

func convMigrationTasks(vs []dbsqlite.MigrationTask) []db.MigrationTask {
	out := make([]db.MigrationTask, len(vs))
	for i, v := range vs {
		out[i] = convMigrationTask(v)
	}
	return out
}

func convUser(v dbsqlite.User) db.User {
	return db.User{
		ID:        int32(v.ID),
		Phone:     v.Phone,
		Email:     v.Email,
		Nickname:  v.Nickname,
		Group:     v.Group,
		Status:    v.Status,
		Created:   v.Created,
		Updated:   v.Updated,
		Token:     v.Token,
		LastLogin: v.LastLogin,
		Aid:       v.Aid,
	}
}

func convListFilesForMigrationRows(vs []dbsqlite.ListFilesForMigrationRow) []db.ListFilesForMigrationRow {
	out := make([]db.ListFilesForMigrationRow, len(vs))
	for i, v := range vs {
		out[i] = db.ListFilesForMigrationRow{
			ID:       int32(v.ID),
			Key:      v.Key,
			Ext:      v.Ext,
			Dir:      v.Dir,
			Path:     v.Path,
			Md5:      v.Md5,
			AppID:    v.AppID,
			DriverID: v.DriverID,
			Created:  v.Created,
		}
	}
	return out
}

func convStatsDriversByUserIdRows(vs []dbsqlite.StatsDriversByUserIdRow) []db.StatsDriversByUserIdRow {
	out := make([]db.StatsDriversByUserIdRow, len(vs))
	for i, v := range vs {
		out[i] = db.StatsDriversByUserIdRow{
			DriverID:  v.DriverID,
			FileCount: v.FileCount,
			TotalSize: v.TotalSize,
		}
	}
	return out
}

// WithTx 在单个事务里执行 fn，两种后端共用同一套签名。
// PostgreSQL 走 pgx 事务；SQLite 走写句柄上的 database/sql 事务（写连接本身串行，
// 因此不需要 advisory lock 也能保证串行化）。
func WithTx(ctx context.Context, fn func(*Queries) error) error {
	if pool := gowk.DB(ctx); pool != nil {
		tx, err := pool.Begin(ctx)
		if err != nil {
			return err
		}
		defer tx.Rollback(ctx)
		if err := fn(&Queries{pg: db.New(tx), pgTx: tx}); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}

	write := gowk.SQLite(ctx)
	if write == nil {
		return errors.New("database unavailable")
	}
	tx, err := write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(&Queries{lite: dbsqlite.New(tx)}); err != nil {
		return err
	}
	return tx.Commit()
}

// ErrNoRows 屏蔽两种驱动的错误类型差异：pgx.ErrNoRows / sql.ErrNoRows。
func IsNotFound(err error) bool {
	return errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows)
}
