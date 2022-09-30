package filesystem

import (
	"github.com/iautre/imgo/filesystem/driver"
	"github.com/iautre/imgo/filesystem/driver/oss"
	"github.com/iautre/imgo/model"
)

func NewFileSystem(dirver *model.Driver) (driver.Handler, error) {
	return oss.NewDriver(dirver)
}
