package gorm

import (
	"context"
	"errors"

	"github.com/iautre/gowk"
	"github.com/iautre/imgcloud/internal/pkg/model"
	gormio "gorm.io/gorm"
)

type File struct {
}

func (r *File) Save(ctx context.Context, file *model.File) error {
	//先保存文件，再保存 Process，再保存biz
	processMap := file.Process
	file.Key = file.GetKey()
	tx := gowk.DB(ctx).Save(file)
	if tx.Error != nil {
		return tx.Error
	}
	if process, ok := processMap["webp"]; ok {
		process.FileId = file.Id
		process.Type = "1"
		tx = gowk.DB(ctx).Save(process)
		if tx.Error != nil {
			return tx.Error
		}
	}
	if file.Used != nil && len(file.Used) > 0 {
		for _, biz := range file.Used {
			biz.FileId = file.Id
			tx = gowk.DB(ctx).Save(biz)
			if tx.Error != nil {
				return tx.Error
			}
		}
	}
	return nil
}
func (r *File) GetByKey(ctx context.Context, key string) (*model.File, error) {
	var m model.File
	tx := gowk.DB(ctx).Where("key = ?", key).First(&m)
	if tx.Error != nil {
		return nil, tx.Error
	}
	//查询Process
	var processs []*model.Process
	tx = gowk.DB(ctx).Where("file_id = ?", m.Id).Find(&processs)
	if tx.Error != nil {
		if errors.Is(tx.Error, gormio.ErrRecordNotFound) {
			return &m, nil
		}
		return nil, tx.Error
	}
	m.Process = make(map[string]*model.Process)
	if len(processs) > 0 {
		for _, p := range processs {
			m.Process[p.Type] = p
		}
	}
	return &m, tx.Error
}

func (r *File) GetById(ctx context.Context, id uint64) (*model.File, error) {
	var m model.File
	tx := gowk.DB(ctx).First(&m, id)
	if tx.Error != nil {
		return nil, tx.Error
	}
	//查询Process
	var processs []*model.Process
	tx = gowk.DB(ctx).Where("file_id = ?", m.Id).Find(&processs)
	if tx.Error != nil {
		return nil, tx.Error
	}
	m.Process = make(map[string]*model.Process)
	if len(processs) > 0 {
		for _, p := range processs {
			m.Process[p.Type] = p
		}
	}
	return &m, tx.Error
}

func (r *File) All(ctx context.Context) ([]*model.File, error) {
	var res []*model.File
	tx := gowk.DB(ctx).Find(&res)
	return res, tx.Error
}

func (r *File) Process(ctx context.Context, process *model.Process) error {
	process.Updated = gowk.Now()
	return gowk.DB(ctx).Save(process).Error
}
