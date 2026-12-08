package db

import (
	"context"
	"time"

	idb "github.com/iautre/pixwharf/internal/db"
	"github.com/iautre/pixwharf/internal/pkg/model"
	"github.com/iautre/pixwharf/internal/store"
	"github.com/jackc/pgx/v5/pgtype"
)

type Driver struct{}

func (r *Driver) Save(ctx context.Context, m *model.Driver) error {
	return store.WithTx(ctx, func(qtx *store.Queries) error {
		return r.saveInTx(ctx, qtx, m)
	})
}

func (r *Driver) saveInTx(ctx context.Context, qtx *store.Queries, m *model.Driver) error {
	role := m.AssumeRole

	// 保存 AssumeRole
	if role.Id == 0 {
		row, err := qtx.InsertAssumeRole(ctx, idb.InsertAssumeRoleParams{
			DurationSeconds: pNullableInt64(role.DurationSeconds),
			RoleArn:         pNullableString(role.RoleArn),
			RoleSessionName: pNullableString(role.RoleSessionName),
			Dir:             pNullableString(role.Dir),
		})
		if err != nil {
			return err
		}
		role.Id = uint64(row.ID)
	} else {
		if _, err := qtx.UpdateAssumeRole(ctx, idb.UpdateAssumeRoleParams{
			DurationSeconds: pNullableInt64(role.DurationSeconds),
			RoleArn:         pNullableString(role.RoleArn),
			RoleSessionName: pNullableString(role.RoleSessionName),
			Dir:             pNullableString(role.Dir),
			ID:              int32(role.Id),
		}); err != nil {
			return err
		}
	}
	m.AssumeRoleId = role.Id

	// 保存 Driver
	if m.Id == 0 {
		row, err := qtx.InsertDriver(ctx, idb.InsertDriverParams{
			UserID:       pi(int64(m.UserId)),
			Provider:     pt(m.Provider),
			Bucket:       pt(m.Bucket),
			Region:       pt(m.Region),
			Endpoint:     pt(m.Endpoint),
			StsEndpoint:  pt(m.STSEndpoint),
			Key:          pt(m.Key),
			Secret:       pt(m.Secret),
			Dir:          pt(m.Dir),
			Style:        pt(m.Style),
			AssumeRoleID: pi(int64(m.AssumeRoleId)),
			Status:       piStatus(m.Status),
			Domain:       pt(m.Domain),
			Cdn:          pt(m.Cdn),
			Created:      ptz(m.Created),
			Updated:      ptz(m.Updated),
		})
		if err != nil {
			return err
		}
		m.Id = uint64(row.ID)
	} else {
		if _, err := qtx.UpdateDriver(ctx, idb.UpdateDriverParams{
			Provider:     pt(m.Provider),
			Bucket:       pt(m.Bucket),
			Region:       pt(m.Region),
			Endpoint:     pt(m.Endpoint),
			StsEndpoint:  pt(m.STSEndpoint),
			Key:          pt(m.Key),
			Secret:       pt(m.Secret),
			Dir:          pt(m.Dir),
			Style:        pt(m.Style),
			AssumeRoleID: pi(int64(m.AssumeRoleId)),
			Status:       piStatus(m.Status),
			Domain:       pt(m.Domain),
			Cdn:          pt(m.Cdn),
			Updated:      pgtype.Timestamptz{Time: time.Now(), Valid: true},
			ID:           int32(m.Id),
		}); err != nil {
			return err
		}
	}

	return nil
}

func (r *Driver) GetByKey(ctx context.Context, key string) (*model.Driver, error) {
	row, err := q(ctx).GetDriverByKey(ctx, pt(key))
	if err != nil {
		return nil, err
	}
	return r.loadWithRole(ctx, row)
}

func (r *Driver) GetById(ctx context.Context, id uint64) (*model.Driver, error) {
	row, err := q(ctx).GetDriverById(ctx, int32(id))
	if err != nil {
		return nil, err
	}
	return r.loadWithRole(ctx, row)
}

func (r *Driver) GetByUserId(ctx context.Context, userId uint64) ([]*model.Driver, error) {
	rows, err := q(ctx).GetDriversByUserId(ctx, pi(int64(userId)))
	if err != nil {
		return nil, err
	}
	drivers := make([]*model.Driver, 0, len(rows))
	for _, row := range rows {
		m := toModelDriver(row)
		drivers = append(drivers, m)
	}
	return drivers, nil
}

func (r *Driver) Delete(ctx context.Context, id uint64) error {
	return q(ctx).DeleteDriver(ctx, int32(id))
}

// StatsByUserId 按驱动聚合当前用户的文件数与占用字节，返回 driverId -> 统计。
// 没有文件的驱动不会出现在结果里，调用方按零值处理。
func (r *Driver) StatsByUserId(ctx context.Context, userId uint64) (map[uint64]*model.DriverStat, error) {
	rows, err := q(ctx).StatsDriversByUserId(ctx, pi(int64(userId)))
	if err != nil {
		return nil, err
	}
	stats := make(map[uint64]*model.DriverStat, len(rows))
	for _, row := range rows {
		if !row.DriverID.Valid {
			continue
		}
		stats[uint64(row.DriverID.Int32)] = &model.DriverStat{
			FileCount: row.FileCount,
			TotalSize: row.TotalSize,
		}
	}
	return stats, nil
}

func (r *Driver) loadWithRole(ctx context.Context, d idb.Driver) (*model.Driver, error) {
	m := toModelDriver(d)
	if !d.AssumeRoleID.Valid || d.AssumeRoleID.Int32 == 0 {
		m.AssumeRole = &model.AssumeRole{}
		return m, nil
	}
	role, err := q(ctx).GetAssumeRoleById(ctx, d.AssumeRoleID.Int32)
	if err != nil {
		return nil, err
	}
	m.AssumeRole = toModelAssumeRole(role)
	return m, nil
}

func toModelDriver(d idb.Driver) *model.Driver {
	return &model.Driver{
		Id:           uint64(d.ID),
		UserId:       uint64(ti(d.UserID)),
		Provider:     ts(d.Provider),
		Bucket:       ts(d.Bucket),
		Region:       ts(d.Region),
		Endpoint:     ts(d.Endpoint),
		STSEndpoint:  ts(d.StsEndpoint),
		Key:          ts(d.Key),
		Secret:       ts(d.Secret),
		Dir:          ts(d.Dir),
		Style:        ts(d.Style),
		AssumeRoleId: uint64(ti(d.AssumeRoleID)),
		Status:       tiStatus(d.Status),
		Domain:       ts(d.Domain),
		Cdn:          ts(d.Cdn),
		Created:      ttz(d.Created),
		Updated:      ttz(d.Updated),
	}
}

func toModelAssumeRole(r idb.DriverAssumeRole) *model.AssumeRole {
	ar := &model.AssumeRole{
		Id: uint64(r.ID),
	}
	if r.DurationSeconds.Valid {
		v := int64(r.DurationSeconds.Int32)
		ar.DurationSeconds = &v
	}
	if r.RoleArn.Valid {
		v := r.RoleArn.String
		ar.RoleArn = &v
	}
	if r.RoleSessionName.Valid {
		v := r.RoleSessionName.String
		ar.RoleSessionName = &v
	}
	if r.Dir.Valid {
		v := r.Dir.String
		ar.Dir = &v
	}
	return ar
}

// pNullableInt64 将 *int64 转为 pgtype.Int4
func pNullableInt64(v *int64) pgtype.Int4 {
	if v == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*v), Valid: true}
}

// pNullableString 将 *string 转为 pgtype.Text
func pNullableString(v *string) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *v, Valid: true}
}
