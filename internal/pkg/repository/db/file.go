package db

import (
	"context"
	"encoding/json"
	"time"

	"github.com/iautre/gowk"
	idb "github.com/iautre/pixwharf/internal/db"
	"github.com/iautre/pixwharf/internal/pkg/model"
	"github.com/jackc/pgx/v5/pgtype"
)

func marshalMeta(m *model.ExifMeta) []byte {
	if m == nil {
		return nil
	}
	b, _ := json.Marshal(m)
	return b
}

func unmarshalMeta(b []byte) *model.ExifMeta {
	if len(b) == 0 {
		return nil
	}
	var m model.ExifMeta
	if err := json.Unmarshal(b, &m); err != nil {
		return nil
	}
	return &m
}

func marshalTags(tags []string) []byte {
	if len(tags) == 0 {
		return []byte("[]")
	}
	b, _ := json.Marshal(tags)
	return b
}

func unmarshalTags(b []byte) []string {
	if len(b) == 0 {
		return nil
	}
	var tags []string
	if err := json.Unmarshal(b, &tags); err != nil {
		return nil
	}
	return tags
}

type File struct{}

func (r *File) Save(ctx context.Context, m *model.File) error {
	tx, err := gowk.DB(ctx).Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	qtx := q(tx)

	if m.Id == 0 {
		row, err := qtx.InsertFile(ctx, idb.InsertFileParams{
			Key:      pt(m.Key),
			Mime:     pt(m.Mime),
			Name:     pt(m.Name),
			Ext:      pt(m.Ext),
			Path:     pt(m.Path),
			Dir:      pt(m.Dir),
			Width:    pgtype.Int4{Int32: int32(m.Width), Valid: true},
			Height:   pgtype.Int4{Int32: int32(m.Height), Valid: true},
			Md5:      pt(m.Md5),
			Sha256:   pt(m.Sha256),
			Size:     pgtype.Int4{Int32: int32(m.Size), Valid: true},
			UserID:   pi(int64(m.UserId)),
			AppID:    pi(int64(m.AppId)),
			DriverID: pi(int64(m.DriverId)),
			Created:  ptz(m.Created),
			Remark:   pt(m.Remark),
			Meta:     marshalMeta(m.Meta),
		})
		if err != nil {
			return err
		}
		m.Id = uint64(row.ID)
	} else {
		if _, err := qtx.UpdateFile(ctx, idb.UpdateFileParams{
			Key:    pt(m.Key),
			Mime:   pt(m.Mime),
			Name:   pt(m.Name),
			Ext:    pt(m.Ext),
			Path:   pt(m.Path),
			Dir:    pt(m.Dir),
			Width:  pgtype.Int4{Int32: int32(m.Width), Valid: true},
			Height: pgtype.Int4{Int32: int32(m.Height), Valid: true},
			Md5:    pt(m.Md5),
			Sha256: pt(m.Sha256),
			Size:   pgtype.Int4{Int32: int32(m.Size), Valid: true},
			Remark: pt(m.Remark),
			Meta:   marshalMeta(m.Meta),
			ID:     int32(m.Id),
		}); err != nil {
			return err
		}
	}

	// 保存 Process（webp）
	if process, ok := m.Process["webp"]; ok {
		process.FileId = m.Id
		process.Type = "1"
		if err := txSaveProcess(ctx, qtx, process); err != nil {
			return err
		}
	}

	// 保存 Biz 关联记录
	for _, biz := range m.Used {
		biz.FileId = m.Id
		if _, err := qtx.InsertFileBiz(ctx, idb.InsertFileBizParams{
			FileID: pi(int64(biz.FileId)),
			Name:   pt(biz.Name),
			Key:    pt(biz.Key),
		}); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func txSaveProcess(ctx context.Context, qtx *idb.Queries, p *model.Process) error {
	if p.Id == 0 {
		row, err := qtx.InsertProcess(ctx, idb.InsertProcessParams{
			FileID:  pi(int64(p.FileId)),
			Type:    pt(p.Type),
			Size:    pgtype.Int4{Int32: int32(p.Size), Valid: true},
			Name:    pt(p.Name),
			Dir:     pt(p.Dir),
			Path:    pt(p.Path),
			Mime:    pt(p.Mime),
			Status:  pt(p.Status),
			Created: ptz(p.Created),
			Updated: ptz(p.Updated),
		})
		if err != nil {
			return err
		}
		p.Id = uint64(row.ID)
		return nil
	}
	_, err := qtx.UpdateProcess(ctx, idb.UpdateProcessParams{
		Size:    pgtype.Int4{Int32: int32(p.Size), Valid: true},
		Status:  pt(p.Status),
		Updated: pgtype.Timestamptz{Time: time.Now(), Valid: true},
		ID:      int32(p.Id),
	})
	return err
}

func (r *File) GetByKey(ctx context.Context, key string) (*model.File, error) {
	row, err := q(gowk.DB(ctx)).GetFileByKey(ctx, pt(key))
	if err != nil {
		return nil, err
	}
	return r.loadWithProcess(ctx, row)
}

func (r *File) GetById(ctx context.Context, id uint64) (*model.File, error) {
	row, err := q(gowk.DB(ctx)).GetFileById(ctx, int32(id))
	if err != nil {
		return nil, err
	}
	return r.loadWithProcess(ctx, row)
}

func (r *File) All(ctx context.Context) ([]*model.File, error) {
	rows, err := q(gowk.DB(ctx)).ListFiles(ctx)
	if err != nil {
		return nil, err
	}
	files := make([]*model.File, len(rows))
	for i, row := range rows {
		f, err := r.loadWithProcess(ctx, row)
		if err != nil {
			return nil, err
		}
		files[i] = f
	}
	return files, nil
}

// Page 分页查列表。列表不需要 process 信息，避免每行再查一次 file_process（N+1）。
func (r *File) Page(ctx context.Context, keyword, tag string, limit, offset int) ([]*model.File, int64, error) {
	pattern := "%"
	if keyword != "" {
		pattern = "%" + keyword + "%"
	}
	tagsFilter := []byte("[]")
	if tag != "" {
		b, err := json.Marshal([]string{tag})
		if err != nil {
			return nil, 0, err
		}
		tagsFilter = b
	}

	queries := q(gowk.DB(ctx))
	total, err := queries.CountFilesPage(ctx, idb.CountFilesPageParams{
		NamePattern: pattern,
		TagsFilter:  tagsFilter,
	})
	if err != nil {
		return nil, 0, err
	}
	rows, err := queries.ListFilesPage(ctx, idb.ListFilesPageParams{
		NamePattern: pattern,
		TagsFilter:  tagsFilter,
		PageOffset:  int32(offset),
		PageSize:    int32(limit),
	})
	if err != nil {
		return nil, 0, err
	}
	files := make([]*model.File, len(rows))
	for i, row := range rows {
		files[i] = toModelFile(row)
	}
	return files, total, nil
}

func (r *File) Process(ctx context.Context, p *model.Process) error {
	return txSaveProcess(ctx, q(gowk.DB(ctx)), p)
}

func (r *File) UpdateMeta(ctx context.Context, key string, remark string, tags []string) error {
	return q(gowk.DB(ctx)).UpdateFileMeta(ctx, idb.UpdateFileMetaParams{
		Key:    pt(key),
		Remark: pt(remark),
		Tags:   marshalTags(tags),
	})
}

func (r *File) Delete(ctx context.Context, key string) error {
	return q(gowk.DB(ctx)).SoftDeleteFile(ctx, idb.SoftDeleteFileParams{
		Deleted: pgtype.Timestamptz{Time: time.Now(), Valid: true},
		Key:     pt(key),
	})
}

func (r *File) ListByDriverId(ctx context.Context, driverId uint64) ([]*model.File, error) {
	rows, err := q(gowk.DB(ctx)).ListFilesByDriverId(ctx, pi(int64(driverId)))
	if err != nil {
		return nil, err
	}
	files := make([]*model.File, len(rows))
	for i, row := range rows {
		f, err := r.loadWithProcess(ctx, row)
		if err != nil {
			return nil, err
		}
		files[i] = f
	}
	return files, nil
}

func (r *File) CountByDriverId(ctx context.Context, driverId uint64) (int64, error) {
	return q(gowk.DB(ctx)).CountFilesByDriverId(ctx, pi(int64(driverId)))
}

func (r *File) ListForMigration(ctx context.Context, driverId uint64) ([]*model.File, error) {
	rows, err := q(gowk.DB(ctx)).ListFilesForMigration(ctx, pi(int64(driverId)))
	if err != nil {
		return nil, err
	}
	files := make([]*model.File, len(rows))
	for i, row := range rows {
		files[i] = &model.File{
			Id:       uint64(row.ID),
			Key:      ts(row.Key),
			Ext:      ts(row.Ext),
			Dir:      ts(row.Dir),
			Path:     ts(row.Path),
			Md5:      ts(row.Md5),
			AppId:    uint64(ti(row.AppID)),
			DriverId: uint64(ti(row.DriverID)),
			Created:  ttz(row.Created),
		}
	}
	return files, nil
}

func (r *File) UpdateStorage(ctx context.Context, fileId, driverId uint64, dir, path string) error {
	return q(gowk.DB(ctx)).UpdateFileStorage(ctx, idb.UpdateFileStorageParams{
		DriverID: pi(int64(driverId)),
		Dir:      pt(dir),
		Path:     pt(path),
		ID:       int32(fileId),
	})
}

func (r *File) DeleteProcesses(ctx context.Context, fileId uint64) error {
	return q(gowk.DB(ctx)).DeleteProcessesByFileId(ctx, pi(int64(fileId)))
}

func (r *File) loadWithProcess(ctx context.Context, row idb.File) (*model.File, error) {
	m := toModelFile(row)
	procs, err := q(gowk.DB(ctx)).GetProcessesByFileId(ctx, pi(int64(m.Id)))
	if err != nil {
		return m, nil
	}
	for _, p := range procs {
		mp := toModelProcess(p)
		m.Process[mp.Type] = mp
	}
	return m, nil
}

func toModelFile(f idb.File) *model.File {
	return &model.File{
		Id:       uint64(f.ID),
		Key:      ts(f.Key),
		Mime:     ts(f.Mime),
		Name:     ts(f.Name),
		Ext:      ts(f.Ext),
		Path:     ts(f.Path),
		Dir:      ts(f.Dir),
		Width:    int(ti(f.Width)),
		Height:   int(ti(f.Height)),
		Md5:      ts(f.Md5),
		Sha256:   ts(f.Sha256),
		Size:     ti(f.Size),
		UserId:   uint64(ti(f.UserID)),
		AppId:    uint64(ti(f.AppID)),
		DriverId: uint64(ti(f.DriverID)),
		Created:  ttz(f.Created),
		Deleted:  ttz(f.Deleted),
		Remark:   ts(f.Remark),
		Tags:     unmarshalTags(f.Tags),
		Meta:     unmarshalMeta(f.Meta),
		Process:  make(map[string]*model.Process),
	}
}

func toModelProcess(p idb.FileProcess) *model.Process {
	return &model.Process{
		Id:      uint64(p.ID),
		FileId:  uint64(ti(p.FileID)),
		Type:    ts(p.Type),
		Size:    ti(p.Size),
		Name:    ts(p.Name),
		Dir:     ts(p.Dir),
		Path:    ts(p.Path),
		Mime:    ts(p.Mime),
		Status:  ts(p.Status),
		Created: ttz(p.Created),
		Updated: ttz(p.Updated),
	}
}
