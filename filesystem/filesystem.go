package filesystem

import (
	"github.com/iautre/imgcloud/filesystem/driver"
	"github.com/iautre/imgcloud/filesystem/driver/oss"
	"github.com/iautre/imgcloud/model"
)

func NewFileSystem(dirver *model.Driver) (driver.Handler, error) {
	return oss.NewDriver(dirver)
}
