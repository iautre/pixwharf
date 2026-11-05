package filesystem

import (
	"errors"

	"github.com/iautre/pixwharf/internal/pkg/constant"
	"github.com/iautre/pixwharf/internal/pkg/filesystem/driver"
	"github.com/iautre/pixwharf/internal/pkg/filesystem/driver/cos"
	"github.com/iautre/pixwharf/internal/pkg/filesystem/driver/local"
	"github.com/iautre/pixwharf/internal/pkg/filesystem/driver/oss"
	"github.com/iautre/pixwharf/internal/pkg/model"
)

func NewFileSystem(driver *model.Driver) (driver.Handler, error) {
	// dirver := &model.Driver{
	// 	Endpoint: conf.GetString("oss.endpoint"),
	// 	Bucket:   conf.GetString("oss.bucket"),
	// 	Key:      conf.GetString("oss.key"),
	// 	Secret:   conf.GetString("oss.secret"),
	// }
	//多种方式获取，可以通过数据库，可以通过配置文件
	switch driver.Provider {
	case constant.DRIVER_PROVIDER_OSS:
		return oss.NewDriver(driver)
	case constant.DRIVER_PROVIDER_COS:
		return cos.NewDriver(driver)
	case constant.DRIVER_PROVIDER_LOCAL:
		return local.NewDriver(driver)
	default:
		return nil, errors.New("获取驱动异常")
	}
}
