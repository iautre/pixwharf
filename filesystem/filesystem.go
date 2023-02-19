package filesystem

import (
	"errors"

	"github.com/iautre/imgcloud/constant"
	"github.com/iautre/imgcloud/filesystem/driver"
	"github.com/iautre/imgcloud/filesystem/driver/oss"
	"github.com/iautre/imgcloud/model"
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
	default:
		return nil, errors.New("获取驱动异常")
	}
}
